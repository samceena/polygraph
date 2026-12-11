package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/samceena/polygraph/pkg/analyzer"
)

type jsonReport struct {
	Summary  jsonSummary        `json:"summary"`
	Findings []analyzer.Finding `json:"findings"`
	NotRun   []string           `json:"notRun"`
}

type jsonSummary struct {
	Total    int `json:"total"`
	Critical int `json:"critical"`
	High     int `json:"high"`
	Medium   int `json:"medium"`
	Low      int `json:"low"`
	Info     int `json:"info"`
}

func writeJSON(w io.Writer, r Report) error {
	counts := countBySeverity(r.Findings)
	out := jsonReport{
		Summary: jsonSummary{
			Total:    len(r.Findings),
			Critical: counts[analyzer.SeverityCritical],
			High:     counts[analyzer.SeverityHigh],
			Medium:   counts[analyzer.SeverityMedium],
			Low:      counts[analyzer.SeverityLow],
			Info:     counts[analyzer.SeverityInfo],
		},
		Findings: r.Findings,
		NotRun:   r.NotRun,
	}

	if out.Findings == nil {
		out.Findings = []analyzer.Finding{}
	}
	if out.NotRun == nil {
		out.NotRun = []string{}
	}

	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false) // this keeps <, > and & readable in messages and YAML
	if err := enc.Encode(out); err != nil {
		return fmt.Errorf("writing JSON: %w", err)
	}
	return nil
}
