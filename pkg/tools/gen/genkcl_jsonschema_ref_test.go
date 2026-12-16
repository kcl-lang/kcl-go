package gen

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	assert2 "github.com/stretchr/testify/assert"
	"kcl-lang.io/kcl-go/pkg/logger"
)

// genKclFromJsonSchemaFiles writes files, which maps slash-separated paths to
// JSON Schemas, to a directory, converts the file input and returns the
// generated code without the docstrings, along with the logged warnings.
func genKclFromJsonSchemaFiles(t *testing.T, files map[string]string, input string) (code, logs string) {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		filename := filepath.Join(dir, filepath.FromSlash(name))
		assert2.NoError(t, os.MkdirAll(filepath.Dir(filename), 0o755))
		assert2.NoError(t, os.WriteFile(filename, []byte(content), 0o644))
	}

	var logBuf, buf bytes.Buffer
	old := logger.SetLogger(logger.NewStdLogger(&logBuf, "", "", 0))
	defer logger.SetLogger(old)
	err := GenKcl(&buf, filepath.Join(dir, filepath.FromSlash(input)), nil, &GenKclOptions{Mode: ModeJsonSchema})
	assert2.NoError(t, err)

	var lines []string
	docstring := false
	for _, line := range strings.Split(strings.ReplaceAll(buf.String(), "\r\n", "\n"), "\n") {
		if strings.HasSuffix(line, `"""`) {
			docstring = !docstring
		} else if !docstring && line != "" {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n") + "\n", logBuf.String()
}

func TestGenKclFromJsonSchemaFileRefs(t *testing.T) {
	cases := []struct {
		name   string
		files  map[string]string
		input  string
		expect string
	}{
		{
			name: "paths are relative to the file of the ref",
			files: map[string]string{
				"app.json":           `{"type": "object", "properties": {"port": {"$ref": "net/port.json"}}}`,
				"net/port.json":      `{"type": "object", "properties": {"kind": {"$ref": "kind.json"}, "owner": {"$ref": "../owner.json"}}}`,
				"net/kind.json":      `{"enum": ["TCP", "UDP"]}`,
				"owner.json":         `{"type": "object", "properties": {"name": {"type": "string"}}}`,
				"kind.json":          `{"type": "integer"}`,
				"net/net/owner.json": `{"type": "integer"}`,
			},
			input: "app.json",
			expect: `schema App:
    port?: Port
schema Owner:
    name?: str
schema Port:
    kind?: "TCP" | "UDP"
    owner?: Owner
`,
		},
		{
			name: "fragments are looked up in the file of the ref",
			files: map[string]string{
				"app.json":   `{"type": "object", "properties": {"a": {"$ref": "types.json#/$defs/a"}, "b": {"$ref": "#/definitions/b"}}, "definitions": {"b": {"type": "string"}}}`,
				"types.json": `{"$defs": {"a": {"type": "array", "items": {"$ref": "#/definitions/b"}}}, "definitions": {"b": {"type": "integer"}}}`,
			},
			input: "app.json",
			expect: `schema App:
    a?: [int]
    b?: str
`,
		},
		{
			name: "files refer to each other",
			files: map[string]string{
				"parent.json": `{"type": "object", "properties": {"children": {"type": "array", "items": {"$ref": "child.json"}}}}`,
				"child.json":  `{"type": "object", "properties": {"parent": {"$ref": "parent.json"}, "twin": {"$ref": "child.json#"}}}`,
			},
			input: "parent.json",
			expect: `schema Parent:
    children?: [Child]
schema Child:
    parent?: Parent
    twin?: Child
`,
		},
		{
			name: "a file refers to itself by its $id",
			files: map[string]string{
				"v1.json": `{"$id": "https://example.com/node.json", "type": "object", "properties": {
					"next": {"$ref": "https://example.com/node.json"}, "kind": {"$ref": "https://example.com/node.json#/$defs/kind"}
				}, "$defs": {"kind": {"enum": ["leaf", "branch"]}}}`,
			},
			input: "v1.json",
			expect: `schema Node:
    next?: Node
    kind?: "leaf" | "branch"
`,
		},
		{
			name: "a definition refers to its whole file",
			files: map[string]string{
				"app.json":  `{"type": "object", "properties": {"root": {"$ref": "tree.json#/$defs/leaf"}}}`,
				"tree.json": `{"type": "object", "properties": {"name": {"type": "string"}}, "$defs": {"leaf": {"type": "object", "properties": {"tree": {"$ref": "#"}}}}}`,
			},
			input: "app.json",
			expect: `schema App:
    root?: Leaf
schema Leaf:
    tree?: Tree
schema Tree:
    name?: str
`,
		},
		{
			// The names of the converted file and of its definitions are kept.
			name: "schemas with the same name",
			files: map[string]string{
				"app.json": `{"type": "object", "properties": {
					"a": {"$ref": "a.json#/$defs/Item"}, "b": {"$ref": "b.json#/$defs/Item"}, "c": {"$ref": "#/$defs/Item"}, "d": {"$ref": "b.json#/$defs/App"}
				}, "$defs": {"Item": {"type": "object", "properties": {"c": {"type": "string"}}}}}`,
				"a.json": `{"$defs": {"Item": {"type": "object", "properties": {"a": {"type": "string"}}}}}`,
				"b.json": `{"$defs": {"Item": {"type": "object", "properties": {"b": {"$ref": "#/$defs/Item"}}}, "App": {"type": "object", "properties": {"item": {"$ref": "#/$defs/Item"}}}}}`,
			},
			input: "app.json",
			expect: `schema App:
    a?: Item2
    b?: Item3
    c?: Item
    d?: App2
schema App2:
    item?: Item3
schema Item:
    c?: str
schema Item2:
    a?: str
schema Item3:
    b?: Item3
`,
		},
		{
			name: "attributes are inherited through several files",
			files: map[string]string{
				"c.json":      `{"$id": "c.json", "type": "object", "properties": {"c": {"type": "string"}}, "allOf": [{"$ref": "base/b.json"}]}`,
				"base/b.json": `{"$id": "b.json", "type": "object", "properties": {"b": {"type": "string"}}, "allOf": [{"$ref": "a.json"}]}`,
				"base/a.json": `{"$id": "a.json", "type": "object", "properties": {"a": {"type": "string"}, "b": {"type": "integer"}}, "required": ["a"]}`,
			},
			input: "c.json",
			expect: `schema C:
    c?: str
    b?: str
    a: str
`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, logs := genKclFromJsonSchemaFiles(t, c.files, c.input)
			assert2.Equal(t, c.expect, code)
			assert2.Empty(t, logs)
		})
	}
}

// TestGenKclFromJsonSchemaFileRefWarnings checks that a `$ref` to a file that
// can't be used is converted to any, with one warning that gives the reason,
// however many references to the file there are.
func TestGenKclFromJsonSchemaFileRefWarnings(t *testing.T) {
	cases := []struct {
		name  string
		input string
		ref   string
		warns string
	}{
		{"missing file", "app.json", "missing.json", "failed to read the referenced schema file: open "},
		{"invalid file", "app.json", "invalid.json", "failed to parse the referenced schema file "},
		{"file outside the directory", "app/app.json", "../point.json", "the referenced schema file ../point.json isn't read"},
		{"absolute path", "app.json", "/point.json", ""},
		{"missing definition", "app.json", "point.json#/$defs/missing", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, logs := genKclFromJsonSchemaFiles(t, map[string]string{
				c.input:        fmt.Sprintf(`{"type": "object", "properties": {"a": {"$ref": %[1]q}, "b": {"$ref": %[1]q}}}`, c.ref),
				"invalid.json": `{"type": "object"`,
				"point.json":   `{"type": "object", "properties": {"x": {"type": "number"}}}`,
			}, c.input)
			assert2.Equal(t, "schema App:\n    a?: any\n    b?: any\n", code)
			assert2.Equal(t, 2, strings.Count(logs, "failed to resolve ref: "+c.ref), logs)
			if c.warns == "" {
				assert2.Equal(t, 2, strings.Count(logs, "[WARN]"), logs)
			} else {
				assert2.Equal(t, 1, strings.Count(logs, c.warns), logs)
			}
		})
	}
}

// TestGenKclFromJsonSchemaSharedDefinitions checks that a definition is
// converted the same way for every reference to it: its attributes keep their
// names when a referenced schema has an `$id`, the item types of its arrays
// aren't repeated, and the annotations of a reference only apply to it.
func TestGenKclFromJsonSchemaSharedDefinitions(t *testing.T) {
	code, logs := genKclFromJsonSchemaFiles(t, map[string]string{"app.json": `{
  "type": "object",
  "properties": {
    "main": {"$ref": "#/$defs/Server", "default": {"port": 80}},
    "spare": {"$ref": "#/$defs/Server"},
    "ports": {"type": "array", "items": {"$ref": "#/$defs/Tags"}},
    "strict": {"allOf": [{"$ref": "#/$defs/Open"}, {"properties": {"mode": {"type": "string"}}}]},
    "loose": {"allOf": [{"$ref": "#/$defs/Open"}, {"properties": {"mode": {"type": "integer"}}}]}
  },
  "$defs": {
    "Server": {"type": "object", "properties": {"port": {"$ref": "#/$defs/Port"}, "tags": {"$ref": "#/$defs/Tags"}}},
    "Port": {"$id": "Port.json", "type": "integer"},
    "Tags": {"type": "array", "items": {"type": "string"}},
    "Open": {"type": "object", "properties": {"mode": {}}}
  }
}`}, "app.json")
	assert2.Equal(t, `schema App:
    main?: Server = {port = 80}
    spare?: Server
    ports?: [[str]]
    strict?: AppStrict
    loose?: AppLoose
schema AppLoose:
    mode?: int
schema AppStrict:
    mode?: str
schema Server:
    port?: int
    tags?: [str]
`, code)
	assert2.Empty(t, logs)
}

// TestGenKclFromJsonSchemaMutualRefs converts definitions that all refer to
// each other. It doesn't finish if a definition is converted again for every
// path that leads to it.
func TestGenKclFromJsonSchemaMutualRefs(t *testing.T) {
	const count = 30
	var props, defs []string
	for i := 0; i < count; i++ {
		props = append(props, fmt.Sprintf(`"p%d": {"$ref": "#/$defs/T%d", "description": "The T%d."}`, i, i, i))
	}
	for i := 0; i < count; i++ {
		defs = append(defs, fmt.Sprintf(`"T%d": {"type": "object", "properties": {%s}}`, i, strings.Join(props, ", ")))
	}
	code, _ := genKclFromJsonSchemaFiles(t, map[string]string{
		"app.json": fmt.Sprintf(`{"type": "object", "properties": {"root": {"$ref": "#/$defs/T0"}}, "$defs": {%s}}`, strings.Join(defs, ", ")),
	}, "app.json")
	assert2.Equal(t, count+1, strings.Count(code, "schema "))
	assert2.Equal(t, count, strings.Count(code, "    p7?: T7\n"))
}
