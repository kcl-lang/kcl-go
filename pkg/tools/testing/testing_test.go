package testing

import (
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"kcl-lang.io/kcl-go/pkg/spec/gpyrpc"
)

const coverageLib = `grade = lambda score: int -> str {
    result = "C"
    if score >= 90:
        result = "A"
    elif score >= 50:
        result = "B"
    result
}
`

const coverageLibTest = `test_grade_a = lambda {
    assert grade(95) == "A"
}

test_grade_c = lambda {
    assert grade(10) == "C"
}
`

// writeTestPackage writes the files of a KCL test package to a temporary
// directory and returns its path. The test tool generates a main file in
// the package directory while it runs, so the package is kept out of the
// repository tree.
func writeTestPackage(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// fileLineHits returns the lines of the file with the given base name that
// the "filename:line" keys of lineHits refer to.
func fileLineHits(t *testing.T, lineHits map[string]uint64, base string) map[uint64]bool {
	t.Helper()
	lines := make(map[uint64]bool)
	for key := range lineHits {
		idx := strings.LastIndex(key, ":")
		if idx < 0 {
			t.Fatalf("line hit key %q is not of the form filename:line", key)
		}
		if filepath.Base(key[:idx]) != base {
			continue
		}
		line, err := strconv.ParseUint(key[idx+1:], 10, 64)
		if err != nil {
			t.Fatalf("line hit key %q: %v", key, err)
		}
		lines[line] = true
	}
	return lines
}

// findFileCoverage returns the coverage of the file with the given base name.
func findFileCoverage(t *testing.T, report *TestCoverageReport, base string) FileCoverage {
	t.Helper()
	for filename, file := range report.Files {
		if filepath.Base(filename) == base {
			return file
		}
	}
	t.Fatalf("no coverage for %s in %v", base, report.Files)
	return FileCoverage{}
}

func TestNewTestArgs(t *testing.T) {
	execArgs := &gpyrpc.ExecProgramArgs{WorkDir: "work"}
	args := newTestArgs(&TestOptions{
		PkgList:   []string{"./..."},
		RunRegRxp: "test_grade",
		FailFast:  true,
		Coverage:  true,
		EvalOnce:  true,
	}, execArgs)

	if args.ExecArgs != execArgs {
		t.Errorf("ExecArgs = %v, want %v", args.ExecArgs, execArgs)
	}
	if !reflect.DeepEqual(args.PkgList, []string{"./..."}) {
		t.Errorf("PkgList = %v, want [./...]", args.PkgList)
	}
	if args.RunRegexp != "test_grade" {
		t.Errorf("RunRegexp = %q, want %q", args.RunRegexp, "test_grade")
	}
	if !args.FailFast {
		t.Error("FailFast is not forwarded")
	}
	if !args.Coverage {
		t.Error("Coverage is not forwarded")
	}
	if !args.EvalOnce {
		t.Error("EvalOnce is not forwarded")
	}
}

func TestNewTestResult(t *testing.T) {
	resp := &gpyrpc.TestResult{
		Info: []*gpyrpc.TestCaseInfo{
			{
				Name:       "test_a",
				Duration:   1500,
				LogMessage: "log",
				LineHits:   map[string]uint64{"a.k:1": 1, "a.k:2": 1},
			},
			{
				Name:     "test_b",
				Error:    "Error: assert failed",
				Duration: 2500,
				LineHits: map[string]uint64{"a.k:1": 1},
			},
		},
		Coverage: &gpyrpc.TestCoverageReport{
			Files: map[string]*gpyrpc.FileCoverage{
				"a.k": {
					Filename:        "a.k",
					CoveredLines:    []uint64{1, 2},
					ExecutableLines: []uint64{1, 2, 3},
					LineHits:        map[uint64]uint64{1: 2, 2: 1},
				},
			},
			Summary: &gpyrpc.CoverageSummary{Covered: 2, Executable: 3, Percent: 200.0 / 3},
		},
	}

	want := TestResult{
		Info: []TestCaseInfo{
			{
				Name:       "test_a",
				Duration:   1500,
				LogMessage: "log",
				LineHits:   map[string]uint64{"a.k:1": 1, "a.k:2": 1},
			},
			{
				Name:       "test_b",
				Duration:   2500,
				ErrMessage: "Error: assert failed",
				LineHits:   map[string]uint64{"a.k:1": 1},
			},
		},
		Coverage: &TestCoverageReport{
			Files: map[string]FileCoverage{
				"a.k": {
					Filename:        "a.k",
					CoveredLines:    []uint64{1, 2},
					ExecutableLines: []uint64{1, 2, 3},
					LineHits:        map[uint64]uint64{1: 2, 2: 1},
				},
			},
			Summary: CoverageSummary{Covered: 2, Executable: 3, Percent: 200.0 / 3},
		},
	}
	if got := newTestResult(resp, true); !reflect.DeepEqual(got, want) {
		t.Errorf("newTestResult() =\n%+v\nwant\n%+v", got, want)
	}

	// The coverage report is only set when it was requested.
	if got := newTestResult(resp, false); got.Coverage != nil {
		t.Errorf("Coverage = %+v, want nil when coverage is not requested", got.Coverage)
	}
	// A missing report still yields an empty, non-nil report on request.
	got := newTestResult(&gpyrpc.TestResult{}, true)
	if got.Coverage == nil || len(got.Coverage.Files) != 0 || got.Coverage.Summary != (CoverageSummary{}) {
		t.Errorf("Coverage = %+v, want an empty report", got.Coverage)
	}
}

func TestFileCoveragePercent(t *testing.T) {
	cases := []struct {
		file FileCoverage
		want float64
	}{
		{FileCoverage{CoveredLines: []uint64{1, 2}, ExecutableLines: []uint64{1, 2, 3, 4}}, 50},
		{FileCoverage{CoveredLines: []uint64{1}, ExecutableLines: []uint64{1}}, 100},
		{FileCoverage{ExecutableLines: []uint64{1}}, 0},
		{FileCoverage{}, 0},
	}
	for _, c := range cases {
		if got := c.file.Percent(); got != c.want {
			t.Errorf("%+v.Percent() = %v, want %v", c.file, got, c.want)
		}
	}
}

func TestTestCoverage(t *testing.T) {
	dir := writeTestPackage(t, map[string]string{
		"lib.k":      coverageLib,
		"lib_test.k": coverageLibTest,
	})

	result, err := Test(&TestOptions{PkgList: []string{dir}, Coverage: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Info) != 2 {
		t.Fatalf("got %d test cases, want 2: %+v", len(result.Info), result.Info)
	}

	// Each case reports the lines it entered itself: only test_grade_a
	// takes the "A" branch on line 4, and only test_grade_c evaluates the
	// elif condition on line 5.
	for _, info := range result.Info {
		if !info.Pass() {
			t.Fatalf("%s failed: %s", info.Name, info.ErrMessage)
		}
		lines := fileLineHits(t, info.LineHits, "lib.k")
		switch info.Name {
		case "test_grade_a":
			if !lines[4] || lines[5] {
				t.Errorf("%s entered lib.k lines %v, want line 4 and not line 5", info.Name, lines)
			}
		case "test_grade_c":
			if lines[4] || !lines[5] {
				t.Errorf("%s entered lib.k lines %v, want line 5 and not line 4", info.Name, lines)
			}
		default:
			t.Errorf("unexpected test case %s", info.Name)
		}
	}

	if result.Coverage == nil {
		t.Fatal("Coverage is nil, want a coverage report")
	}
	lib := findFileCoverage(t, result.Coverage, "lib.k")
	if filepath.Base(lib.Filename) != "lib.k" {
		t.Errorf("Filename = %q, want a path to lib.k", lib.Filename)
	}
	for _, line := range []uint64{4, 5, 6} {
		if !slices.Contains(lib.ExecutableLines, line) {
			t.Errorf("lib.k line %d is not executable: %v", line, lib.ExecutableLines)
		}
	}
	for _, line := range []uint64{4, 5} {
		if !slices.Contains(lib.CoveredLines, line) || lib.LineHits[line] == 0 {
			t.Errorf("lib.k line %d is not covered: %v, hits %v", line, lib.CoveredLines, lib.LineHits)
		}
	}
	// No case takes the "B" branch on line 6.
	if slices.Contains(lib.CoveredLines, 6) || lib.LineHits[6] != 0 {
		t.Errorf("lib.k line 6 is covered: %v, hits %v", lib.CoveredLines, lib.LineHits)
	}
	if percent := lib.Percent(); percent <= 0 || percent >= 100 {
		t.Errorf("lib.k coverage = %v%%, want partial coverage", percent)
	}

	summary := result.Coverage.Summary
	var covered, executable uint64
	for _, file := range result.Coverage.Files {
		covered += uint64(len(file.CoveredLines))
		executable += uint64(len(file.ExecutableLines))
	}
	if summary.Covered != covered || summary.Executable != executable {
		t.Errorf("Summary = %+v, want %d/%d lines rolled up from the files", summary, covered, executable)
	}
	if summary.Covered >= summary.Executable {
		t.Errorf("Summary = %+v, want an uncovered line", summary)
	}
	if want := 100 * float64(summary.Covered) / float64(summary.Executable); math.Abs(summary.Percent-want) > 1e-9 {
		t.Errorf("Summary.Percent = %v, want %v", summary.Percent, want)
	}
}

func TestTestWithoutCoverage(t *testing.T) {
	dir := writeTestPackage(t, map[string]string{
		"lib.k":      coverageLib,
		"lib_test.k": coverageLibTest,
	})

	result, err := Test(&TestOptions{PkgList: []string{dir}})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Info) != 2 {
		t.Fatalf("got %d test cases, want 2: %+v", len(result.Info), result.Info)
	}
	if result.Coverage != nil {
		t.Errorf("Coverage = %+v, want nil", result.Coverage)
	}
	for _, info := range result.Info {
		if len(info.LineHits) != 0 {
			t.Errorf("%s LineHits = %v, want none", info.Name, info.LineHits)
		}
	}
}

func TestTestEvalOnce(t *testing.T) {
	dir := writeTestPackage(t, map[string]string{
		"lib.k": coverageLib,
		"lib_test.k": coverageLibTest + `
test_grade_b = lambda {
    assert grade(60) == "A"
}
`,
	})

	status := func(result TestResult) map[string]bool {
		passed := make(map[string]bool)
		for _, info := range result.Info {
			passed[info.Name] = info.Pass()
		}
		return passed
	}
	want := map[string]bool{"test_grade_a": true, "test_grade_c": true, "test_grade_b": false}

	for _, evalOnce := range []bool{false, true} {
		result, err := Test(&TestOptions{PkgList: []string{dir}, EvalOnce: evalOnce})
		if err != nil {
			t.Fatalf("EvalOnce=%v: %v", evalOnce, err)
		}
		if got := status(result); !reflect.DeepEqual(got, want) {
			t.Errorf("EvalOnce=%v: got %v, want %v", evalOnce, got, want)
		}
		for _, info := range result.Info {
			if info.Fail() && !strings.Contains(info.ErrMessage, "Error") {
				t.Errorf("EvalOnce=%v: %s error = %q, want an evaluation error", evalOnce, info.Name, info.ErrMessage)
			}
		}
	}
}
