package main

import (
	"bytes"
	"fmt"
	"html"
	"io"
	"strings"
	"time"
)

var icon = map[string]string{
	"passed": "✅", "failed": "❌", "undefined": "❔", "pending": "⏸️", "skipped": "⏭️", "ambiguous": "❌",
}

// WriteSummary writes the report as GitHub-flavoured Markdown for the job
// summary ($GITHUB_STEP_SUMMARY): totals, the failed scenarios with their
// failing step, then every package and feature as collapsible sections.
// GitHub takes at most 1 MiB per step; above maxBytes the scenario lists of
// passed features go first, then all scenario lists, the failures never.
func WriteSummary(w io.Writer, r *Report, title string, maxBytes int) error {
	for _, detail := range []int{2, 1, 0} {
		var b bytes.Buffer
		writeSummary(&b, r, title, detail)
		if b.Len() <= maxBytes || detail == 0 {
			_, err := w.Write(b.Bytes())
			return err
		}
	}
	return nil
}

// detail: 2 every scenario, 1 scenarios of features that did not pass, 0 none.
func writeSummary(b *bytes.Buffer, r *Report, title string, detail int) {
	e := html.EscapeString
	fmt.Fprintf(b, "## %s\n\n", e(title))
	fmt.Fprintf(b, "%s **%s** in %d Features, %s\n\n", icon[r.Totals.status()], countsLine(r.Totals),
		featureCount(r), duration(r.Totals.NS))

	if r.Totals.Failed+r.Totals.Undefined+r.Totals.Pending > 0 {
		b.WriteString("### Nicht bestanden\n\n")
		for _, p := range r.Packages {
			for _, f := range p.Features {
				for _, s := range f.Scenarios {
					if s.Status == "passed" || s.Status == "skipped" {
						continue
					}
					fmt.Fprintf(b, "- %s `%s` · **%s** · %s\n", icon[s.Status], e(p.Path), e(f.Name), e(s.Name))
					for _, st := range s.Steps {
						if st.Status == "failed" || st.Status == "undefined" || st.Status == "pending" || st.Status == "ambiguous" {
							fmt.Fprintf(b, "  - %s %s %s\n", icon[st.Status], e(st.Keyword), e(st.Text))
							if st.Error != "" {
								fmt.Fprintf(b, "    <pre>%s</pre>\n", e(truncate(st.Error, 600)))
							}
							break
						}
					}
				}
			}
		}
		b.WriteString("\n")
	}

	b.WriteString("### Alle Features\n\n")
	for _, p := range r.Packages {
		fmt.Fprintf(b, "<details><summary>%s <code>%s</code> · %d Features · %s</summary>\n\n",
			icon[p.Counts.status()], e(p.Path), len(p.Features), countsLine(p.Counts))
		for _, f := range p.Features {
			showScenarios := detail == 2 || (detail == 1 && f.Status != "passed")
			if !showScenarios {
				fmt.Fprintf(b, "- %s %s · %s\n", icon[f.Status], e(f.Name), countsLine(f.Counts))
				continue
			}
			fmt.Fprintf(b, "<details><summary>%s %s · %s</summary>\n\n", icon[f.Status], e(f.Name), countsLine(f.Counts))
			for _, s := range f.Scenarios {
				fmt.Fprintf(b, "- %s %s\n", icon[s.Status], e(s.Name))
			}
			b.WriteString("\n</details>\n\n")
		}
		b.WriteString("\n</details>\n\n")
	}
}

func countsLine(c Counts) string {
	parts := []string{fmt.Sprintf("%d Szenarien", c.Scenarios), fmt.Sprintf("%d bestanden", c.Passed)}
	for _, x := range []struct {
		n    int
		word string
	}{{c.Failed, "fehlgeschlagen"}, {c.Undefined, "undefiniert"}, {c.Pending, "offen"}, {c.Skipped, "übersprungen"}} {
		if x.n > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", x.n, x.word))
		}
	}
	return strings.Join(parts, ", ")
}

func featureCount(r *Report) int {
	n := 0
	for _, p := range r.Packages {
		n += len(p.Features)
	}
	return n
}

func duration(ns int64) string {
	return time.Duration(ns).Round(time.Second).String()
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + " …"
}
