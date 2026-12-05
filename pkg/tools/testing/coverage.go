package testing

import "kcl-lang.io/kcl-go/pkg/spec/gpyrpc"

// TestCoverageReport is the line coverage of a test run, aggregated over
// all of its test cases.
type TestCoverageReport struct {
	// Files maps each source file path to the coverage of that file.
	Files map[string]FileCoverage
	// Summary rolls up the coverage of all the files.
	Summary CoverageSummary
}

// FileCoverage is the line coverage of a single KCL source file.
type FileCoverage struct {
	// Filename is the path of the source file.
	Filename string
	// CoveredLines lists, in ascending order, the executable lines that
	// were entered at least once.
	CoveredLines []uint64
	// ExecutableLines lists, in ascending order, the lines that contain
	// an executable statement, i.e. the lines that can be covered.
	ExecutableLines []uint64
	// LineHits maps each line number (1-based) to the number of times the
	// line was entered.
	LineHits map[uint64]uint64
}

// Percent returns the percentage, from 0 to 100, of the executable lines
// of the file that were covered. It is 0 when the file has no executable
// lines.
func (f FileCoverage) Percent() float64 {
	if len(f.ExecutableLines) == 0 {
		return 0
	}
	return 100 * float64(len(f.CoveredLines)) / float64(len(f.ExecutableLines))
}

// CoverageSummary rolls up the coverage of all the files of a
// TestCoverageReport.
type CoverageSummary struct {
	// Covered is the number of executable lines entered at least once.
	Covered uint64
	// Executable is the total number of executable lines.
	Executable uint64
	// Percent is the percentage, from 0 to 100, of the executable lines
	// that were covered.
	Percent float64
}

// newTestCoverageReport converts the coverage report of the Test RPC.
func newTestCoverageReport(report *gpyrpc.TestCoverageReport) *TestCoverageReport {
	files := make(map[string]FileCoverage, len(report.GetFiles()))
	for filename, file := range report.GetFiles() {
		files[filename] = FileCoverage{
			Filename:        file.GetFilename(),
			CoveredLines:    file.GetCoveredLines(),
			ExecutableLines: file.GetExecutableLines(),
			LineHits:        file.GetLineHits(),
		}
	}
	summary := report.GetSummary()
	return &TestCoverageReport{
		Files: files,
		Summary: CoverageSummary{
			Covered:    summary.GetCovered(),
			Executable: summary.GetExecutable(),
			Percent:    summary.GetPercent(),
		},
	}
}
