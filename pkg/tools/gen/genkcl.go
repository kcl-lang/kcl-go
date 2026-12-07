package gen

import (
	"errors"
	"io"
	"path/filepath"
	"strings"

	"kcl-lang.io/kcl-go/pkg/source"
)

type GenKclOptions struct {
	Mode                  Mode
	CastingOption         CastingOption
	UseIntegersForNumbers bool
	// OneFile controls how cross-package Go types are handled when Mode is
	// ModeGoStruct. A nil pointer means "use the default behaviour", which
	// is to inline every cross-package Go struct into a single
	// self-contained KCL file (no `import` statements are emitted).
	//
	//   - OneFile == nil (default): every cross-package Go struct is
	//     inlined into the generated KCL file. This matches the historical
	//     behaviour and is the safest default for callers that only need
	//     a single self-contained .k file.
	//   - OneFile != nil && *OneFile == true: same as the default; an
	//     explicit "everything in one file" mode.
	//   - OneFile != nil && *OneFile == false: each cross-package Go
	//     struct is referenced by its alias-qualified KCL type name
	//     (e.g. `Bar.Outer`), and a matching `import` statement is
	//     emitted at the top of the file for every external Go package
	//     that was referenced.
	OneFile *bool
}

// Mode is the mode of kcl schema code generation.
type Mode int

const (
	ModeAuto Mode = iota
	ModeGoStruct
	ModeJsonSchema
	ModeTerraformSchema
	ModeJson
	ModeYaml
	ModeToml
	ModeProto
	ModeTextProto
)

type kclGenerator struct {
	opts *GenKclOptions
}

// GenKcl translate other formats to kcl schema code. Now support go struct and json schema.
func GenKcl(w io.Writer, filename string, src any, opts *GenKclOptions) error {
	return newKclGenerator(opts).GenSchema(w, filename, src)
}

func newKclGenerator(opts *GenKclOptions) *kclGenerator {
	if opts == nil {
		opts = new(GenKclOptions)
	}
	return &kclGenerator{
		opts: opts,
	}
}

// GenSchema translates the file to KCL code. With ModeAuto, the mode is
// detected for this file only and k.opts is left unchanged, so the same
// options can be used for files of different formats.
func (k *kclGenerator) GenSchema(w io.Writer, filename string, src any) error {
	mode := k.opts.Mode
	if mode == ModeAuto {
		var err error
		if mode, err = detectMode(filename, src); err != nil {
			return err
		}
	}

	switch mode {
	case ModeGoStruct:
		return k.genSchemaFromGoStruct(w, filename, src)
	case ModeJsonSchema:
		return k.genSchemaFromJsonSchema(w, filename, src)
	case ModeTerraformSchema:
		return k.genSchemaFromTerraformSchema(w, filename, src)
	case ModeJson:
		return k.genKclFromJsonData(w, filename, src)
	case ModeYaml:
		return k.genKclFromYaml(w, filename, src)
	case ModeToml:
		return k.genKclFromToml(w, filename, src)
	case ModeProto:
		return k.genKclFromProto(w, filename, src)
	default:
		return errors.New("unknown mode")
	}
}

// detectMode detects the mode of the file from its extension, ignoring case,
// and for a JSON file also from its content.
func detectMode(filename string, src any) (Mode, error) {
	code, err := source.ReadSource(filename, src)
	if err != nil {
		return ModeAuto, err
	}
	codeStr := string(code)
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".json":
		switch {
		case strings.Contains(codeStr, "$schema"):
			return ModeJsonSchema, nil
		case strings.Contains(codeStr, "\"provider_schemas\""):
			return ModeTerraformSchema, nil
		default:
			return ModeJson, nil
		}
	case ".yaml", ".yml":
		return ModeYaml, nil
	case ".toml":
		return ModeToml, nil
	case ".go":
		return ModeGoStruct, nil
	case ".proto":
		return ModeProto, nil
	case ".textproto":
		return ModeTextProto, nil
	default:
		return ModeAuto, errors.New("failed to detect mode")
	}
}
