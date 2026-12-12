// Package cli implements the kubectl-polygraph command line.
package cli

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/spf13/cobra"
)

// These will be set at build time
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// Execute runs the kubectl-polygraph command and returns the process exit code:
// 0 which means success
// 1 findings at or above --fail-on
// 2 usage or runtime error
func Execute() int {
	err := newRootCommand().Execute()
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errThreshold):
		return 1
	default:
		fmt.Fprintln(os.Stderr, "Error:", err)
		return 2
	}
}

func newRootCommand() *cobra.Command {
	var verbose bool

	v, c, _ := buildInfo()
	root := &cobra.Command{
		Use:           "kubectl-polygraph",
		Short:         "Audit Kubernetes NetworkPolicies for gaps and overly permissive rules",
		Version:       v + " (" + c + ")",
		SilenceUsage:  true,
		SilenceErrors: true,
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
	root.AddCommand(newChecksCommand())
	root.AddCommand(newVersionCommand())
	return root
}
