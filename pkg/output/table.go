package output

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/samceena/polygraph/pkg/analyzer"
)

// writeTable renders r as a table for people reading a terminal.
func writeTable(w io.Writer, r Report) error {
	var b strings.Builder

	if len(r.Findings) == 0 {
		b.WriteString("No findings.\n")
	} else {
		b.WriteString("SEVERITY\tCHECK\tNAMESPACE\tRESOURCE\tMESSAGE\n")
		for _, f := range r.Findings {
			fmt.Fprintf(&b, "%s\t%s\t%s\t%s/%s\t%s\n",
				f.Severity, f.CheckID, namespaceOrDash(f.Namespace),
				f.ResourceKind, f.ResourceName, f.Message)
		}
		fmt.Fprintf(&b, "\n%s\n", summary(r.Findings))
	}
	for _, id := range r.NotRun {
		fmt.Fprintf(&b, "%s is off by default, enable it with --enable-checks %s\n", id, id)
	}

	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	if _, err := io.WriteString(tw, b.String()); err != nil {
		return fmt.Errorf("writing table: %w", err)
	}
	if err := tw.Flush(); err != nil {
		return fmt.Errorf("writing table: %w", err)
	}
	return nil
}

// namespaceOrDash shows "-" for cluster scoped findings which have no namespace.
func namespaceOrDash(ns string) string {
	if ns == "" {
		return "-"
	}
	return ns
}

func summary(findings []analyzer.Finding) string {
	counts := map[analyzer.Severity]int{}
	for _, f := range findings {
		counts[f.Severity]++
	}

	var parts []string
	for s := analyzer.SeverityCritical; s >= analyzer.SeverityInfo; s-- {
		if n := counts[s]; n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", n, s))
		}
	}

	findingsWord := "findings"
	if len(findings) == 1 {
		findingsWord = "finding"
	}
	return fmt.Sprintf("%d %s; %s", len(findings), findingsWord, strings.Join(parts, ", "))
}
