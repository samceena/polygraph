// Package cli implements the kubectl-polygraph command line.
package cli

import (
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

// These will be set at build time
var (
	version = "dev"
	commit  = "none"
)

// Execute runs the kubectl-polygraph command. It's what main calls.
func Execute() error {
	return newRootCommand().Execute()
}

func newRootCommand() *cobra.Command {
	var verbose bool

	root := &cobra.Command{
		Use:          "kubectl-polygraph",
		Short:        "Audit Kubernetes NetworkPolicies for gaps and overly permissive rules",
		Version:      version + " (" + commit + ")",
		SilenceUsage: true,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			level := slog.LevelInfo
			if verbose {
				level = slog.LevelDebug
			}
			handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level})
			slog.SetDefault(slog.New(handler))
		},
	}
	root.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "print debug logs to stderr")
	root.AddCommand(newAnalyzeCommand())
	return root
}
