package capture

import (
	"fmt"
	"os"
	"time"

	"github.com/ARtorias742/network-cli/internal/capture"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

func NewCaptureCmd(logger *zap.Logger) *cobra.Command {
	var (
		iface       string
		filter      string
		count       int
		snaplen     int
		promisc     bool
		output      string
		format      string
		statsInt    time.Duration
		bufferSize  int
		timeout     time.Duration
	)

	cmd := &cobra.Command{
		Use:   "capture",
		Short: "Capture network packets",
		Long:  `Capture live network packets or analyze existing pcap files.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			opts := capture.Options{
				Interface:  iface,
				Filter:     filter,
				Count:      count,
				Snaplen:    snaplen,
				Promisc:    promisc,
				OutputFile: output,
				Format:     format,
				StatsInt:   statsInt,
				BufferSize: bufferSize,
				Timeout:    timeout,
			}

			capturer, err := capture.New(opts, logger)
			if err != nil {
				return fmt.Errorf("failed to create capturer: %w", err)
			}

			return capturer.Run(cmd.Context())
		},
	}

	cmd.Flags().StringVarP(&iface, "interface", "i", "", "Network interface (required for live capture)")
	cmd.Flags().StringVarP(&filter, "filter", "f", "", "BPF filter expression")
	cmd.Flags().IntVarP(&count, "count", "c", 0, "Number of packets to capture (0 = infinite)")
	cmd.Flags().IntVar(&snaplen, "snaplen", 65535, "Snapshot length")
	cmd.Flags().BoolVar(&promisc, "promisc", true, "Promiscuous mode")
	cmd.Flags().StringVarP(&output, "output", "o", "", "Output file (pcap format)")
	cmd.Flags().StringVar(&format, "format", "pcap", "Output format (pcap, json, csv)")
	cmd.Flags().DurationVar(&statsInt, "stats-interval", 0, "Statistics interval (0 = disabled)")
	cmd.Flags().IntVar(&bufferSize, "buffer-size", 1048576, "Kernel buffer size")
	cmd.Flags().DurationVar(&timeout, "timeout", 0, "Capture timeout (0 = no timeout)")

	// Analyze subcommand
	cmd.AddCommand(newAnalyzeCmd(logger))

	return cmd
}

func newAnalyzeCmd(logger *zap.Logger) *cobra.Command {
	var (
		input   string
		proto   string
		follow  bool
		stats   bool
		export  string
	)

	cmd := &cobra.Command{
		Use:   "analyze [pcap-file]",
		Short: "Analyze captured packets",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			input = args[0]

			// Verify file exists
			if _, err := os.Stat(input); err != nil {
				return fmt.Errorf("input file not found: %w", err)
			}

			analyzer := capture.NewAnalyzer(input, logger)

			if stats {
				return analyzer.PrintStats(cmd.OutOrStdout())
			}

			if proto != "" {
				return analyzer.FilterByProtocol(cmd.OutOrStdout(), proto, follow)
			}

			return analyzer.PrintSummary(cmd.OutOrStdout())
		},
	}

	cmd.Flags().StringVarP(&proto, "protocol", "p", "", "Filter by protocol (tcp, udp, icmp, dns, http, tls)")
	cmd.Flags().BoolVar(&follow, "follow-stream", false, "Follow TCP streams")
	cmd.Flags().BoolVar(&stats, "stats", false, "Show statistics only")
	cmd.Flags().StringVar(&export, "export", "", "Export to file (json, csv, pcap)")

	return cmd
}