package main

import (
	"bytes"
	"strings"
	"testing"
)

func load(t *testing.T) *Report {
	t.Helper()
	r, err := Load("testdata/in")
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// Packages come from the file names, sorted; a scenario is failed when a step
// failed and undefined when a step is undefined.
func TestLoadGroupsByPackageAndRollsUpStatus(t *testing.T) {
	r := load(t)
	if len(r.Packages) != 2 || r.Packages[0].Path != "." || r.Packages[1].Path != "api/ui" {
		t.Fatalf("packages: %+v", r.Packages)
	}
	media := r.Packages[1].Features[0]
	if media.Name != "Media upload" || media.Suite != "Media" || media.Status != "failed" {
		t.Fatalf("feature: %+v", media)
	}
	if media.Scenarios[0].Status != "passed" || media.Scenarios[1].Status != "failed" {
		t.Fatalf("scenarios: %+v", media.Scenarios)
	}
	if got := r.Packages[0].Features[0].Scenarios[0].Status; got != "undefined" {
		t.Fatalf("root scenario: %s", got)
	}
	if r.Totals.Scenarios != 5 || r.Totals.Passed != 3 || r.Totals.Failed != 1 || r.Totals.Undefined != 1 {
		t.Fatalf("totals: %+v", r.Totals)
	}
	if media.Scenarios[1].Steps[1].Error != "expected 400, got 201" {
		t.Fatalf("error not kept: %+v", media.Scenarios[1].Steps[1])
	}
	if got := media.Scenarios[0].Steps[1].Rows; len(got) != 2 || got[1][0] != "a.png" {
		t.Fatalf("table rows: %v", got)
	}
}

// The run summary shows the totals, the failures with their failing step and
// error first, then every package and feature as collapsible sections.
func TestSummaryListsFailuresAndNavigation(t *testing.T) {
	var b bytes.Buffer
	if err := WriteSummary(&b, load(t), "Run 7", 1<<20); err != nil {
		t.Fatal(err)
	}
	s := b.String()
	for _, want := range []string{
		"Run 7", "5 Szenarien", "3 bestanden", "1 fehlgeschlagen", "1 undefiniert",
		"the upload fails", "expected 400, got 201",
		"<details>", "api/ui", "Media upload",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("summary lacks %q:\n%s", want, s)
		}
	}
	if strings.Contains(s, "<b>is refused</b>") {
		t.Errorf("scenario names must be escaped:\n%s", s)
	}
}

// When the summary would pass GitHub's size limit the passed scenario lists go,
// the failures stay.
func TestSummaryStaysUnderTheLimit(t *testing.T) {
	var b bytes.Buffer
	if err := WriteSummary(&b, load(t), "Run 7", 1200); err != nil {
		t.Fatal(err)
	}
	if b.Len() > 1200 {
		t.Fatalf("summary has %d bytes", b.Len())
	}
	if !strings.Contains(b.String(), "expected 400, got 201") {
		t.Fatalf("failure dropped:\n%s", b.String())
	}
}

// The page carries the report as data; text from feature files can never close
// the script element.
func TestHTMLEmbedsTheReportSafely(t *testing.T) {
	var b bytes.Buffer
	if err := WriteHTML(&b, load(t), "Run 7"); err != nil {
		t.Fatal(err)
	}
	s := b.String()
	if !strings.Contains(s, "Media upload") || !strings.Contains(s, "<title>Run 7") {
		t.Fatalf("page lacks the report")
	}
	if strings.Count(s, "</script>") != strings.Count(s, "<script") {
		t.Fatalf("feature text closed a script element")
	}
}

// The rows of one Scenario Outline share its name; the report numbers them.
func TestOutlineExamplesAreNumbered(t *testing.T) {
	r := load(t)
	var outline *Feature
	for _, f := range r.Packages[1].Features {
		if f.Name == "Outline feature" {
			outline = f
		}
	}
	if outline == nil {
		t.Fatal("outline feature missing")
	}
	if outline.Scenarios[0].Name != "Sizes are checked · Beispiel 1" || outline.Scenarios[1].Name != "Sizes are checked · Beispiel 2" {
		t.Fatalf("names: %q, %q", outline.Scenarios[0].Name, outline.Scenarios[1].Name)
	}
}
