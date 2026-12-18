package capture

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/google/gopacket"
	"github.com/google/gopacket/layers"
	"github.com/google/gopacket/pcap"
	"github.com/google/gopacket/pcapgo"
	"go.uber.org/zap"
)

type Options struct {
	Interface  string
	Filter     string
	Count      int
	Snaplen    int
	Promisc    bool
	OutputFile string
	Format     string
	StatsInt   time.Duration
	BufferSize int
	Timeout    time.Duration
}

type Capturer struct {
	opts   Options
	logger *zap.Logger
	handle *pcap.Handle
	stats  Statistics
}

type Statistics struct {
	PacketsReceived uint64
	PacketsDropped  uint64
	BytesReceived   uint64
	StartTime       time.Time
}

func New(opts Options, logger *zap.Logger) (*Capturer, error) {
	if opts.Interface == "" && opts.OutputFile == "" {
		return nil, fmt.Errorf("either interface or output file must be specified")
	}

	var handle *pcap.Handle
	var err error

	if opts.OutputFile != "" {
		// Open existing pcap file for analysis
		handle, err = pcap.OpenOffline(opts.OutputFile)
	} else {
		// Live capture
		inactive, err := pcap.NewInactiveHandle(opts.Interface)
		if err != nil {
			return nil, fmt.Errorf("failed to create inactive handle: %w", err)
		}
		defer inactive.CleanUp()

		if err := inactive.SetSnapLen(opts.Snaplen); err != nil {
			return nil, fmt.Errorf("failed to set snaplen: %w", err)
		}
		if err := inactive.SetPromisc(opts.Promisc); err != nil {
			return nil, fmt.Errorf("failed to set promisc: %w", err)
		}
		if err := inactive.SetTimeout(pcap.BlockForever); err != nil {
			return nil, fmt.Errorf("failed to set timeout: %w", err)
		}
		if err := inactive.SetBufferSize(opts.BufferSize); err != nil {
			return nil, fmt.Errorf("failed to set buffer size: %w", err)
		}

		handle, err = inactive.Activate()
	}

	if err != nil {
		return nil, fmt.Errorf("failed to activate capture: %w", err)
	}

	if opts.Filter != "" {
		if err := handle.SetBPFFilter(opts.Filter); err != nil {
			return nil, fmt.Errorf("failed to set BPF filter: %w", err)
		}
	}

	return &Capturer{
		opts:   opts,
		logger: logger,
		handle: handle,
		stats:  Statistics{StartTime: time.Now()},
	}, nil
}

func (c *Capturer) Run(ctx context.Context) error {
	defer c.handle.Close()

	var output *os.File
	var writer *pcapgo.Writer
	var statsTicker *time.Ticker

	if c.opts.OutputFile != "" && c.opts.Format == "pcap" {
		var err error
		output, err = os.Create(c.opts.OutputFile)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		defer output.Close()

		writer = pcapgo.NewWriter(output)
		if err := writer.WriteFileHeader(uint32(c.opts.Snaplen), layers.LinkTypeEthernet); err != nil {
			return fmt.Errorf("failed to create pcap writer: %w", err)
		}
	}

	if c.opts.StatsInt > 0 {
		statsTicker = time.NewTicker(c.opts.StatsInt)
		defer statsTicker.Stop()
	}

	packetSource := gopacket.NewPacketSource(c.handle, c.handle.LinkType())
	packetChan := packetSource.Packets()

	count := 0
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-statsTicker.C:
			c.printStats()
		case packet, ok := <-packetChan:
			if !ok {
				return nil
			}

			c.stats.PacketsReceived++
			c.stats.BytesReceived += uint64(len(packet.Data()))

			// Write to output
			if writer != nil {
				if err := writer.WritePacket(packet.Metadata().CaptureInfo, packet.Data()); err != nil {
					c.logger.Error("Failed to write packet", zap.Error(err))
				}
			}

			// Print packet summary
			c.printPacket(packet)

			count++
			if c.opts.Count > 0 && count >= c.opts.Count {
				return nil
			}
		}
	}
}

func (c *Capturer) printStats() {
	stats, err := c.handle.Stats()
	if err == nil {
		c.stats.PacketsDropped = uint64(stats.PacketsDropped)
	}

	elapsed := time.Since(c.stats.StartTime).Seconds()
	pps := float64(c.stats.PacketsReceived) / elapsed

	c.logger.Info("Capture statistics",
		zap.Uint64("received", c.stats.PacketsReceived),
		zap.Uint64("dropped", c.stats.PacketsDropped),
		zap.Uint64("bytes", c.stats.BytesReceived),
		zap.Float64("pps", pps),
		zap.Duration("elapsed", time.Since(c.stats.StartTime)),
	)
}

func (c *Capturer) printPacket(packet gopacket.Packet) {
	var summary string

	if ethLayer := packet.Layer(layers.LayerTypeEthernet); ethLayer != nil {
		eth := ethLayer.(*layers.Ethernet)
		summary += fmt.Sprintf("ETH %s -> %s ", eth.SrcMAC, eth.DstMAC)
	}

	if ipLayer := packet.Layer(layers.LayerTypeIPv4); ipLayer != nil {
		ip := ipLayer.(*layers.IPv4)
		summary += fmt.Sprintf("IP %s -> %s ", ip.SrcIP, ip.DstIP)
	} else if ipLayer := packet.Layer(layers.LayerTypeIPv6); ipLayer != nil {
		ip := ipLayer.(*layers.IPv6)
		summary += fmt.Sprintf("IPv6 %s -> %s ", ip.SrcIP, ip.DstIP)
	}

	if tcpLayer := packet.Layer(layers.LayerTypeTCP); tcpLayer != nil {
		tcp := tcpLayer.(*layers.TCP)
		summary += fmt.Sprintf("TCP %d -> %d [%s]", tcp.SrcPort, tcp.DstPort, tcpFlagsString(tcp))
	} else if udpLayer := packet.Layer(layers.LayerTypeUDP); udpLayer != nil {
		udp := udpLayer.(*layers.UDP)
		summary += fmt.Sprintf("UDP %d -> %d", udp.SrcPort, udp.DstPort)
	} else if icmpLayer := packet.Layer(layers.LayerTypeICMPv4); icmpLayer != nil {
		icmp := icmpLayer.(*layers.ICMPv4)
		summary += fmt.Sprintf("ICMP type=%d code=%d", icmp.TypeCode.Type(), icmp.TypeCode.Code())
	}

	c.logger.Debug(summary)
}

func tcpFlagsString(tcp *layers.TCP) string {
	var flags []string
	if tcp.SYN {
		flags = append(flags, "SYN")
	}
	if tcp.ACK {
		flags = append(flags, "ACK")
	}
	if tcp.FIN {
		flags = append(flags, "FIN")
	}
	if tcp.RST {
		flags = append(flags, "RST")
	}
	if tcp.PSH {
		flags = append(flags, "PSH")
	}
	if tcp.URG {
		flags = append(flags, "URG")
	}
	if len(flags) == 0 {
		return "."
	}
	return fmt.Sprintf("%v", flags)
}

// Analyzer for offline pcap analysis
type Analyzer struct {
	handle *pcap.Handle
	logger *zap.Logger
}

func NewAnalyzer(filename string, logger *zap.Logger) *Analyzer {
	handle, err := pcap.OpenOffline(filename)
	if err != nil {
		logger.Fatal("Failed to open pcap", zap.Error(err))
	}
	return &Analyzer{handle: handle, logger: logger}
}

func (a *Analyzer) PrintStats(w io.Writer) error {
	stats, err := a.handle.Stats()
	if err != nil {
		return err
	}

	fmt.Fprintf(w, "Packets received: %d\n", stats.PacketsReceived)
	fmt.Fprintf(w, "Packets dropped: %d\n", stats.PacketsDropped)
	fmt.Fprintf(w, "Packets dropped by interface: %d\n", stats.PacketsIfDropped)
	return nil
}

func (a *Analyzer) PrintSummary(w io.Writer) error {
	packetSource := gopacket.NewPacketSource(a.handle, a.handle.LinkType())

	protocols := make(map[string]int)
	count := 0

	for packet := range packetSource.Packets() {
		count++
		if tcp := packet.Layer(layers.LayerTypeTCP); tcp != nil {
			protocols["TCP"]++
		} else if udp := packet.Layer(layers.LayerTypeUDP); udp != nil {
			protocols["UDP"]++
		} else if icmp := packet.Layer(layers.LayerTypeICMPv4); icmp != nil {
			protocols["ICMP"]++
		} else {
			protocols["Other"]++
		}
	}

	fmt.Fprintf(w, "Total packets: %d\n", count)
	for proto, count := range protocols {
		fmt.Fprintf(w, "  %s: %d\n", proto, count)
	}
	return nil
}

func (a *Analyzer) FilterByProtocol(w io.Writer, proto string, followStream bool) error {
	packetSource := gopacket.NewPacketSource(a.handle, a.handle.LinkType())

	var targetLayer gopacket.LayerType
	switch proto {
	case "tcp":
		targetLayer = layers.LayerTypeTCP
	case "udp":
		targetLayer = layers.LayerTypeUDP
	case "icmp":
		targetLayer = layers.LayerTypeICMPv4
	case "dns":
		targetLayer = layers.LayerTypeDNS
	case "http":
		// HTTP is application layer, check TCP port 80/443
	default:
		return fmt.Errorf("unsupported protocol: %s", proto)
	}

	streams := make(map[gopacket.Flow][][]byte)

	for packet := range packetSource.Packets() {
		if targetLayer != layers.LayerTypeDNS && packet.Layer(targetLayer) == nil {
			continue
		}

		if targetLayer == layers.LayerTypeDNS {
			if dns := packet.Layer(layers.LayerTypeDNS); dns != nil {
				fmt.Fprintf(w, "DNS: %v\n", dns)
			}
			continue
		}

		if followStream && targetLayer == layers.LayerTypeTCP {
			if tcp := packet.Layer(layers.LayerTypeTCP); tcp != nil {
				flow := packet.NetworkLayer().NetworkFlow()
				payload := tcp.(*layers.TCP).Payload
				streams[flow] = append(streams[flow], payload)
			}
		} else {
			fmt.Fprintf(w, "%s\n", packet.Dump())
		}
	}

	if followStream && targetLayer == layers.LayerTypeTCP {
		for flow, chunks := range streams {
			fmt.Fprintf(w, "=== Stream %s ===\n", flow)
			for _, chunk := range chunks {
				fmt.Fprintf(w, "%s", chunk)
			}
			fmt.Fprintln(w)
		}
	}

	return nil
}
