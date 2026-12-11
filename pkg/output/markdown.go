package output

import (
	"fmt"
	"io"
	"strings"
)

// reportMarker is a hidden HTML comment. The GitHub Action searches for it
// to find and update its earlier PR comment instead of posting a new one.
const reportMarker = "<!-- polygraph-report -->"

// maxCommentLen is GitHub's limit for a PR comment. We stop adding rows
// well before it, to leave room for the footer.
const (
	maxCommentLen = 65536
	footerRoom    = 1000
)

func writeMarkdown(w io.Writer, r Report) error {
	var b strings.Builder
	b.WriteString(reportMarker + "\n")
	b.WriteString("### Polygraph NetworkPolicy report\n\n")

	if len(r.Findings) == 0 {
		b.WriteString("No findings. :white_check_mark:\n")
	} else {
		fmt.Fprintf(&b, "**%s**\n\n", summary(r.Findings))
		b.WriteString("| Severity | Check | Namespace | Resource | Message |\n")
		b.WriteString("|---|---|---|---|---|\n")

		for i, f := range r.Findings {
			row := fmt.Sprintf("| %s | %s | %s | `%s/%s` | %s |\n",
				f.Severity, f.CheckID, mdCell(namespaceOrDash(f.Namespace)),
				f.ResourceKind, mdCell(f.ResourceName), mdCell(f.Message))

			if b.Len()+len(row) > maxCommentLen-footerRoom {
				fmt.Fprintf(&b, "\n_…and %d more not shown. Run `kubectl polygraph analyze` locally for the full list._\n",
					len(r.Findings)-i)
				break
			}
			b.WriteString(row)
		}
	}

	if len(r.NotRun) > 0 {
		b.WriteString("\n")
		for _, id := range r.NotRun {
			fmt.Fprintf(&b, "_%s is off by default. Enable it with `--enable-checks %s`._\n", id, id)
		}
	}

	if _, err := io.WriteString(w, b.String()); err != nil {
		return fmt.Errorf("writing markdown: %w", err)
	}
	return nil
}

func mdCell(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	return strings.ReplaceAll(s, "\n", " ")
}
