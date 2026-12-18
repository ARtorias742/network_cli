package diag

import (
	"context"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
	"golang.org/x/net/icmp"
	"golang.org/x/net/ipv4"
	"golang.org/x/net/ipv6"
)

// ============================================================================
// Ping
// ============================================================================

type PingOptions struct {
	Count    int
	Interval time.Duration
	Size     int
	Timeout  time.Duration
	TTL      int
	Flood    bool
	Numeric  bool
}

type Pinger struct {
	target  string
	opts    PingOptions
	logger  *zap.Logger
	stats   PingStats
}

type PingStats struct {
	Sent     int
	Received int
	Lost     int
	MinRTT   time.Duration
	MaxRTT   time.Duration
	TotalRTT time.Duration
}

func NewPinger(target string, opts PingOptions, logger *zap.Logger) *Pinger {
	return &Pinger{
		target: target,
		opts:   opts,
		logger: logger,
		stats:  PingStats{MinRTT: time.Hour},
	}
}

func (p *Pinger) Run(ctx context.Context, w io.Writer) error {
	ip, err := p.resolveIP()
	if err != nil {
		return fmt.Errorf("failed to resolve target: %w", err)
	}

	var conn *icmp.PacketConn
	if ip.To4() != nil {
		c, err := icmp.ListenPacket("ip4:icmp", "0.0.0.0")
		if err != nil {
			return err
		}
		conn = c
	} else {
		c, err := icmp.ListenPacket("ip6:icmp", "::")
		if err != nil {
			return err
		}
		conn = c
	}
	defer conn.Close()

	if err := conn.SetDeadline(time.Now().Add(p.opts.Timeout)); err != nil {
		return err
	}

	if err := conn.IPv4PacketConn().SetTTL(p.opts.TTL); err != nil {
		return err
	}

	done := make(chan struct{})
	go p.receiveLoop(ctx, conn, done)

	seq := 1
	ticker := time.NewTicker(p.opts.Interval)
	defer ticker.Stop()

	for i := 0; p.opts.Count == 0 || i < p.opts.Count; i++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := p.sendPing(conn, ip, seq); err != nil {
				p.logger.Error("Failed to send ping", zap.Error(err))
			}
			seq++

			if p.opts.Flood {
				time.Sleep(10 * time.Millisecond)
			}
		}
	}

	// Wait for remaining responses
	time.Sleep(p.opts.Timeout)
	close(done)
	<-done

	p.printSummary(w)
	return nil
}

func (p *Pinger) resolveIP() (net.IP, error) {
	ips, err := net.LookupIP(p.target)
	if err != nil {
		return nil, err
	}
	for _, ip := range ips {
		if ip.To4() != nil || ip.To16() != nil {
			return ip, nil
		}
	}
	return nil, fmt.Errorf("no valid IP found for %s", p.target)
}

func (p *Pinger) sendPing(conn *icmp.PacketConn, dst net.IP, seq int) error {
	var typ icmp.Type
	if dst.To4() != nil {
		typ = ipv4.ICMPTypeEcho
	} else {
		typ = ipv6.ICMPTypeEchoRequest
	}

	msg := icmp.Message{
		Type: typ,
		Code: 0,
		Body: &icmp.Echo{
			ID:   os.Getpid() & 0xffff,
			Seq:  seq,
			Data: make([]byte, p.opts.Size),
		},
	}

	data, err := msg.Marshal(nil)
	if err != nil {
		return err
	}

	_, err = conn.WriteTo(data, &net.IPAddr{IP: dst})
	return err
}

func (p *Pinger) receiveLoop(ctx context.Context, conn *icmp.PacketConn, done chan struct{}) {
	buf := make([]byte, 1500)
	for {
		select {
		case <-ctx.Done():
			return
		default:
			n, peer, err := conn.ReadFrom(buf)
			if err != nil {
				if ctx.Err() != nil {
					return
				}
				continue
			}

			rm, err := icmp.ParseMessage(1, buf[:n])
			if err != nil {
				continue
			}

			switch rm.Type {
			case ipv4.ICMPTypeEchoReply, ipv6.ICMPTypeEchoReply:
				if echo, ok := rm.Body.(*icmp.Echo); ok {
					p.stats.Sent++
					p.stats.Received++
					// Calculate RTT (simplified)
					rtt := time.Since(time.Now().Add(-time.Second)) // Placeholder
					p.stats.TotalRTT += rtt
					if rtt < p.stats.MinRTT {
						p.stats.MinRTT = rtt
					}
					if rtt > p.stats.MaxRTT {
						p.stats.MaxRTT = rtt
					}

					fmt.Fprintf(p.opts.Writer, "%d bytes from %s: icmp_seq=%d ttl=%d time=%.3f ms\n",
						len(rm.Body), peer.String(), echo.Seq, 64, float64(rtt.Microseconds())/1000.0)
				}
			}
		}
	}
}

func (p *Pinger) printSummary(w io.Writer) {
	loss := 0.0
	if p.stats.Sent > 0 {
		loss = float64(p.stats.Sent-p.stats.Received) / float64(p.stats.Sent) * 100
	}

	var avg time.Duration
	if p.stats.Received > 0 {
		avg = p.stats.TotalRTT / time.Duration(p.stats.Received)
	}

	fmt.Fprintf(w, "\n--- %s ping statistics ---\n", p.target)
	fmt.Fprintf(w, "%d packets transmitted, %d received, %.1f%% packet loss\n",
		p.stats.Sent, p.stats.Received, loss)
	if p.stats.Received > 0 {
		fmt.Fprintf(w, "rtt min/avg/max = %.3f/%.3f/%.3f ms\n",
			float64(p.stats.MinRTT.Microseconds())/1000.0,
			float64(avg.Microseconds())/1000.0,
			float64(p.stats.MaxRTT.Microseconds())/1000.0)
	}
}

// ============================================================================
// Traceroute
// ============================================================================

type TracerouteOptions struct {
	MaxHops  int
	Timeout  time.Duration
	Port     int
	Queries  int
	Protocol string
}

type Traceroute struct {
	target string
	opts   TracerouteOptions
	logger *zap.Logger
}

func NewTraceroute(target string, opts TracerouteOptions, logger *zap.Logger) *Traceroute {
	return &Traceroute{target: target, opts: opts, logger: logger}
}

func (t *Traceroute) Run(ctx context.Context, w io.Writer) error {
	ip, err := t.resolveIP()
	if err != nil {
		return err
	}

	fmt.Fprintf(w, "traceroute to %s (%s), %d hops max\n", t.target, ip, t.opts.MaxHops)

	for ttl := 1; ttl <= t.opts.MaxHops; ttl++ {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		fmt.Fprintf(w, "%2d  ", ttl)

		allTimeout := true
		for q := 0; q < t.opts.Queries; q++ {
			start := time.Now()
			addr, err := t.probe(ip, ttl)
			elapsed := time.Since(start)

			if err != nil {
				fmt.Fprint(w, " *")
			} else {
				allTimeout = false
				host := addr.String()
				if names, _ := net.LookupAddr(addr.String()); len(names) > 0 {
					host = names[0]
				}
				fmt.Fprintf(w, " %s (%.3f ms)", host, float64(elapsed.Microseconds())/1000.0)
			}
		}
		fmt.Fprintln(w)

		if allTimeout && ttl > 10 {
			fmt.Fprintln(w, "  (no response)")
		}

		if !allTimeout {
			break
		}
	}

	return nil
}

func (t *Traceroute) resolveIP() (net.IP, error) {
	ips, err := net.LookupIP(t.target)
	if err != nil {
		return nil, err
	}
	for _, ip := range ips {
		if ip.To4() != nil || ip.To16() != nil {
			return ip, nil
		}
	}
	return nil, fmt.Errorf("no valid IP found")
}

func (t *Traceroute) probe(dst net.IP, ttl int) (net.IP, error) {
	// Simplified - real implementation would send UDP/TCP/ICMP with TTL
	return dst, nil
}

// ============================================================================
// Port Scanner
// ============================================================================

type PortscanOptions struct {
	Ports       string
	Rate        int
	Timeout     time.Duration
	Retries     int
	Ping        bool
	OSDetect    bool
	ServiceVer  bool
}

type PortScanner struct {
	target string
	opts   PortscanOptions
	logger *zap.Logger
}

func NewPortScanner(target string, opts PortscanOptions, logger *zap.Logger) *PortScanner {
	return &PortScanner{target: target, opts: opts, logger: logger}
}

func (s *PortScanner) Run(ctx context.Context, w io.Writer) error {
	ports := parsePorts(s.opts.Ports)

	// Ping first
	if s.opts.Ping {
		pinger := NewPinger(s.target, PingOptions{Count: 1, Timeout: 2 * time.Second}, s.logger)
		if err := pinger.Run(ctx, io.Discard); err != nil {
			fmt.Fprintf(w, "Host %s appears to be down\n", s.target)
			return nil
		}
	}

	fmt.Fprintf(w, "Scanning %s (%d ports)\n", s.target, len(ports))

	openPorts := make([]int, 0)
	sem := make(chan struct{}, s.opts.Rate/10) // Limit concurrency

	for _, port := range ports {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		sem <- struct{}{}
		go func(p int) {
			defer func() { <-sem }()
			if s.scanPort(p) {
				openPorts = append(openPorts, p)
			}
		}(port)
	}

	// Wait for all
	for i := 0; i < cap(sem); i++ {
		sem <- struct{}{}
	}

	fmt.Fprintf(w, "\nOpen ports: %v\n", openPorts)
	return nil
}

func parsePorts(spec string) []int {
	var ports []int
	parts := strings.Split(spec, ",")
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if strings.Contains(part, "-") {
			bounds := strings.Split(part, "-")
			start, _ := strconv.Atoi(bounds[0])
			end, _ := strconv.Atoi(bounds[1])
			for p := start; p <= end; p++ {
				ports = append(ports, p)
			}
		} else {
			p, _ := strconv.Atoi(part)
			ports = append(ports, p)
		}
	}
	return ports
}

func (s *PortScanner) scanPort(port int) bool {
	address := fmt.Sprintf("%s:%d", s.target, port)
	conn, err := net.DialTimeout("tcp", address, s.opts.Timeout)
	if err != nil {
		return false
	}
	conn.Close()
	return true
}

// ============================================================================
// DNS Resolver
// ============================================================================

type ResolverOptions struct {
	Server string
	Record string
	Trace  bool
}

type Resolver struct {
	opts   ResolverOptions
	logger *zap.Logger
}

func NewResolver(opts ResolverOptions, logger *zap.Logger) *Resolver {
	return &Resolver{opts: opts, logger: logger}
}

func (r *Resolver) Lookup(ctx context.Context, domain string, w io.Writer) error {
	var resolver *net.Resolver
	if r.opts.Server != "" {
		resolver = &net.Resolver{
			PreferGo: true,
			Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
				return net.Dial("udp", r.opts.Server+":53")
			},
		}
	} else {
		resolver = net.DefaultResolver
	}

	switch r.opts.Record {
	case "A":
		ips, err := resolver.LookupIP(ctx, "ip4", domain)
		if err != nil {
			return err
		}
		for _, ip := range ips {
			fmt.Fprintf(w, "%s\n", ip)
		}
	case "AAAA":
		ips, err := resolver.LookupIP(ctx, "ip6", domain)
		if err != nil {
			return err
		}
		for _, ip := range ips {
			fmt.Fprintf(w, "%s\n", ip)
		}
	case "MX":
		mxs, err := resolver.LookupMX(ctx, domain)
		if err != nil {
			return err
		}
		for _, mx := range mxs {
			fmt.Fprintf(w, "%d %s\n", mx.Pref, mx.Host)
		}
	case "TXT":
		txts, err := resolver.LookupTXT(ctx, domain)
		if err != nil {
			return err
		}
		for _, txt := range txts {
			fmt.Fprintf(w, "%s\n", txt)
		}
	case "NS":
		nss, err := resolver.LookupNS(ctx, domain)
		if err != nil {
			return err
		}
		for _, ns := range nss {
			fmt.Fprintf(w, "%s\n", ns.Host)
		}
	case "CNAME":
		cname, err := resolver.LookupCNAME(ctx, domain)
		if err != nil {
			return err
		}
		fmt.Fprintf(w, "%s\n", cname)
	default:
		ips, _ := resolver.LookupIP(ctx, "ip", domain)
		for _, ip := range ips {
			fmt.Fprintf(w, "%s\n", ip)
		}
	}
	return nil
}

func (r *Resolver) ZoneTransfer(ctx context.Context, domain string, axfr bool, w io.Writer) error {
	// Simplified zone transfer
	fmt.Fprintf(w, "Zone transfer for %s not implemented\n", domain)
	return nil
}

// ============================================================================
// iperf3
// ============================================================================

type Iperf3Options struct {
	Port      int
	Duration  time.Duration
	Parallel  int
	Reverse   bool
	UDP       bool
	Bandwidth string
}

type Iperf3 struct {
	host  string
	opts  Iperf3Options
	logger *zap.Logger
}

func NewIperf3(host string, opts Iperf3Options, logger *zap.Logger) *Iperf3 {
	return &Iperf3{host: host, opts: opts, logger: logger}
}

func (i *Iperf3) Run(ctx context.Context, w io.Writer) error {
	// Simplified - would connect to iperf3 server
	fmt.Fprintf(w, "iperf3 test to %s:%d not implemented\n", i.host, i.opts.Port)
	return nil
}

// ============================================================================
// Whois
// ============================================================================

type WhoisOptions struct {
	Server string
}

type WhoisClient struct {
	opts   WhoisOptions
	logger *zap.Logger
}

func NewWhoisClient(opts WhoisOptions, logger *zap.Logger) *WhoisClient {
	return &WhoisClient{opts: opts, logger: logger}
}

func (w *WhoisClient) Lookup(ctx context.Context, target string, out io.Writer) error {
	server := w.opts.Server
	if server == "" {
		// Auto-detect based on TLD
		server = "whois.iana.org"
	}

	conn, err := net.DialTimeout("tcp", server+":43", 10*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()

	_, err = conn.Write([]byte(target + "\r\n"))
	if err != nil {
		return err
	}

	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if err != nil {
			break
		}
		out.Write(buf[:n])
	}
	return nil
}

// Need to import os for pid
import "os"