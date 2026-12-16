// Copyright The KCL Authors. All rights reserved.

//go:build cgo

package gen

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	kcl "kcl-lang.io/kcl-go"
)

// TestGenKclFromJsonSchemaNullableIfThen goes beyond the golden-file
// comparison in genkcl_test.go: it executes the schema generated for a
// nullable, conditionally constrained property (the shape reported in
// https://github.com/kcl-lang/kcl/issues/1876) and asserts the validation
// semantics of the emitted `check` guard.
func TestGenKclFromJsonSchemaNullableIfThen(t *testing.T) {
	input := filepath.Join("testdata", "jsonschema", "nullable-types", "input.json")
	var buf bytes.Buffer
	if err := GenKcl(&buf, input, nil, &GenKclOptions{Mode: ModeJsonSchema}); err != nil {
		t.Fatal(err)
	}
	schema := buf.String()
	run := func(instance string) error {
		_, err := kcl.Run("test.k", kcl.WithCode(schema+"\n"+instance))
		return err
	}

	// The `if: {type: "string"}` / `then: {maxLength: 255}` triple only
	// constrains string values: the `["string", "null"]` property still
	// accepts None, while an over-long string must be rejected.
	cases := []struct {
		instance string
		wantErr  bool
	}{
		{"x = Input{pullSecret = None}", false},
		{`x = Input{pullSecret = ""}`, false},
		{`x = Input{pullSecret = "ok"}`, false},
		{`x = Input{pullSecret = "` + strings.Repeat("a", 256) + `"`, true},
		// The `$ref`'d `empty.string` default applies on its own.
		{"x = Input{podPriority = {}}", false},
	}
	for _, c := range cases {
		err := run(c.instance)
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err=%v, wantErr=%v", c.instance, err, c.wantErr)
		}
	}
}

// TestGenKclFromJsonSchemaRecursive executes the schemas generated for
// recursive JSON Schemas, a `"$ref": "#"` to the document root and `$ref`s
// back to a `$defs` entry, and asserts that the recursive attributes accept
// nested values and type-check them at every depth.
func TestGenKclFromJsonSchemaRecursive(t *testing.T) {
	cases := []struct {
		input    string
		instance string
		wantErr  bool
	}{
		{"recursive-root", `x = Category{name = "a", parent = {name = "root"}, subcategories = [{name = "b", subcategories = [{name = "c"}]}]}`, false},
		{"recursive-root", `x = Category{name = "a", subcategories = [{name = "b", subcategories = [{name = 1}]}]}`, true},
		{"recursive-root", `x = Category{name = "a", parent = {}}`, true},
		{"recursive-defs", `x = Filesystem{root = {
    name = "/"
    directories = [{name = "home", parent = {name = "/"}, directories = [{name = "user"}]}]
    mounts = {data = {name = "data", mounts = {backup = {name = "backup"}}}}
    files = [{name = "README", directory = {name = "/"}}]
    next = {name = "other", next = None}
    tags = ["a", ["b", ["c"]]]
}}`, false},
		{"recursive-defs", `x = Filesystem{root = {name = "/", mounts = {data = {name = "data", mounts = {backup = {name = 1}}}}}}`, true},
		{"recursive-defs", `x = Filesystem{root = {name = "/", files = [{name = "README", directory = {}}]}}`, true},
		{"recursive-defs", `x = Filesystem{root = {name = "/", next = {name = "other", next = {name = 1}}}}`, true},
	}
	for _, c := range cases {
		input := filepath.Join("testdata", "jsonschema", c.input, "input.json")
		var buf bytes.Buffer
		if err := GenKcl(&buf, input, nil, &GenKclOptions{Mode: ModeJsonSchema}); err != nil {
			t.Fatal(err)
		}
		_, err := kcl.Run("test.k", kcl.WithCode(buf.String()+"\n"+c.instance))
		if (err != nil) != c.wantErr {
			t.Errorf("%s: %s: err=%v, wantErr=%v", c.input, c.instance, err, c.wantErr)
		}
	}
}

// TestGenKclFromJsonSchemaBooleanSubschemas executes the schemas generated
// for boolean subschemas: a property, an item, a union member or a `$ref`
// target that is true accepts any value, and a property that is false
// can't be set.
func TestGenKclFromJsonSchemaBooleanSubschemas(t *testing.T) {
	cases := []struct {
		input    string
		instance string
		wantErr  bool
	}{
		{"boolean-subschemas", `x = Pipeline{
    name = "build"
    metadata = {owner = "infra"}
    args = ["-v", 1, None]
    outputs = []
    timeout = "5m"
    retries = 3
    extra = {a = 1}
    config = [1, {a = None}]
}`, false},
		{"boolean-subschemas", `x = Pipeline{name = "build", metadata = "text", timeout = 30, extra = "a"}`, false},
		{"boolean-subschemas", `x = Pipeline{name = "build", metadata = {}, legacy = True}`, true},
		{"boolean-subschemas", `x = Pipeline{name = "build", metadata = {}, timeout = 1.5}`, true},
		{"boolean-subschemas", `x = Pipeline{name = "build", metadata = {}, retries = "3"}`, true},
		{"boolean-subschemas", `x = Pipeline{name = "build", metadata = {}, args = "-v"}`, true},
		// `"Type": true` and `"Scope": true` allow the two properties under
		// `"additionalProperties": false`.
		{"oneof_parent_fields", `x = TopLevelDefinitionConfigsItems0Type{group = "g", Type = "builtin:alerting", Scope = "tenant"}`, false},
		{"oneof_parent_fields", `x = TopLevelDefinitionConfigsItems0Type{group = "g", Other = "tenant"}`, true},
	}
	for _, c := range cases {
		input := filepath.Join("testdata", "jsonschema", c.input, "input.json")
		var buf bytes.Buffer
		if err := GenKcl(&buf, input, nil, &GenKclOptions{Mode: ModeJsonSchema}); err != nil {
			t.Fatal(err)
		}
		_, err := kcl.Run("test.k", kcl.WithCode(buf.String()+"\n"+c.instance))
		if (err != nil) != c.wantErr {
			t.Errorf("%s: %s: err=%v, wantErr=%v", c.input, c.instance, err, c.wantErr)
		}
	}
}

// TestGenKclFromJsonSchemaMultiFile executes the schemas generated for a JSON
// Schema whose `$ref`s point to other files, and asserts that the values are
// type-checked against the schemas of these files.
func TestGenKclFromJsonSchemaMultiFile(t *testing.T) {
	var buf bytes.Buffer
	input := filepath.Join("testdata", "jsonschema", "multi-file", "input.json")
	if err := GenKcl(&buf, input, nil, &GenKclOptions{Mode: ModeJsonSchema}); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		instance string
		wantErr  bool
	}{
		{`x = Drawing{
    shapes = [
        Circle{name = "a", radius = 1.5, center = {x = 0.0, y = 1.0, color = "black"}}
        Square{name = "b", size = 2.0, fill = "white", mask = {name = "c", radius = 1.0}}
    ]
    origin = {x = 0.0, y = 0.0}
    author = {email = "a@b.c", metadata = {team = "design"}}
    metadata = {version = 2}
    history = [{shapes = []}]
}`, false},
		// radius must be greater than 0 in Circle.json.
		{`x = Drawing{shapes = [Circle{name = "a", radius = 0.0}]}`, true},
		// name is required in common/Named.json, through Shape.json.
		{`x = Drawing{shapes = [Square{size = 1.0}]}`, true},
		{`x = Drawing{shapes = [], origin = {x = 0.0, y = 0.0, color = "red"}}`, true},
		{`x = Drawing{shapes = [], author = {email = "a"}}`, true},
		// The two Metadata definitions are kept apart.
		{`x = Drawing{shapes = [], metadata = {team = "design"}}`, true},
		{`x = Drawing{shapes = [], author = {metadata = {version = 2}}}`, true},
		{`x = Drawing{shapes = [], history = [{shapes = 1}]}`, true},
	}
	for _, c := range cases {
		_, err := kcl.Run("test.k", kcl.WithCode(buf.String()+"\n"+c.instance))
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err=%v, wantErr=%v", c.instance, err, c.wantErr)
		}
	}
}
