package cli

import (
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"

	"github.com/samceena/polygraph/pkg/analyzer"
	"github.com/samceena/polygraph/pkg/loader"
)

func newAnalyzeCommand() *cobra.Command {
	var files []string

	cmd := &cobra.Command{
		Use:   "analyze",
		Short: "Analyze NetworkPolicies in YAML files",
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(files) == 0 {
				return fmt.Errorf("-f is required")
			}

			in, err := loader.LoadFiles(files)
			if err != nil {
				return fmt.Errorf("loading files: %w", err)
			}
			slog.Debug(
				"loaded input",
				"namespaces", len(in.Namespaces),
				"policies", len(in.NetworkPolicies),
				"workloads", len(in.Workloads),
			)
			findings, err := analyzer.Analyze(in, analyzer.DefaultOptions())
			if err != nil {
				return err
			}
			slog.Debug("analysis done", "findings", len(findings))

			out := cmd.OutOrStdout()
			for _, f := range findings {
				if _, err := fmt.Fprintf(out, "%-8s %s %s/%s %s\n", f.Severity, f.CheckID, f.ResourceKind, f.ResourceName, f.Message); err != nil {
					return fmt.Errorf("writing output: %w", err)
				}

			}
			return nil
		},
	}
	cmd.Flags().StringSliceVarP(&files, "filename", "f", nil, "YAML files or directories to analyze")
	return cmd
}
