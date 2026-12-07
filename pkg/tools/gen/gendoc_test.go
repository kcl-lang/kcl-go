package gen

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	assert2 "github.com/stretchr/testify/assert"
)

func TestIndexContent(t *testing.T) {
	rootPkg := KclPackage{
		Name: "test",
		SubPackageList: []*KclPackage{
			{
				Name: "sub1",
				SubPackageList: []*KclPackage{
					{
						Name: "sub2",
						SchemaList: []*KclOpenAPIType{
							{
								KclExtensions: &KclExtensions{
									XKclModelType: &XKclModelType{
										Type: "C",
									},
								},
							},
						},
					},
				},
				SchemaList: []*KclOpenAPIType{
					{
						KclExtensions: &KclExtensions{
							XKclModelType: &XKclModelType{
								Type: "B",
							},
						},
					},
				},
			},
		},
		SchemaList: []*KclOpenAPIType{
			{
				KclExtensions: &KclExtensions{
					XKclModelType: &XKclModelType{
						Type: "A",
					},
				},
			},
		},
	}
	tCases := []struct {
		root   KclPackage
		expect string
	}{
		{
			root: rootPkg,
			expect: `- [A](#a)
- sub1
  - [B](#b)
  - sub2
    - [C](#c)
`,
		},
	}
	for _, tCase := range tCases {
		got := tCase.root.getIndexContent(0, "  ")
		assert2.Equal(t, tCase.expect, got)
	}
}

func TestDocGenerate(t *testing.T) {
	tCases := initTestCases(t)
	for _, tCase := range tCases {
		// create target directory
		err := os.MkdirAll(tCase.GotMd, 0755)
		if err != nil {
			t.Fatal(err)
		}
		genOpts := GenOpts{
			Path:             tCase.PackagePath,
			Format:           string(Markdown),
			Target:           tCase.GotMd,
			IgnoreDeprecated: false,
			EscapeHtml:       true,
			TemplateDir:      tCase.TmplPath,
		}
		genContext, err := genOpts.ValidateComplete()
		if err != nil {
			t.Fatal(err)
		}
		err = genContext.GenDoc()
		if err != nil {
			t.Fatalf("generate failed: %s", err)
		}
		// check the content of expected and actual
		err = CompareDir(tCase.ExpectMd, filepath.Join(tCase.GotMd, "docs"))
		if err != nil {
			t.Fatal(err)
		}
		// if test failed, keep generate files for checking
		os.RemoveAll(tCase.GotMd)
	}
}

// TestDocGenerateAttributeDescription is a regression test for
// kcl-lang/kcl-go#518: schema-typed attributes must keep the description
// authored in the `Attributes` section of their owning schema rather than
// being overwritten with the nested schema's own docstring.
//
// The fixture has a Server schema whose `containers: [Container]` field
// carries an explicit per-attribute description. The expected main.md asserts
// that description appears in the table's description column. Without the
// fix in GetKclOpenAPIType's typSchema branch, the cell would be empty.
func TestDocGenerateAttributeDescription(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal("get work directory failed")
	}
	packageDir := filepath.Join(cwd, "testdata", "doc", "desc_attr")
	tcase := &TestCase{
		PackagePath: packageDir,
		ExpectMd:    filepath.Join(packageDir, "md"),
		ExpectHtml:  filepath.Join(packageDir, "html"),
		GotMd:       filepath.Join(packageDir, "md_got"),
		GotHtml:     filepath.Join(packageDir, "html_got"),
	}
	if err := os.MkdirAll(tcase.GotMd, 0755); err != nil {
		t.Fatal(err)
	}
	genOpts := GenOpts{
		Path:             tcase.PackagePath,
		Format:           string(Markdown),
		Target:           tcase.GotMd,
		IgnoreDeprecated: false,
		EscapeHtml:       true,
		TemplateDir:      tcase.TmplPath,
	}
	genContext, err := genOpts.ValidateComplete()
	if err != nil {
		t.Fatal(err)
	}
	if err := genContext.GenDoc(); err != nil {
		t.Fatalf("generate failed: %s", err)
	}
	if err := CompareDir(tcase.ExpectMd, filepath.Join(tcase.GotMd, "docs")); err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(tcase.GotMd)
}

// TestDocGenerateDeprecated checks that the schemas and the schema attributes
// decorated with @deprecated are marked in the generated document, and that
// IgnoreDeprecated leaves them out. The deprecated OldServer schema is still
// documented then, because the Server.previous attribute, which isn't
// deprecated, uses it.
func TestDocGenerateDeprecated(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal("get work directory failed")
	}
	packageDir := filepath.Join(cwd, "testdata", "doc", "deprecated")
	for _, tc := range []struct {
		name             string
		ignoreDeprecated bool
		expectMd         string
	}{
		{name: "mark", ignoreDeprecated: false, expectMd: "md"},
		{name: "ignore", ignoreDeprecated: true, expectMd: "md_ignore_deprecated"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gotDir := t.TempDir()
			genOpts := GenOpts{
				Path:             packageDir,
				Format:           string(Markdown),
				Target:           gotDir,
				IgnoreDeprecated: tc.ignoreDeprecated,
				EscapeHtml:       true,
			}
			genContext, err := genOpts.ValidateComplete()
			if err != nil {
				t.Fatal(err)
			}
			if err := genContext.GenDoc(); err != nil {
				t.Fatalf("generate failed: %s", err)
			}
			if err := CompareDir(filepath.Join(packageDir, tc.expectMd), filepath.Join(gotDir, "docs")); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// TestDocGenerateDeprecatedOpenAPI checks that the OpenAPI document sets
// deprecated on the deprecated schemas and schema attributes, and that
// IgnoreDeprecated leaves them out.
func TestDocGenerateDeprecatedOpenAPI(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal("get work directory failed")
	}
	packageDir := filepath.Join(cwd, "testdata", "doc", "deprecated")
	genSchemas := func(t *testing.T, ignoreDeprecated bool) openapi3.Schemas {
		gotDir := t.TempDir()
		genOpts := GenOpts{
			Path:             packageDir,
			Format:           string(OpenAPI),
			Target:           gotDir,
			IgnoreDeprecated: ignoreDeprecated,
		}
		genContext, err := genOpts.ValidateComplete()
		if err != nil {
			t.Fatal(err)
		}
		if err := genContext.GenDoc(); err != nil {
			t.Fatalf("generate failed: %s", err)
		}
		data, err := os.ReadFile(filepath.Join(gotDir, "docs", "main.json"))
		if err != nil {
			t.Fatal(err)
		}
		var doc openapi3.T
		if err := json.Unmarshal(data, &doc); err != nil {
			t.Fatal(err)
		}
		return doc.Components.Schemas
	}

	t.Run("mark", func(t *testing.T) {
		schemas := genSchemas(t, false)
		assert2.True(t, schemas["OldServer"].Value.Deprecated)
		assert2.True(t, schemas["LegacyBackup"].Value.Deprecated)
		server := schemas["Server"].Value
		assert2.False(t, server.Deprecated)
		for _, name := range []string{"hostname", "port", "debug"} {
			assert2.True(t, server.Properties[name].Value.Deprecated, name)
		}
		for _, name := range []string{"name", "ports"} {
			assert2.False(t, server.Properties[name].Value.Deprecated, name)
		}
	})

	t.Run("ignore", func(t *testing.T) {
		schemas := genSchemas(t, true)
		assert2.Equal(t, []string{"OldServer", "Server"}, getSortedKeys(schemas))
		server := schemas["Server"].Value
		assert2.Equal(t, []string{"name", "ports", "previous"}, getSortedKeys(server.Properties))
		assert2.Equal(t, []string{"name"}, server.Required)
	})
}

func TestPopulateReferencedBy(t *testing.T) {
	schemaA := &KclOpenAPIType{
		Type:        "object",
		Description: "Schema A",
		Properties: map[string]*KclOpenAPIType{
			"propA": {Type: "string"},
		},
	}
	schemaB := &KclOpenAPIType{
		Type:        "object",
		Description: "Schema B",
		Properties: map[string]*KclOpenAPIType{
			"propB": {Type: "object"},
		},
	}
	schemaC := &KclOpenAPIType{
		Type:        "object",
		Description: "Schema C",
		Properties: map[string]*KclOpenAPIType{
			"propC": {Type: "object"},
		},
	}

	schemaB.Properties["refA"] = schemaA
	schemaC.Properties["refB"] = schemaB

	pkg := KclPackage{
		SchemaList: []*KclOpenAPIType{schemaA, schemaB, schemaC},
	}

	pkg.populateReferencedBy()

	assert2.ElementsMatch(t, schemaA.ReferencedBy, []string{"Schema B"})
	assert2.ElementsMatch(t, schemaB.ReferencedBy, []string{"Schema C"})
	assert2.Empty(t, schemaC.ReferencedBy)
}

// TestDocGenerateWithIncludePaths is a regression test for the path-filtering
// half of kcl-lang/kcl-go#514. The fixture under testdata/doc/path_filter/
// defines two independent KCL packages (api/ and internal/) so we can verify
// that passing IncludePaths limits the generated spec to the requested
// subtree while still pulling in transitively-referenced schemas.
func TestDocGenerateWithIncludePaths(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal("get work directory failed")
	}
	packageDir := filepath.Join(cwd, "testdata", "doc", "path_filter")
	gotDir := filepath.Join(packageDir, "got")
	if err := os.MkdirAll(gotDir, 0755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(gotDir)

	genOpts := GenOpts{
		Path:         packageDir,
		Format:       string(Markdown),
		Target:       gotDir,
		EscapeHtml:   true,
		IncludePaths: []string{"./api"},
	}
	genContext, err := genOpts.ValidateComplete()
	if err != nil {
		t.Fatal(err)
	}
	if err := genContext.GenDoc(); err != nil {
		t.Fatalf("generate failed: %s", err)
	}
	outDir := filepath.Join(gotDir, "docs")
	entries, err := os.ReadDir(outDir)
	if err != nil {
		t.Fatalf("read generated docs: %s", err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		b, err := os.ReadFile(filepath.Join(outDir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		body := string(b)
		assert2.Contains(t, body, "ApiServer", "expected ApiServer in %s, got:\n%s", e.Name(), body)
		assert2.NotContains(t, body, "InternalSecret", "expected InternalSecret to be filtered out of %s, got:\n%s", e.Name(), body)
	}
}

// TestDocGenerateJsonSchema is a regression test for the JSON Schema output
// half of kcl-lang/kcl-go#514. The same fixture is used to verify that the
// Format="json-schema" mode writes one .schema.json file per top-level
// schema, in the filtered scope when IncludePaths is set.
func TestDocGenerateJsonSchema(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal("get work directory failed")
	}
	packageDir := filepath.Join(cwd, "testdata", "doc", "path_filter")
	gotDir := filepath.Join(packageDir, "jsonschema_got")
	if err := os.MkdirAll(gotDir, 0755); err != nil {
		t.Fatal(err)
	}
	defer os.RemoveAll(gotDir)

	genOpts := GenOpts{
		Path:         packageDir,
		Format:       string(JsonSchema),
		Target:       gotDir,
		IncludePaths: []string{"./api"},
	}
	genContext, err := genOpts.ValidateComplete()
	if err != nil {
		t.Fatal(err)
	}
	if err := genContext.GenDoc(); err != nil {
		t.Fatalf("generate failed: %s", err)
	}
	apiFile := filepath.Join(gotDir, "docs", "api.ApiServer.schema.json")
	b, err := os.ReadFile(apiFile)
	if err != nil {
		t.Fatalf("expected %s to exist: %s", apiFile, err)
	}
	body := string(b)
	assert2.Contains(t, body, `"ApiServer"`, "expected schema to be present, got:\n%s", body)
	assert2.NotContains(t, body, "InternalSecret", "expected InternalSecret to be filtered out, got:\n%s", body)

	secretFile := filepath.Join(gotDir, "docs", "internal.InternalSecret.schema.json")
	if _, err := os.Stat(secretFile); err == nil {
		t.Fatalf("expected %s to be filtered out, but it exists", secretFile)
	}
}

// TestFilterSpecByIncludePaths covers the unit-level behaviour of
// filterSpecByIncludePaths: package-only matching, transitive $ref
// closure, and dotted-path equivalence.
func TestFilterSpecByIncludePaths(t *testing.T) {
	spec := &SwaggerV2Spec{
		Definitions: map[string]*KclOpenAPIType{
			"api.ApiServer": {
				KclExtensions: &KclExtensions{
					XKclModelType: &XKclModelType{
						Import: &KclModelImportInfo{Package: "api"},
						Type:   "ApiServer",
					},
				},
				Properties: map[string]*KclOpenAPIType{
					"backend": {
						Ref: SchemaId2Ref("api.Backend"),
					},
				},
			},
			"api.Backend": {
				KclExtensions: &KclExtensions{
					XKclModelType: &XKclModelType{
						Import: &KclModelImportInfo{Package: "api"},
						Type:   "Backend",
					},
				},
			},
			"internal.InternalSecret": {
				KclExtensions: &KclExtensions{
					XKclModelType: &XKclModelType{
						Import: &KclModelImportInfo{Package: "internal"},
						Type:   "InternalSecret",
					},
				},
			},
		},
	}

	filtered, err := filterSpecByIncludePaths(spec, "/abs/root", []string{"./api"})
	if err != nil {
		t.Fatal(err)
	}
	assert2.Contains(t, filtered.Definitions, "api.ApiServer")
	assert2.Contains(t, filtered.Definitions, "api.Backend", "transitive ref should be kept")
	assert2.NotContains(t, filtered.Definitions, "internal.InternalSecret")

	// Empty includePaths returns the input unchanged.
	unchanged, err := filterSpecByIncludePaths(spec, "/abs/root", nil)
	if err != nil {
		t.Fatal(err)
	}
	assert2.Same(t, spec, unchanged, "empty includePaths should return the input pointer")
}

func initTestCases(t *testing.T) []*TestCase {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal("get work directory failed")
	}

	testdataDir := filepath.Join("testdata", "doc")
	sourcePkgs := []string{
		"k8s",
		"pkg",
		"reimport",
		"index_func",
	}
	tcases := make([]*TestCase, len(sourcePkgs))

	for i, p := range sourcePkgs {
		packageDir := filepath.Join(cwd, testdataDir, p)
		tcases[i] = &TestCase{
			PackagePath: packageDir,
			ExpectMd:    filepath.Join(packageDir, "md"),
			ExpectHtml:  filepath.Join(packageDir, "html"),
			GotMd:       filepath.Join(packageDir, "md_got"),
			GotHtml:     filepath.Join(packageDir, "html_got"),
		}
	}
	return tcases
}

type TestCase struct {
	PackagePath string
	ExpectMd    string
	ExpectHtml  string
	GotMd       string
	GotHtml     string
	TmplPath    string
}

func CompareDir(a string, b string) error {
	dirA, err := os.ReadDir(a)
	if err != nil {
		return fmt.Errorf("read dir %s failed when comparing with %s", a, b)
	}
	dirB, err := os.ReadDir(b)
	if err != nil {
		return fmt.Errorf("read dir %s failed when comparing with %s", b, a)
	}
	if len(dirA) != len(dirB) {
		return fmt.Errorf("dirs contains different number of files:\n%s: %v\n%s: %v", a, len(dirA), b, len(dirB))
	}
	for _, fA := range dirA {
		// check if the same file exist in dirB
		aPath := filepath.Join(a, fA.Name())
		bPath := filepath.Join(b, fA.Name())
		// Stat instead of Open: a file left open can't be removed on
		// Windows, e.g. by the cleanup of t.TempDir.
		_, err := os.Stat(bPath)
		if errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("file %s exist in %s, but missing in %s", fA.Name(), a, b)
		}
		if err != nil {
			return fmt.Errorf("stat file failed when compare, file path: %s", bPath)
		}
		if fA.IsDir() {
			err := CompareDir(aPath, bPath)
			if err != nil {
				return err
			}
			continue
		}
		linesA, err := readLines(aPath)
		if err != nil {
			return fmt.Errorf("failed to readlines from %s when compare files", aPath)
		}
		linesB, err := readLines(bPath)
		if err != nil {
			return fmt.Errorf("failed to readlines from %s when compare files", bPath)
		}
		for i, line := range linesA {
			if line != linesB[i] {
				lineNo := i + 1
				return fmt.Errorf(
					"file content different: \n%s:%v:%s\n%s:%v:%s",
					aPath, lineNo, line, bPath, lineNo, linesB[i],
				)
			}
		}
		if len(linesA) < len(linesB) {
			return fmt.Errorf("file content different, contains more lines in file %s:%v - %v:\n%s", aPath, len(linesA), len(linesB), strings.Join(linesB[len(linesA):], "\n"))
		}
	}
	return nil
}

// readLines reads a whole file into memory
// and returns a slice of its lines.
func readLines(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func TestDeepEscapePipesInSchema_EnumPipeEscaping(t *testing.T) {
	schema := &KclOpenAPIType{
		Enum: []string{"A|B", "C", "D|E|F"},
	}

	escaped := deepEscapePipesInSchema(schema)

	assert2.Equal(t, []string{"A\\|B", "C", "D\\|E\\|F"}, escaped.Enum)
	assert2.Equal(t, schema.Default, escaped.Default)
	assert2.Equal(t, schema.Description, escaped.Description)
	assert2.Equal(t, schema.ExternalDocs, escaped.ExternalDocs)
	assert2.Equal(t, schema.Ref, escaped.Ref)
}
