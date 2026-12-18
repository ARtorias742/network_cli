package diag

import (
	"fmt"
	"time"

	"github.com/ARtorias742/network-cli/internal/diag"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

func NewDiagCmd(logger *zap.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "diag",
		Short: "Network diagnostics tools",
		Long:  `Network diagnostic utilities including ping, traceroute, port scanning, and bandwidth testing.`,
	}

	cmd.AddCommand(
		newPingCmd(logger),
		newTracerouteCmd(logger),
		newPortscanCmd(logger),
		newDNSCommand(logger),
		newIperf3Cmd(logger),
		newWhoisCmd(logger),
	)

	return cmd
}

func newPingCmd(logger *zap.Logger) *cobra.Command {
	var (
		count     int
		interval  time.Duration
		size      int
		timeout   time.Duration
		ttl       int
		flood     bool
		numeric   bool
	)

	cmd := &cobra.Command{
		Use:   "ping [host]",
		Short: "Send ICMP echo requests",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			host := args[0]
			pinger := diag.NewPinger(host, diag.PingOptions{
				Count:    count,
				Interval: interval,
				Size:     size,
				Timeout:  timeout,
				TTL:      ttl,
				Flood:    flood,
				Numeric:  numeric,
			}, logger)

			return pinger.Run(cmd.Context(), cmd.OutOrStdout())
		},
	}

	cmd.Flags().IntVarP(&count, "count", "c", 4, "Number of packets")
	cmd.Flags().DurationVarP(&interval, "interval", "i", time.Second, "Interval between packets")
	cmd.Flags().IntVarP(&size, "size", "s", 56, "Packet size in bytes")
	cmd.Flags().DurationVarP(&timeout, "timeout", "W", 5*time.Second, "Response timeout")
	cmd.Flags().IntVar(&ttl, "ttl", 64, "Time to live")
	cmd.Flags().BoolVar(&flood, "flood", false, "Flood ping (requires root)")
	cmd.Flags().BoolVarP(&numeric, "numeric", "n", false, "Numeric output only")

	return cmd
}

func newTracerouteCmd(logger *zap.Logger) *cobra.Command {
	var (
		maxHops   int
		timeout   time.Duration
		port      int
		queries   int
		protocol  string
	)

	cmd := &cobra.Command{
		Use:   "traceroute [host]",
		Short: "Trace route to host",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			host := args[0]
			tracer := diag.NewTraceroute(host, diag.TracerouteOptions{
				MaxHops:  maxHops,
				Timeout:  timeout,
				Port:     port,
				Queries:  queries,
				Protocol: protocol,
			}, logger)

			return tracer.Run(cmd.Context(), cmd.OutOrStdout())
		},
	}

	cmd.Flags().IntVarP(&maxHops, "max-hops", "m", 30, "Maximum hops")
	cmd.Flags().DurationVar(&timeout, "timeout", 2*time.Second, "Per-hop timeout")
	cmd.Flags().IntVar(&port, "port", 33434, "Base UDP port")
	cmd.Flags().IntVar(&queries, "queries", 3, "Queries per hop")
	cmd.Flags().StringVar(&protocol, "protocol", "udp", "Protocol (udp, icmp, tcp)")

	return cmd
}

func newPortscanCmd(logger *zap.Logger) *cobra.Command {
	var (
		ports      string
		rate       int
		timeout    time.Duration
		retries    int
		ping       bool
		osDetect   bool
		serviceVer bool
	)

	cmd := &cobra.Command{
		Use:   "portscan [target]",
		Short: "Scan ports on target",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := args[0]
			scanner := diag.NewPortScanner(target, diag.PortscanOptions{
				Ports:       ports,
				Rate:        rate,
				Timeout:     timeout,
				Retries:     retries,
				Ping:        ping,
				OSDetect:    osDetect,
				ServiceVer:  serviceVer,
			}, logger)

			return scanner.Run(cmd.Context(), cmd.OutOrStdout())
		},
	}

	cmd.Flags().StringVarP(&ports, "ports", "p", "1-1000", "Port range (e.g., 80,443 or 1-1000)")
	cmd.Flags().IntVar(&rate, "rate", 1000, "Packets per second")
	cmd.Flags().DurationVar(&timeout, "timeout", 2*time.Second, "Connection timeout")
	cmd.Flags().IntVar(&retries, "retries", 1, "Retry attempts")
	cmd.Flags().BoolVar(&ping, "ping", true, "Ping host before scanning")
	cmd.Flags().BoolVar(&osDetect, "os-detect", false, "Attempt OS detection")
	cmd.Flags().BoolVar(&serviceVer, "service-version", false, "Detect service versions")

	return cmd
}

func newDNSCommand(logger *zap.Logger) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "dns [domain]",
		Short: "DNS lookup and analysis",
		Args:  cobra.ExactArgs(1),
	}

	cmd.AddCommand(
		newDNSLookupCmd(logger),
		newDNSZoneCmd(logger),
	)

	return cmd
}

func newDNSLookupCmd(logger *zap.Logger) *cobra.Command {
	var (
		server  string
		record  string
		trace   bool
	)

	cmd := &cobra.Command{
		Use:   "lookup [domain]",
		Short: "Perform DNS lookup",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			domain := args[0]
			resolver := diag.NewResolver(diag.ResolverOptions{
				Server: server,
				Record: record,
				Trace:  trace,
			}, logger)

			return resolver.Lookup(cmd.Context(), domain, cmd.OutOrStdout())
		},
	}

	cmd.Flags().StringVar(&server, "server", "", "DNS server to query")
	cmd.Flags().StringVar(&record, "record", "A", "Record type (A, AAAA, MX, TXT, NS, CNAME, ANY)")
	cmd.Flags().BoolVar(&trace, "trace", false, "Trace delegation path")

	return cmd
}

func newDNSZoneCmd(logger *zap.Logger) *cobra.Command {
	var (
		server string
		axfr   bool
	)

	cmd := &cobra.Command{
		Use:   "zone [domain]",
		Short: "Attempt zone transfer",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			domain := args[0]
			resolver := diag.NewResolver(diag.ResolverOptions{
				Server: server,
			}, logger)

			return resolver.ZoneTransfer(cmd.Context(), domain, axfr, cmd.OutOrStdout())
		},
	}

	cmd.Flags().StringVar(&server, "server", "", "Nameserver to query")
	cmd.Flags().BoolVar(&axfr, "axfr", true, "Use AXFR (default)")

	return cmd
}

func newIperf3Cmd(logger *zap.Logger) *cobra.Command {
	var (
		server   string
		port     int
		duration time.Duration
		parallel int
		reverse  bool
		udp      bool
		bandwidth string
	)

	cmd := &cobra.Command{
		Use:   "iperf3 [host]",
		Short: "Run bandwidth test (iperf3 compatible)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			host := args[0]
			tester := diag.NewIperf3(host, diag.Iperf3Options{
				Port:      port,
				Duration:  duration,
				Parallel:  parallel,
				Reverse:   reverse,
				UDP:       udp,
				Bandwidth: bandwidth,
			}, logger)

			return tester.Run(cmd.Context(), cmd.OutOrStdout())
		},
	}

	cmd.Flags().IntVar(&port, "port", 5201, "Server port")
	cmd.Flags().DurationVar(&duration, "time", 10*time.Second, "Test duration")
	cmd.Flags().IntVar(&parallel, "parallel", 1, "Parallel streams")
	cmd.Flags().BoolVar(&reverse, "reverse", false, "Run in reverse direction")
	cmd.Flags().BoolVar(&udp, "udp", false, "Use UDP instead of TCP")
	cmd.Flags().StringVar(&bandwidth, "bandwidth", "", "Target bandwidth (e.g., 100M, 1G)")

	return cmd
}

func newWhoisCmd(logger *zap.Logger) *cobra.Command {
	var (
		server string
	)

	cmd := &cobra.Command{
		Use:   "whois [domain|ip]",
		Short: "WHOIS lookup",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			target := args[0]
			client := diag.NewWhoisClient(diag.WhoisOptions{
				Server: server,
			}, logger)

			return client.Lookup(cmd.Context(), target, cmd.OutOrStdout())
		},
	}

	cmd.Flags().StringVar(&server, "server", "", "WHOIS server")

	return cmd
}