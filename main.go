package tests

import (
	"github.com/cucumber/godog"
	"github.com/cucumber/godog/colors"
	"os"
	"path/filepath"
	"testing"
)

var Test *testing.T

// InitializeTests is a generic utility to run Godog tests for any package.
// It reduces redundant initialization logic across packages.
func InitializeTests(t *testing.T, initializer func(ctx *godog.ScenarioContext), featurePath string, suiteName string) {
	Test = t
	format := "pretty"
	if dir := os.Getenv(ReportDirEnv); dir != "" {
		dir = filepath.Clean(dir)
		if err := os.MkdirAll(dir, 0o750); err != nil {
			t.Fatalf("report directory %s: %v", dir, err)
		}
		cwd, _ := os.Getwd()
		format = reportFormat(dir, modulePackage(cwd), suiteName)
	}
	options := &godog.Options{
		Format: format,                    // pretty, plus Cucumber JSON with GODOG_REPORT_DIR
		Output: colors.Colored(os.Stdout), // Enable colored output
		Paths:  []string{featurePath},     // Path to the feature files
	}

	// Build the Godog test suite
	suite := godog.TestSuite{
		Name:                suiteName,
		ScenarioInitializer: initializer, // Initialize package-specific steps dynamically
		Options:             options,
	}

	// Run the test suite and fail the test execution on failure
	if status := suite.Run(); status != 0 {
		t.Fail()
	}
}
