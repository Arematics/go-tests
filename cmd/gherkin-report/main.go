// Command gherkin-report renders the Cucumber JSON files that go-tests writes
// with GODOG_REPORT_DIR as one self-contained HTML page (navigation by package
// and feature, search, status filter, every step with its duration and
// error) and, optionally, as Markdown for a GitHub Actions job summary.
//
//	go run github.com/Arematics/go-tests/cmd/gherkin-report@latest \
//	  -in .ci/gherkin -html gherkin-report.html -summary "$GITHUB_STEP_SUMMARY"
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"html/template"
	"io"
	"os"
)

//go:embed page.html
var pageHTML string

var page = template.Must(template.New("page").Parse(pageHTML))

// WriteHTML writes the report page. html/template encodes the report as JSON
// inside the script element, so feature text cannot end it.
func WriteHTML(w io.Writer, r *Report, title string) error {
	return page.Execute(w, struct {
		Title  string
		Report *Report
	}{title, r})
}

func main() {
	in := flag.String("in", ".ci/gherkin", "directory of <package>__<suite>.json files")
	htmlOut := flag.String("html", "gherkin-report.html", "HTML page to write; empty for none")
	summary := flag.String("summary", "", "Markdown file to append the summary to, e.g. $GITHUB_STEP_SUMMARY")
	title := flag.String("title", "Gherkin-Testfälle", "title of the page and the summary")
	flag.Parse()

	r, err := Load(*in)
	if err != nil {
		fail(err)
	}
	if *htmlOut != "" {
		f, err := os.Create(*htmlOut)
		if err != nil {
			fail(err)
		}
		if err := WriteHTML(f, r, *title); err != nil {
			fail(err)
		}
		if err := f.Close(); err != nil {
			fail(err)
		}
	}
	if *summary != "" {
		f, err := os.OpenFile(*summary, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			fail(err)
		}
		// GitHub accepts 1 MiB per step summary; leave room for other lines.
		if err := WriteSummary(f, r, *title, 900<<10); err != nil {
			fail(err)
		}
		if err := f.Close(); err != nil {
			fail(err)
		}
	}
	fmt.Printf("%d Features, %s\n", featureCount(r), countsLine(r.Totals))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "gherkin-report:", err)
	os.Exit(1)
}
