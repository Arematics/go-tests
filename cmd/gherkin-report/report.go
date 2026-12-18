package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Report is every feature of one test run, grouped by Go package.
type Report struct {
	Packages []*Package `json:"packages"`
	Totals   Counts     `json:"totals"`
}

type Package struct {
	Path     string     `json:"path"`
	Features []*Feature `json:"features"`
	Counts   Counts     `json:"counts"`
}

type Feature struct {
	Name        string      `json:"name"`
	Description string      `json:"description,omitempty"`
	URI         string      `json:"uri"`
	Suite       string      `json:"suite"`
	Tags        []string    `json:"tags,omitempty"`
	Status      string      `json:"status"`
	DurationNS  int64       `json:"durationNs"`
	Scenarios   []*Scenario `json:"scenarios"`
	Counts      Counts      `json:"counts"`
}

type Scenario struct {
	Keyword    string   `json:"keyword"`
	Name       string   `json:"name"`
	Line       int      `json:"line"`
	Tags       []string `json:"tags,omitempty"`
	Status     string   `json:"status"`
	DurationNS int64    `json:"durationNs"`
	Steps      []*Step  `json:"steps"`
}

type Step struct {
	Keyword    string     `json:"keyword"`
	Text       string     `json:"text"`
	Line       int        `json:"line"`
	Status     string     `json:"status"`
	DurationNS int64      `json:"durationNs"`
	Error      string     `json:"error,omitempty"`
	DocString  string     `json:"docString,omitempty"`
	Rows       [][]string `json:"rows,omitempty"`
}

// Counts are scenario counts by status.
type Counts struct {
	Scenarios int   `json:"scenarios"`
	Passed    int   `json:"passed"`
	Failed    int   `json:"failed"`
	Skipped   int   `json:"skipped"`
	Undefined int   `json:"undefined"`
	Pending   int   `json:"pending"`
	NS        int64 `json:"durationNs"`
}

func (c *Counts) add(status string, ns int64) {
	c.Scenarios++
	c.NS += ns
	switch status {
	case "passed":
		c.Passed++
	case "failed":
		c.Failed++
	case "undefined":
		c.Undefined++
	case "pending":
		c.Pending++
	default:
		c.Skipped++
	}
}

// status is the worst status among the counted scenarios.
func (c Counts) status() string {
	switch {
	case c.Failed > 0:
		return "failed"
	case c.Undefined > 0:
		return "undefined"
	case c.Pending > 0:
		return "pending"
	case c.Passed == 0 && c.Scenarios > 0:
		return "skipped"
	}
	return "passed"
}

// cucumber* mirror godog's Cucumber JSON formatter.
type cucumberFeature struct {
	URI         string            `json:"uri"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Tags        []cucumberTag     `json:"tags"`
	Elements    []cucumberElement `json:"elements"`
}

type cucumberTag struct {
	Name string `json:"name"`
}

type cucumberElement struct {
	Keyword string         `json:"keyword"`
	Name    string         `json:"name"`
	Line    int            `json:"line"`
	Type    string         `json:"type"`
	Tags    []cucumberTag  `json:"tags"`
	Steps   []cucumberStep `json:"steps"`
}

type cucumberStep struct {
	Keyword   string `json:"keyword"`
	Name      string `json:"name"`
	Line      int    `json:"line"`
	DocString *struct {
		Value string `json:"value"`
	} `json:"doc_string"`
	Rows []struct {
		Cells []string `json:"cells"`
	} `json:"rows"`
	Result struct {
		Status   string `json:"status"`
		Duration int64  `json:"duration"`
		Error    string `json:"error_message"`
	} `json:"result"`
}

// Load reads every <package>__<suite>.json in dir (see go-tests'
// GODOG_REPORT_DIR) into one report.
func Load(dir string) (*Report, error) {
	files, err := filepath.Glob(filepath.Join(dir, "*.json"))
	if err != nil {
		return nil, err
	}
	byPath := map[string]*Package{}
	for _, file := range files {
		pkgPath, suite := splitFileName(filepath.Base(file))
		data, err := os.ReadFile(filepath.Clean(file))
		if err != nil {
			return nil, err
		}
		var features []cucumberFeature
		if len(strings.TrimSpace(string(data))) > 0 {
			if err := json.Unmarshal(data, &features); err != nil {
				return nil, fmt.Errorf("%s: %w", file, err)
			}
		}
		pkg := byPath[pkgPath]
		if pkg == nil {
			pkg = &Package{Path: pkgPath}
			byPath[pkgPath] = pkg
		}
		for _, cf := range features {
			pkg.Features = append(pkg.Features, convertFeature(cf, suite))
		}
	}

	r := &Report{}
	for _, pkg := range byPath {
		sort.SliceStable(pkg.Features, func(i, j int) bool { return pkg.Features[i].Name < pkg.Features[j].Name })
		for _, f := range pkg.Features {
			for _, s := range f.Scenarios {
				pkg.Counts.add(s.Status, s.DurationNS)
				r.Totals.add(s.Status, s.DurationNS)
			}
		}
		r.Packages = append(r.Packages, pkg)
	}
	sort.Slice(r.Packages, func(i, j int) bool { return r.Packages[i].Path < r.Packages[j].Path })
	return r, nil
}

// splitFileName undoes go-tests' reportFileName: api~ui__Media.json -> api/ui, Media.
func splitFileName(name string) (pkg, suite string) {
	name = strings.TrimSuffix(name, ".json")
	pkg, suite, found := strings.Cut(name, "__")
	if !found {
		return ".", name
	}
	if pkg == "" {
		return ".", suite
	}
	return strings.ReplaceAll(pkg, "~", "/"), suite
}

func convertFeature(cf cucumberFeature, suite string) *Feature {
	f := &Feature{
		Name:        cf.Name,
		Description: strings.TrimSpace(dedent(cf.Description)),
		URI:         cf.URI,
		Suite:       suite,
		Tags:        tagNames(cf.Tags),
	}
	var background []*Step
	for _, el := range cf.Elements {
		steps := convertSteps(el.Steps)
		if el.Type == "background" {
			background = steps
			continue
		}
		s := &Scenario{Keyword: el.Keyword, Name: el.Name, Line: el.Line, Tags: tagNames(el.Tags)}
		// godog repeats background steps inside each scenario; a separate
		// background element is merged in front for formatters that do not.
		if len(background) > 0 && (len(steps) == 0 || steps[0].Line != background[0].Line) {
			steps = append(append([]*Step{}, background...), steps...)
		}
		s.Steps = steps
		var c Counts
		for _, st := range steps {
			s.DurationNS += st.DurationNS
			switch st.Status {
			case "failed", "ambiguous":
				c.Failed++
			case "undefined":
				c.Undefined++
			case "pending":
				c.Pending++
			case "passed":
				c.Passed++
			default:
				c.Skipped++
			}
		}
		c.Scenarios = len(steps)
		s.Status = c.status()
		f.Scenarios = append(f.Scenarios, s)
		f.Counts.add(s.Status, s.DurationNS)
		f.DurationNS += s.DurationNS
	}
	numberOutlineExamples(f.Scenarios)
	f.Status = f.Counts.status()
	return f
}

// numberOutlineExamples appends "· Beispiel N" to the rows of a Scenario
// Outline, which otherwise all carry the outline's name.
func numberOutlineExamples(scenarios []*Scenario) {
	total := map[string]int{}
	for _, s := range scenarios {
		if strings.Contains(s.Keyword, "Outline") || strings.Contains(s.Keyword, "Template") {
			total[s.Name]++
		}
	}
	seen := map[string]int{}
	for _, s := range scenarios {
		if total[s.Name] > 1 {
			seen[s.Name]++
			s.Name = fmt.Sprintf("%s · Beispiel %d", s.Name, seen[s.Name])
		}
	}
}

func convertSteps(in []cucumberStep) []*Step {
	out := make([]*Step, 0, len(in))
	for _, cs := range in {
		st := &Step{
			Keyword:    strings.TrimSpace(cs.Keyword),
			Text:       cs.Name,
			Line:       cs.Line,
			Status:     cs.Result.Status,
			DurationNS: cs.Result.Duration,
			Error:      cs.Result.Error,
		}
		if st.Status == "" {
			st.Status = "skipped"
		}
		if cs.DocString != nil {
			st.DocString = cs.DocString.Value
		}
		for _, row := range cs.Rows {
			st.Rows = append(st.Rows, row.Cells)
		}
		out = append(out, st)
	}
	return out
}

func tagNames(tags []cucumberTag) []string {
	var out []string
	for _, t := range tags {
		out = append(out, t.Name)
	}
	return out
}

// dedent removes the indentation feature descriptions carry from the file.
func dedent(s string) string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	return strings.Join(lines, "\n")
}
