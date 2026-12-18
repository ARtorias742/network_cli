package generate

import (
	"fmt"
	"time"

	"github.com/ARtorias742/network-cli/internal/generate"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

func NewGenerateCmd(logger *zap.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "generate",
		Short: "Generate network traffic",
		Long:  `Generate custom network traffic for testing and benchmarking.`,
	}

	cmd.AddCommand(
		newTCPCmd(logger),
		newUDPCmd(logger),
		newCraftCmd(logger),
		newReplayCmd(logger),
	)

	return cmd
}

func newTCPCmd(logger *zap.Logger) *cobra.Command {
	var (
		target     string
		rate       int
		duration   time.Duration
		payload    string
		payloadSize int
		connections int
	)

	cmd := &cobra.Command{
		Use:   "tcp [target:port]",
		Short: "Generate TCP traffic",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := args[0]
			generator := generate.NewTCPGenerator(target, generate.TCPGeneratorOptions{
				Rate:        rate,
				Duration:    duration,
				Payload:     payload,
				PayloadSize: payloadSize,
				Connections: connections,
			}, logger)

			return generator.Run(cmd.Context(), cmd.OutOrStdout())
		},
	}

	cmd.Flags().IntVar(&rate, "rate", 1000, "Packets per second")
	cmd.Flags().DurationVar(&duration, "duration", 30*time.Second, "Test duration")
	cmd.Flags().StringVar(&payload, "payload", "", "Custom payload (hex)")
	cmd.Flags().IntVar(&payloadSize, "payload-size", 1024, "Payload size in bytes")
	cmd.Flags().IntVar(&connections, "connections", 1, "Number of concurrent connections")

	return cmd
}

func newUDPCmd(logger *zap.Logger) *cobra.Command {
	var (
		target      string
		rate        int
		duration    time.Duration
		payload     string
		payloadSize int
	)

	cmd := &cobra.Command{
		Use:   "udp [target:port]",
		Short: "Generate UDP traffic",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := args[0]
			generator := generate.NewUDPGenerator(target, generate.UDPGeneratorOptions{
				Rate:        rate,
				Duration:    duration,
				Payload:     payload,
				PayloadSize: payloadSize,
			}, logger)

			return generator.Run(cmd.Context(), cmd.OutOrStdout())
		},
	}

	cmd.Flags().IntVar(&rate, "rate", 10000, "Packets per second")
	cmd.Flags().DurationVar(&duration, "duration", 30*time.Second, "Test duration")
	cmd.Flags().StringVar(&payload, "payload", "", "Custom payload (hex)")
	cmd.Flags().IntVar(&payloadSize, "payload-size", 512, "Payload size in bytes")

	return cmd
}

func newCraftCmd(logger *zap.Logger) *cobra.Command {
	var (
		ethSrc   string
		ethDst   string
		ipSrc    string
		ipDst    string
		ipProto  string
		tcpSrc   int
		tcpDst   int
		tcpFlags string
		udpSrc   int
		udpDst   int
		icmpType int
		icmpCode int
		count    int
		output   string
	)

	cmd := &cobra.Command{
		Use:   "craft",
		Short: "Craft custom packets",
		RunE: func(cmd *cobra.Command, args []string) error {
			crafter := generate.NewPacketCrafter(generate.CraftOptions{
				EthSrc:   ethSrc,
				EthDst:   ethDst,
				IPSrc:    ipSrc,
				IPDst:    ipDst,
				IPProto:  ipProto,
				TCPSrc:   tcpSrc,
				TCPDst:   tcpDst,
				TCPFlags: tcpFlags,
				UDPSrc:   udpSrc,
				UDPDst:   udpDst,
				ICMPType: icmpType,
				ICMPCode: icmpCode,
				Count:    count,
				Output:   output,
			}, logger)

			return crafter.Run(cmd.Context(), cmd.OutOrStdout())
		},
	}

	cmd.Flags().StringVar(&ethSrc, "eth-src", "", "Source MAC address")
	cmd.Flags().StringVar(&ethDst, "eth-dst", "ff:ff:ff:ff:ff:ff", "Destination MAC address")
	cmd.Flags().StringVar(&ipSrc, "ip-src", "", "Source IP address")
	cmd.Flags().StringVar(&ipDst, "ip-dst", "", "Destination IP address (required)")
	cmd.Flags().StringVar(&ipProto, "ip-proto", "tcp", "IP protocol (tcp, udp, icmp)")
	cmd.Flags().IntVar(&tcpSrc, "tcp-src", 0, "TCP source port")
	cmd.Flags().IntVar(&tcpDst, "tcp-dst", 0, "TCP destination port")
	cmd.Flags().StringVar(&tcpFlags, "tcp-flags", "", "TCP flags (SYN, ACK, FIN, RST, PSH, URG)")
	cmd.Flags().IntVar(&udpSrc, "udp-src", 0, "UDP source port")
	cmd.Flags().IntVar(&udpDst, "udp-dst", 0, "UDP destination port")
	cmd.Flags().IntVar(&icmpType, "icmp-type", 8, "ICMP type")
	cmd.Flags().IntVar(&icmpCode, "icmp-code", 0, "ICMP code")
	cmd.Flags().IntVar(&count, "count", 1, "Number of packets")
	cmd.Flags().StringVar(&output, "output", "", "Output pcap file")

	return cmd
}

func newReplayCmd(logger *zap.Logger) *cobra.Command {
	var (
		input    string
		rate     int
		loop     bool
		realtime bool
	)

	cmd := &cobra.Command{
		Use:   "replay [pcap-file]",
		Short: "Replay captured traffic",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			input := args[0]
			replayer := generate.NewReplayer(input, generate.ReplayOptions{
				Rate:     rate,
				Loop:     loop,
				Realtime: realtime,
			}, logger)

			return replayer.Run(cmd.Context(), cmd.OutOrStdout())
		},
	}

	cmd.Flags().IntVar(&rate, "rate", 0, "Packets per second (0 = as fast as possible)")
	cmd.Flags().BoolVar(&loop, "loop", false, "Loop playback")
	cmd.Flags().BoolVar(&realtime, "realtime", false, "Preserve inter-packet timing")

	return cmd
}