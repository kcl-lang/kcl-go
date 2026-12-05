package testing

import (
	"fmt"

	"kcl-lang.io/kcl-go/pkg/kcl"
	"kcl-lang.io/kcl-go/pkg/spec/gpyrpc"
)

type TestOptions struct {
	PkgList   []string
	RunRegRxp string
	FailFast  bool
	// Coverage collects line-level coverage while the tests run. The
	// aggregated report is returned in TestResult.Coverage and the lines
	// each test case entered in TestCaseInfo.LineHits.
	Coverage bool
	// EvalOnce evaluates each test package once and runs all of its test
	// cases in that one evaluation, instead of evaluating the package
	// again for every case. It speeds up packages whose top-level values
	// are expensive to evaluate, but the cases share those values: a case
	// that mutates one in place changes what the cases after it see. A
	// case that fails hands the next one a freshly evaluated package.
	// Case durations then exclude the evaluation of the package.
	EvalOnce bool
	// NoRun     bool
}

type TestResult struct {
	Info []TestCaseInfo
	// Coverage is the line coverage of the test run, aggregated over all
	// of its test cases. It is nil unless TestOptions.Coverage is set.
	Coverage *TestCoverageReport
}

type TestCaseInfo struct {
	Name       string
	Duration   uint64
	LogMessage string
	ErrMessage string
	// LineHits maps "filename:line" to the number of times the line was
	// entered while running the test case. It is empty unless
	// TestOptions.Coverage is set.
	LineHits map[string]uint64
}

func (t *TestCaseInfo) Pass() bool {
	return t.ErrMessage == ""
}

func (t *TestCaseInfo) Fail() bool {
	return t.ErrMessage != ""
}

// TODO
func (t *TestCaseInfo) Skip() bool {
	return false
}

func (t *TestCaseInfo) Format() string {
	status := fmt.Sprintf("%s: %s (%dms)", t.Name, t.StatusString(), t.Duration/1000)
	if t.LogMessage != "" {
		return fmt.Sprintf("%s\n%s", status, t.LogMessage)
	}
	if t.Fail() {
		return fmt.Sprintf("%s\n%s", status, t.ErrMessage)
	}
	return status
}

func (t *TestCaseInfo) StatusString() string {
	if t.Pass() {
		return "PASS"
	} else if t.Fail() {
		return "FAIL"
	} else if t.Skip() {
		return "SKIPPED"
	}
	return "ERROR"
}

func Test(testOpts *TestOptions, opts ...kcl.Option) (TestResult, error) {
	if testOpts == nil {
		testOpts = &TestOptions{}
	}
	args := kcl.NewOption().Merge(opts...)
	if err := args.Err; err != nil {
		return TestResult{}, err
	}

	svc := kcl.Service()
	resp, err := svc.Test(newTestArgs(testOpts, args.ExecProgramArgs))
	if err != nil {
		return TestResult{}, err
	}
	return newTestResult(resp, testOpts.Coverage), nil
}

// newTestArgs builds the arguments of the Test RPC from the test options
// and the arguments used to execute each test package.
func newTestArgs(testOpts *TestOptions, execArgs *gpyrpc.ExecProgramArgs) *gpyrpc.TestArgs {
	return &gpyrpc.TestArgs{
		ExecArgs:  execArgs,
		PkgList:   testOpts.PkgList,
		RunRegexp: testOpts.RunRegRxp,
		FailFast:  testOpts.FailFast,
		Coverage:  testOpts.Coverage,
		EvalOnce:  testOpts.EvalOnce,
	}
}

// newTestResult converts the response of the Test RPC. The coverage
// report is only set when it was requested, so that TestResult.Coverage
// stays nil otherwise.
func newTestResult(resp *gpyrpc.TestResult, coverage bool) TestResult {
	var result TestResult
	for _, i := range resp.GetInfo() {
		result.Info = append(result.Info, TestCaseInfo{
			Name:       i.GetName(),
			Duration:   i.GetDuration(),
			LogMessage: i.GetLogMessage(),
			ErrMessage: i.GetError(),
			LineHits:   i.GetLineHits(),
		})
	}
	if coverage {
		result.Coverage = newTestCoverageReport(resp.GetCoverage())
	}
	return result
}
