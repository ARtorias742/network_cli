package cmd

import (
	"fmt"

	"github.com/ARtorias742/network-cli/cmd/network-cli/cmd/capture"
	"github.com/ARtorias742/network-cli/cmd/network-cli/cmd/diag"
	"github.com/ARtorias742/network-cli/cmd/network-cli/cmd/generate"
	"github.com/ARtorias742/network-cli/pkg/config"
	"github.com/spf13/cobra"
	"go.uber.org/zap"
)

func NewRootCmd(logger *zap.Logger, version, commit, buildDate string) *cobra.Command {
	cfg, _ := config.Load()

	rootCmd := &cobra.Command{
		Use:               "network-cli",
		Short:             "Advanced network CLI tool for packet capture, analysis, and diagnostics",
		Long:              `network-cli is a production-ready network tool covering packet capture, protocol analysis, network diagnostics, and traffic generation.`,
		Version:           fmt.Sprintf("%s (commit: %s, built: %s)", version, commit, buildDate),
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error { return nil },
		SilenceUsage:      true,
		SilenceErrors:     true,
	}

	// Global flags
	rootCmd.PersistentFlags().StringP("config", "c", "", "Config file path")
	rootCmd.PersistentFlags().String("log-level", cfg.Log.Level, "Log level (debug, info, warn, error)")
	rootCmd.PersistentFlags().String("log-format", cfg.Log.Format, "Log format (json, console)")
	rootCmd.PersistentFlags().Bool("no-color", false, "Disable colored output")

	// Add subcommands
	rootCmd.AddCommand(
		capture.NewCaptureCmd(logger),
		diag.NewDiagCmd(logger),
		generate.NewGenerateCmd(logger),
		newAnalyzeCmd(logger),
		newTLSCommand(logger),
		newVersionCmd(version, commit, buildDate),
		newCompletionCmd(),
	)

	return rootCmd
}

func newVersionCmd(version, commit, buildDate string) *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("network-cli %s\n", version)
			fmt.Printf("Commit: %s\n", commit)
			fmt.Printf("Built: %s\n", buildDate)
		},
	}
}

func newCompletionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "completion [bash|zsh|fish|powershell]",
		Short: "Generate shell completion scripts",
		Args:  cobra.MaximumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			shell := "bash"
			if len(args) > 0 {
				shell = args[0]
			}
			switch shell {
			case "bash":
				cmd.Root().GenBashCompletion(cmd.OutOrStdout())
			case "zsh":
				cmd.Root().GenZshCompletion(cmd.OutOrStdout())
			case "fish":
				cmd.Root().GenFishCompletion(cmd.OutOrStdout(), true)
			case "powershell":
				cmd.Root().GenPowerShellCompletion(cmd.OutOrStdout())
			default:
				fmt.Fprintf(cmd.ErrOrStderr(), "Unsupported shell: %s\n", shell)
			}
		},
	}
}
