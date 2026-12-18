package tests

import (
	"os"
	"path/filepath"
	"strings"
)

// ReportDirEnv names the environment variable that turns on the Cucumber JSON
// report: every suite then also writes <dir>/<package>__<suite>.json, which
// cmd/gherkin-report renders as one HTML page. The directory must exist.
const ReportDirEnv = "GODOG_REPORT_DIR"

// reportFormat is the godog Format for a suite: always the pretty console
// output, plus a Cucumber JSON file when dir is set.
func reportFormat(dir, pkg, suite string) string {
	if dir == "" {
		return "pretty"
	}
	return "pretty,cucumber:" + filepath.Join(dir, reportFileName(pkg, suite))
}

// reportFileName encodes the package path with "~" for "/" (the root package
// is empty) so the report can recover it: api/ui + Media -> api~ui__Media.json.
func reportFileName(pkg, suite string) string {
	if pkg == "." {
		pkg = ""
	}
	return strings.ReplaceAll(pkg, "/", "~") + "__" + fileSafe.Replace(suite) + ".json"
}

// fileSafe keeps a suite name usable in godog's Format: it splits formatters
// at "," and a formatter from its file at ":". Path and quoting characters go
// too. A suite name with a comma made the suite fail before any scenario ran.
var fileSafe = strings.NewReplacer(",", "_", ":", "_", "/", "_", `\`, "_", `"`, "_", "*", "_", "?", "_", "<", "_", ">", "_", "|", "_")

// modulePackage is dir relative to the nearest directory above it holding a
// go.mod, "." for that directory itself, or dir's base name without one.
func modulePackage(dir string) string {
	for d := dir; ; {
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			rel, err := filepath.Rel(d, dir)
			if err != nil {
				break
			}
			return filepath.ToSlash(rel)
		}
		parent := filepath.Dir(d)
		if parent == d {
			break
		}
		d = parent
	}
	return filepath.Base(dir)
}
