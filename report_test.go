package tests

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cucumber/godog"
)

func TestReportFormatIsPrettyWithoutReportDir(t *testing.T) {
	if got := reportFormat("", "api/ui", "Media"); got != "pretty" {
		t.Fatalf("got %q", got)
	}
}

// With GODOG_REPORT_DIR the suite also writes Cucumber JSON, named after its
// package and suite so the report can group by package.
func TestReportFormatAddsCucumberFile(t *testing.T) {
	got := reportFormat("/r", "api/ui", "Media")
	if want := "pretty,cucumber:/r/api~ui__Media.json"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestReportFileNameOfRootPackage(t *testing.T) {
	if got := reportFileName(".", "Root"); got != "__Root.json" {
		t.Fatalf("got %q", got)
	}
}

func TestModulePackageWalksUpToGoMod(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "api", "ui")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if got := modulePackage(dir); got != "api/ui" {
		t.Fatalf("got %q", got)
	}
	if got := modulePackage(root); got != "." {
		t.Fatalf("root: got %q", got)
	}
}

func TestModulePackageWithoutGoModIsTheDirName(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "lonely")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if got := modulePackage(dir); got != "lonely" {
		t.Fatalf("got %q", got)
	}
}

// The whole path: a suite run through InitializeTests with GODOG_REPORT_DIR
// leaves a Cucumber JSON file holding its feature.
func TestInitializeTestsWritesCucumberReport(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(ReportDirEnv, dir)
	InitializeTests(t, func(ctx *godog.ScenarioContext) {
		ctx.Step(`^a step that passes$`, func() error { return nil })
	}, "testdata/report.feature", "ReportSample")

	data, err := os.ReadFile(filepath.Clean(filepath.Join(dir, "__ReportSample.json")))
	if err != nil {
		t.Fatal(err)
	}
	var features []struct {
		Name     string `json:"name"`
		Elements []struct {
			Steps []struct {
				Result struct {
					Status string `json:"status"`
				} `json:"result"`
			} `json:"steps"`
		} `json:"elements"`
	}
	if err := json.Unmarshal(data, &features); err != nil {
		t.Fatalf("not Cucumber JSON: %v\n%s", err, data)
	}
	if len(features) != 1 || features[0].Name != "Report sample" ||
		features[0].Elements[0].Steps[0].Result.Status != "passed" {
		t.Fatalf("unexpected report: %s", data)
	}
}

// godog splits Format at "," and a formatter from its file at the first ":",
// so suite names carrying them must not reach the file name unchanged. A
// suite name with a comma made the whole suite fail ("unregistered
// formatter name") before any scenario ran.
func TestReportFileNameReplacesFormatSeparators(t *testing.T) {
	got := reportFileName("api/ui", `Uploads, graph HTTP: and "PostgreSQL"/x`)
	if strings.ContainsAny(got, `,:"/\`) {
		t.Fatalf("separator left in %q", got)
	}
	if want := "api~ui__Uploads_ graph HTTP_ and _PostgreSQL__x.json"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSuiteWithCommaRunsAndReports(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(ReportDirEnv, dir)
	InitializeTests(t, func(ctx *godog.ScenarioContext) {
		ctx.Step(`^a step that passes$`, func() error { return nil })
	}, "testdata/report.feature", "Report, with a comma")
	if _, err := os.Stat(filepath.Join(dir, "__Report_ with a comma.json")); err != nil {
		t.Fatal(err)
	}
}
