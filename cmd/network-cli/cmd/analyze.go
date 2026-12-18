package cmd

import (
	"fmt"
	"os"

	"github.com/ARtorias742/network-cli/internal/capture"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

func newAnalyzeCmd(logger *zap.Logger) *cobra.Command {
	var (
		proto  string
		follow bool
		stats  bool
	)
	cmd := &cobra.Command{
		Use:   "analyze [pcap-file]",
		Short: "Analyze captured packets",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := os.Stat(args[0]); err != nil {
				return fmt.Errorf("input file not found: %w", err)
			}
			analyzer := capture.NewAnalyzer(args[0], logger)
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
	return cmd
}
