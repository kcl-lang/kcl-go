package testing

import (
	"fmt"
	"io"
	"sort"
	"strings"
)

func DefaultReporter(output io.Writer) Reporter {
	return &PrettyReporter{
		Output: output,
	}
}

// Reporter defines the interface for reporting test results.
type Reporter interface {
	// Report is called with a channel that will contain test results.
	Report(result *TestResult) error
}

// PrettyReporter reports test results in a simple human readable format.
type PrettyReporter struct {
	Output  io.Writer
	Verbose bool
}

// Report prints the test report to the reporter's output.
func (r PrettyReporter) Report(result *TestResult) error {
	if result == nil {
		return nil
	}
	dirty := false
	var pass, fail, skip int

	var failures []*TestCaseInfo
	for _, info := range result.Info {
		if info.Pass() {
			pass++
		} else if info.Skip() {
			skip++
		} else if info.ErrMessage != "" {
			fail++
			failures = append(failures, &info)
		}
	}

	for _, info := range result.Info {
		fmt.Fprintln(r.Output, info.Format())
	}

	if dirty {
		r.hl()
	}

	total := pass + fail + skip

	r.hl()

	if pass != 0 {
		fmt.Fprintln(r.Output, "PASS:", fmt.Sprintf("%d/%d", pass, total))
	}

	if fail != 0 {
		fmt.Fprintln(r.Output, "FAIL:", fmt.Sprintf("%d/%d", fail, total))
	}

	if skip != 0 {
		fmt.Fprintln(r.Output, "SKIPPED:", fmt.Sprintf("%d/%d", skip, total))
	}

	if result.Coverage != nil && len(result.Coverage.Files) > 0 {
		r.reportCoverage(result.Coverage)
	}

	return nil
}

// reportCoverage prints the coverage summary line followed by one line per
// file, sorted by filename, in the same format as the report of the
// FormatTestReport API of the KCL test tool.
func (r PrettyReporter) reportCoverage(coverage *TestCoverageReport) {
	summary := coverage.Summary
	fmt.Fprintf(r.Output, "Coverage: %.1f%% (%d/%d) lines\n", summary.Percent, summary.Covered, summary.Executable)

	filenames := make([]string, 0, len(coverage.Files))
	for filename := range coverage.Files {
		filenames = append(filenames, filename)
	}
	sort.Strings(filenames)
	for _, filename := range filenames {
		file := coverage.Files[filename]
		fmt.Fprintf(r.Output, "  %s: %d/%d (%.1f%%)\n", filename, len(file.CoveredLines), len(file.ExecutableLines), file.Percent())
	}
}

func (r PrettyReporter) hl() {
	fmt.Fprintln(r.Output, strings.Repeat("-", 80))
}
