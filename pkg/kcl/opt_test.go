// Copyright The KCL Authors. All rights reserved.

package kcl

import (
	"os"
	"testing"
)

func TestWithSettings(t *testing.T) {
	opt := WithSettings("../../testdata/app0/kcl.yaml")
	tAssert(t, opt.Err == nil, opt.JSONString())
}

func TestWithKFilenames(t *testing.T) {
	WithKFilenames("hello.k")
}

func TestWithOptions(t *testing.T) {
	WithOptions("key1=value1", "key2=value2")
}

func TestWithOverrides(t *testing.T) {
	WithOverrides("__main__:name.field1=value1", "__main__:name.field2=value2")
}

func TestWithPrintOverridesAST(t *testing.T) {
	WithPrintOverridesAST(true)
}

func TestWithWorkDir(t *testing.T) {
	wd, _ := os.Getwd()
	WithWorkDir(wd)
}

func TestWithDisableNone(t *testing.T) {
	WithDisableNone(true)
}

func TestWithErrorFormat(t *testing.T) {
	opt := NewOption().Merge(WithErrorFormat("sarif"))
	tAssert(t, opt.ErrorFormat == "sarif", opt.JSONString())

	// An empty error format must not overwrite a non-empty one during merge.
	opt = NewOption().Merge(WithErrorFormat("sarif"), WithErrorFormat(""))
	tAssert(t, opt.ErrorFormat == "sarif", opt.JSONString())
}

func TestWithPluginAgent(t *testing.T) {
	opt := NewOption().Merge(WithPluginAgent(1234))
	tAssert(t, opt.pluginAgent != nil && *opt.pluginAgent == 1234, opt.JSONString())

	// An unset plugin agent must not overwrite a set one during merge.
	opt = NewOption().Merge(WithPluginAgent(1234), Option{})
	tAssert(t, opt.pluginAgent != nil && *opt.pluginAgent == 1234, opt.JSONString())
}

func TestWithEmitAttributeMetadata(t *testing.T) {
	opt := NewOption().Merge(WithEmitAttributeMetadata(true))
	tAssert(t, opt.EmitAttributeMetadata, opt.JSONString())

	// An unset flag must not overwrite a set one during merge.
	opt = NewOption().Merge(WithEmitAttributeMetadata(true), WithEmitAttributeMetadata(false))
	tAssert(t, opt.EmitAttributeMetadata, opt.JSONString())

	// The flag set directly on an option must survive ParseArgs, which
	// every run goes through.
	direct := NewOption()
	direct.EmitAttributeMetadata = true
	args, err := ParseArgs([]string{"main.k"}, *direct)
	if err != nil {
		t.Fatal(err)
	}
	tAssert(t, args.EmitAttributeMetadata, args.JSONString())
}

func TestParseArgsOutputFormatAttributeMetadata(t *testing.T) {
	for _, tc := range []struct {
		name   string
		opts   []Option
		expect bool
	}{
		{name: "default", opts: nil, expect: false},
		{name: "xaml", opts: []Option{WithOutputFormat("xaml")}, expect: true},
		{name: "xaml upper case", opts: []Option{WithOutputFormat("XAML")}, expect: true},
		{name: "yaml", opts: []Option{WithOutputFormat("yaml")}, expect: false},
		{name: "json", opts: []Option{WithOutputFormat("json")}, expect: false},
		{name: "last format wins", opts: []Option{WithOutputFormat("xaml"), WithOutputFormat("json")}, expect: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args, err := ParseArgs([]string{"main.k"}, tc.opts...)
			if err != nil {
				t.Fatal(err)
			}
			tAssert(t, args.EmitAttributeMetadata == tc.expect, args.JSONString())
		})
	}
}

func TestWithSourcemapOutput(t *testing.T) {
	opt := NewOption().Merge(WithSourcemapOutput("out.map"))
	tAssert(t, opt.GetSourcemapOutput() == "out.map", opt.JSONString())

	// The last non-nil sourcemap output wins during merge, and merging
	// must not alias the pointee of the option being merged.
	other := WithSourcemapOutput("other.map")
	opt = NewOption().Merge(WithSourcemapOutput("out.map"), other)
	tAssert(t, opt.GetSourcemapOutput() == "other.map", opt.JSONString())
	*other.SourcemapOutput = "mutated"
	tAssert(t, opt.GetSourcemapOutput() == "other.map", opt.JSONString())
}

func TestMergeWithError(t *testing.T) {
	// Test that errors from options are correctly propagated during merge
	// This is a regression test for issue #515 where path_selector parsing errors
	// were being ignored when merging options
	tmpFile, err := os.CreateTemp("", "kcl-test-*.yaml")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpFile.Name())

	// Write an invalid kcl.yaml with path_selector as a scalar instead of array
	_, err = tmpFile.WriteString(`kcl_cli_configs:
  path_selector: data
kcl_options:
  - key: test_option
    value: test_value
`)
	if err != nil {
		t.Fatal(err)
	}
	tmpFile.Close()

	// Load the invalid settings
	errOpt := WithSettings(tmpFile.Name())
	if errOpt.Err == nil {
		t.Fatal("Expected error when loading invalid settings file, got nil")
	}

	// Merge with another option
	baseOpt := NewOption()
	merged := baseOpt.Merge(errOpt)

	// The error should be propagated
	if merged.Err == nil {
		t.Fatal("Expected error to be propagated after merge, got nil")
	}

	// The error should mention the YAML unmarshaling issue
	if errStr := merged.Err.Error(); !contains(errStr, "cannot unmarshal") {
		t.Fatalf("Expected error about unmarshaling, got: %v", errStr)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && len(substr) > 0 && containsHelper(s, substr)))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
