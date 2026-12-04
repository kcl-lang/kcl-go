// Copyright The KCL Authors. All rights reserved.

package kcl

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"kcl-lang.io/kcl-go/pkg/settings"
	"kcl-lang.io/kcl-go/pkg/spec/gpyrpc"
)

type Option struct {
	*gpyrpc.ExecProgramArgs
	logger       io.Writer
	fullTypePath bool
	// outputFormat is the local override for the requested output format.
	// It is held locally rather than forwarded to the proto's Format
	// field, which only selects between yaml and json and leaves the
	// other result empty. When it is "xaml", ParseArgs asks the runtime
	// for the attribute metadata and ExecResultToKCLResult populates
	// raw_xaml_result.
	outputFormat string
	// pluginAgent is the user-provided plugin agent pointer passed to the
	// native client constructor, nil when the option is not set.
	pluginAgent *uint64
	Err         error
}

// NewOption returns a new Option.
func NewOption() *Option {
	return &Option{
		ExecProgramArgs: new(gpyrpc.ExecProgramArgs),
	}
}

func (p *Option) JSONString() string {
	x, err := json.MarshalIndent(p, "", "    ")
	if err != nil {
		return ""
	}
	return string(x)
}

func (p *Option) GetLogger() io.Writer {
	return p.logger
}

func ParseArgs(pathList []string, opts ...Option) (Option, error) {
	var tmpOptList []Option
	for _, s := range pathList {
		tmpOptList = append(tmpOptList, WithKFilenames(s))
	}

	args := NewOption().Merge(opts...).Merge(tmpOptList...)
	if err := args.Err; err != nil {
		return Option{}, err
	}

	if len(args.KFilenameList) == 0 {
		return Option{}, fmt.Errorf("kcl.Run: no kcl file")
	}

	// The XAML renderer can only tell attributes from child elements
	// when the runtime marks them, so request the marker here, once the
	// final output format is known.
	if args.isXAMLOutput() {
		args.EmitAttributeMetadata = true
	}

	return *args, nil
}

// isXAMLOutput reports whether the XAML output format was requested via
// WithOutputFormat("xaml").
func (p *Option) isXAMLOutput() bool {
	return strings.EqualFold(p.outputFormat, "xaml")
}

func WithLogger(l io.Writer) Option {
	var opt = NewOption()
	opt.logger = l
	return *opt
}

func WithWorkDir(s string) Option {
	var opt = NewOption()
	opt.WorkDir = s
	return *opt
}

func WithKFilenames(filenames ...string) Option {
	var opt = NewOption()
	opt.KFilenameList = filenames
	return *opt
}

func WithCode(codes ...string) Option {
	var opt = NewOption()
	opt.KCodeList = codes
	return *opt
}

// kcl -E aaa=/xx/xxx/aaa main.k
func WithExternalPkgs(key_value_list ...string) Option {
	var args []*gpyrpc.ExternalPkg
	for _, kv := range key_value_list {
		if idx := strings.Index(kv, "="); idx > 0 {
			name, value := kv[:idx], kv[idx+1:]
			args = append(args, &gpyrpc.ExternalPkg{
				PkgName: name,
				PkgPath: value,
			})
		}
	}
	var opt = NewOption()
	opt.ExternalPkgs = args
	return *opt
}

// kcl -E aaa=/xx/xxx/aaa main.k
func WithExternalPkgNameAndPath(name, path string) Option {
	var args []*gpyrpc.ExternalPkg
	args = append(args, &gpyrpc.ExternalPkg{
		PkgName: name,
		PkgPath: path,
	})
	var opt = NewOption()
	opt.ExternalPkgs = args
	return *opt
}

// kcl -D aa=11 -D bb=22 main.k
func WithOptions(key_value_list ...string) Option {
	var args []*gpyrpc.Argument
	for _, kv := range key_value_list {
		if idx := strings.Index(kv, "="); idx > 0 {
			name, value := kv[:idx], kv[idx+1:]
			args = append(args, &gpyrpc.Argument{
				Name:  name,
				Value: value,
			})
		}
	}
	var opt = NewOption()
	opt.Args = args
	return *opt
}

// kcl -O pkgpath:path.to.field=field_value
// kcl -O pkgpath.path.to.field-
func WithOverrides(overrides ...string) Option {
	var opt = NewOption()
	opt.Overrides = overrides
	return *opt
}

// kcl -S path.to.field
func WithSelectors(selectors ...string) Option {
	var opt = NewOption()
	opt.PathSelector = selectors
	return *opt
}

func WithPrintOverridesAST(printOverrideAst bool) Option {
	var opt = NewOption()
	opt.PrintOverrideAst = printOverrideAst
	return *opt
}

// kcl -Y settings.yaml
func WithSettings(filename string) Option {
	if filename == "" {
		return Option{}
	}
	f, err := settings.LoadFile(filename, nil)
	if err != nil {
		return Option{Err: fmt.Errorf("kcl.WithSettings(%q): %v", filename, err)}
	}
	var opt = NewOption()
	opt.ExecProgramArgs = f.To_ExecProgramArgs()
	return *opt
}

// kcl -n --disable_none
func WithDisableNone(disableNone bool) Option {
	var opt = NewOption()
	opt.DisableNone = disableNone
	return *opt
}

// WithIncludeSchemaTypePath returns a Option which hold a include schema type path switch.
func WithIncludeSchemaTypePath(includeSchemaTypePath bool) Option {
	var opt = NewOption()
	opt.IncludeSchemaTypePath = includeSchemaTypePath
	return *opt
}

// WithIncludeSchemaTypePath returns a Option which hold a include schema type path switch.
func WithFullTypePath(fullTypePath bool) Option {
	var opt = NewOption()
	opt.fullTypePath = fullTypePath
	if fullTypePath {
		opt.IncludeSchemaTypePath = fullTypePath
	}
	return *opt
}

// kcl -k --sort_keys
func WithSortKeys(sortKeys bool) Option {
	var opt = NewOption()
	opt.SortKeys = sortKeys
	return *opt
}

// kcl -H --show_hidden
func WithShowHidden(showHidden bool) Option {
	var opt = NewOption()
	opt.ShowHidden = showHidden
	return *opt
}

// kcl --error_format
// WithErrorFormat sets the diagnostic output format for compile/eval errors.
// One of "pretty" (default), "short", "arcanist" or "sarif". When set to
// anything other than "pretty", the runtime mirrors the error message to
// stderr in the chosen machine-readable format.
func WithErrorFormat(format string) Option {
	var opt = NewOption()
	opt.ErrorFormat = format
	return *opt
}

// kcl --sourcemap
// WithSourcemapOutput requests a Source Map v3 document mapping the
// generated YAML back to the originating KCL source locations. The
// document is returned via KCLResultList.GetSourcemap and the runtime
// additionally writes it to the given path.
func WithSourcemapOutput(path string) Option {
	var opt = NewOption()
	opt.SourcemapOutput = &path
	return *opt
}

// WithOutputFormat sets the requested output format. Pass one of "json",
// "yaml", or "xaml". "xaml" is the attribute-aware XML variant requested
// by issue #2047: it renders the result through
// KCLResultList.GetRawXamlResult, where schema attributes decorated with
// `@info(type="attr")` become XML attributes of their schema instance's
// element. It turns on WithEmitAttributeMetadata to do so, which means
// the JSON/YAML results carry the `__kcl_info_meta__` marker as well.
func WithOutputFormat(format string) Option {
	var opt = NewOption()
	opt.outputFormat = format
	return *opt
}

// WithEmitAttributeMetadata asks the runtime to add the
// `__kcl_info_meta__` marker to the schema instances in the JSON/YAML
// results that have attributes decorated with `@info(type="attr")`. The
// marker lists those attributes so XML emitters can render them as XML
// attributes instead of child elements. WithOutputFormat("xaml") turns it
// on implicitly; set it directly to render the raw results with another
// emitter.
func WithEmitAttributeMetadata(emitAttributeMetadata bool) Option {
	var opt = NewOption()
	opt.EmitAttributeMetadata = emitAttributeMetadata
	return *opt
}

// WithPluginAgent sets the plugin agent pointer used by the native runtime
// to invoke host functions from KCL code (e.g. kcl_plugin.<name>.<method>).
// The pointer must reference a function with the C ABI
// `const char* agent(const char* method, const char* args_json, const char* kwargs_json)`,
// typically obtained from a cgo-exported function or an FFI callback.
// The native runtime is a process-wide singleton, so the agent only takes
// effect on the first service client initialized in the process.
func WithPluginAgent(pluginAgent uint64) Option {
	var opt = NewOption()
	opt.pluginAgent = &pluginAgent
	return *opt
}

// Merge will merge all options into one.
func (p *Option) Merge(opts ...Option) *Option {
	for _, opt := range opts {
		// Check for errors first, before checking if ExecProgramArgs is nil
		// This ensures that errors from options like WithSettings are not ignored
		if opt.Err != nil {
			p.Err = opt.Err
			// If there's an error, we should not merge this option
			// Continue to check other options for additional errors
			continue
		}

		if opt.ExecProgramArgs == nil {
			continue
		}

		if opt.WorkDir != "" {
			p.WorkDir = opt.WorkDir
		}

		if len(opt.KFilenameList) > 0 {
			p.KFilenameList = append(p.KFilenameList, opt.KFilenameList...)
		}
		if len(opt.KCodeList) > 0 {
			p.KCodeList = append(p.KCodeList, opt.KCodeList...)
		}

		if len(opt.Args) > 0 {
			p.Args = append(p.Args, opt.Args...)
		}
		if len(opt.Overrides) > 0 {
			p.Overrides = append(p.Overrides, opt.Overrides...)
		}

		if len(opt.PathSelector) > 0 {
			p.PathSelector = append(p.PathSelector, opt.PathSelector...)
		}

		if opt.DisableYamlResult {
			p.DisableYamlResult = opt.DisableYamlResult
		}

		if opt.PrintOverrideAst {
			p.PrintOverrideAst = opt.PrintOverrideAst
		}

		if opt.StrictRangeCheck {
			p.StrictRangeCheck = opt.StrictRangeCheck
		}
		if opt.DisableNone {
			p.DisableNone = opt.DisableNone
		}
		if opt.Verbose > 0 {
			p.Verbose = opt.Verbose
		}
		if opt.CompileOnly {
			p.CompileOnly = opt.CompileOnly
		}
		if opt.Debug != 0 {
			p.Debug = opt.Debug
		}
		if opt.SortKeys {
			p.SortKeys = opt.SortKeys
		}
		if opt.ShowHidden {
			p.ShowHidden = opt.ShowHidden
		}
		if opt.IncludeSchemaTypePath {
			p.IncludeSchemaTypePath = opt.IncludeSchemaTypePath
		}
		if opt.outputFormat != "" {
			p.outputFormat = opt.outputFormat
		}
		if opt.EmitAttributeMetadata {
			p.EmitAttributeMetadata = opt.EmitAttributeMetadata
		}
		if opt.ErrorFormat != "" {
			p.ErrorFormat = opt.ErrorFormat
		}
		if opt.SourcemapOutput != nil {
			v := *opt.SourcemapOutput
			p.SourcemapOutput = &v
		}
		if opt.fullTypePath {
			p.fullTypePath = opt.fullTypePath
		}
		if opt.pluginAgent != nil {
			p.pluginAgent = opt.pluginAgent
		}
		if opt.ExternalPkgs != nil {
			p.ExternalPkgs = append(p.ExternalPkgs, opt.ExternalPkgs...)
		}
		if opt.logger != nil {
			p.logger = opt.logger
		}
	}
	return p
}
