// Package output renders analyzer findings as table, JSON, SARIF (Static Analysis Results Interchange Format) or markdown
package output

import (
	"fmt"
	"io"

	"github.com/samceena/polygraph/pkg/analyzer"
)

type Format string

const (
	FormatTable    Format = "table"
	FormatJSON     Format = "json"
	FormatSARIF    Format = "sarif"
	FormatMarkdown Format = "markdown"
)

var Formats = []Format{FormatTable, FormatJSON, FormatSARIF, FormatMarkdown}

type Report struct {
	Findings []analyzer.Finding
	NotRun   []string
}

func ParseFormat(s string) (Format, error) {
	for _, f := range Formats {
		if string(f) == s {
			return f, nil
		}
	}
	return "", fmt.Errorf("unknown output format %q (want one of %v)", s, Formats)
}

func Write(w io.Writer, f Format, r Report) error {
	switch f {
	case FormatTable:
		return writeTable(w, r)
	case FormatJSON, FormatSARIF, FormatMarkdown:
		return fmt.Errorf("output format %q is not implemented yet", f)
	default:
		return fmt.Errorf("unknown output format %q", f)
	}
}
