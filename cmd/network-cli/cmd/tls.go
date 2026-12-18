package cmd

import (
	"crypto/tls"
	"fmt"
	"net"
	"time"

	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

func newTLSCommand(logger *zap.Logger) *cobra.Command {
	var (
		port    int
		timeout time.Duration
	)
	cmd := &cobra.Command{
		Use:   "tls [host]",
		Short: "Inspect a TLS endpoint certificate",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			host := args[0]
			addr := net.JoinHostPort(host, fmt.Sprintf("%d", port))
			conn, err := tls.DialWithDialer(&net.Dialer{Timeout: timeout}, "tcp", addr, &tls.Config{MinVersion: tls.VersionTLS12})
			if err != nil {
				return err
			}
			defer conn.Close()
			state := conn.ConnectionState()
			logger.Info("tls handshake", zap.String("host", host), zap.Uint16("version", state.Version))
			fmt.Fprintf(cmd.OutOrStdout(), "host=%s tls_version=%d cipher_suite=%s\n", host, state.Version, tls.CipherSuiteName(state.CipherSuite))
			for _, cert := range state.PeerCertificates {
				fmt.Fprintf(cmd.OutOrStdout(), "subject=%s issuer=%s not_after=%s\n", cert.Subject, cert.Issuer, cert.NotAfter.Format(time.RFC3339))
			}
			return nil
		},
	}
	cmd.Flags().IntVar(&port, "port", 443, "TLS port")
	cmd.Flags().DurationVar(&timeout, "timeout", 5*time.Second, "Connection timeout")
	return cmd
}
