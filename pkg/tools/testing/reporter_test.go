package testing

import (
	"bytes"
	"testing"
)

func TestPrettyReporter(t *testing.T) {
	var buf bytes.Buffer
	result := TestResult{
		Info: []TestCaseInfo{
			{
				Name:     "test_not_log_message",
				Duration: 1024,
			},
			{
				Name:       "test_foo",
				Duration:   1024,
				LogMessage: "log message",
			},
			{
				Name:       "test_bar",
				Duration:   2048,
				ErrMessage: "Error: assert failed",
			},
		},
	}

	r := PrettyReporter{
		Output:  &buf,
		Verbose: false,
	}
	if err := r.Report(&result); err != nil {
		t.Fatal(err)
	}

	exp := `test_not_log_message: PASS (1ms)
test_foo: PASS (1ms)
log message
test_bar: FAIL (2ms)
Error: assert failed
--------------------------------------------------------------------------------
PASS: 2/3
FAIL: 1/3
`

	if exp != buf.String() {
		t.Fatalf("Expected:\n\n%v\n\nGot:\n\n%v", exp, buf.String())
	}
}

// TestPrettyReporterCoverage checks the coverage section against the golden
// report of the KCL test tool, so that both print identical reports.
func TestPrettyReporterCoverage(t *testing.T) {
	var buf bytes.Buffer
	result := TestResult{
		Info: []TestCaseInfo{
			{
				Name:       "test_alpha",
				Duration:   1500,
				LogMessage: "hello from alpha",
			},
			{
				Name:       "test_beta",
				Duration:   3100,
				ErrMessage: "Error: boom",
			},
		},
		Coverage: &TestCoverageReport{
			Files: map[string]FileCoverage{
				"b.k": {
					ExecutableLines: []uint64{1},
				},
				"empty.k": {},
				"a.k": {
					CoveredLines:    []uint64{1, 2},
					ExecutableLines: []uint64{1, 2, 3},
				},
			},
			Summary: CoverageSummary{
				Covered:    2,
				Executable: 4,
				Percent:    50,
			},
		},
	}

	r := PrettyReporter{Output: &buf}
	if err := r.Report(&result); err != nil {
		t.Fatal(err)
	}

	exp := `test_alpha: PASS (1ms)
hello from alpha
test_beta: FAIL (3ms)
Error: boom
--------------------------------------------------------------------------------
PASS: 1/2
FAIL: 1/2
Coverage: 50.0% (2/4) lines
  a.k: 2/3 (66.7%)
  b.k: 0/1 (0.0%)
  empty.k: 0/0 (0.0%)
`

	if exp != buf.String() {
		t.Fatalf("Expected:\n\n%v\n\nGot:\n\n%v", exp, buf.String())
	}
}

// TestPrettyReporterEmptyCoverage checks that a coverage report without any
// file adds nothing to the report.
func TestPrettyReporterEmptyCoverage(t *testing.T) {
	var buf bytes.Buffer
	result := TestResult{
		Info: []TestCaseInfo{
			{
				Name:     "test_foo",
				Duration: 1024,
			},
		},
		Coverage: &TestCoverageReport{},
	}

	r := PrettyReporter{Output: &buf}
	if err := r.Report(&result); err != nil {
		t.Fatal(err)
	}

	exp := `test_foo: PASS (1ms)
--------------------------------------------------------------------------------
PASS: 1/1
`

	if exp != buf.String() {
		t.Fatalf("Expected:\n\n%v\n\nGot:\n\n%v", exp, buf.String())
	}
}
