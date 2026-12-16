package gen

import (
	"maps"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"kcl-lang.io/kcl-go/pkg/3rdparty/jsonschema"
	"kcl-lang.io/kcl-go/pkg/logger"
)

// jsonSchemaFile is a JSON Schema document read from a file: the file that is
// converted, or a file that a `$ref` points to.
type jsonSchemaFile struct {
	// path is the slash-separated path of the file, relative to the
	// directory of the converted file.
	path string
	// schema is the schema at the root of the document.
	schema *jsonschema.Schema
}

// jsonSchemaFiles finds the schemas that the `$ref` keywords of a JSON Schema
// file point to, in the file itself and in the files next to it.
type jsonSchemaFiles struct {
	// dir is the directory of the converted file. Only the files in it and
	// in its subdirectories are read.
	dir string
	// root is the converted file.
	root *jsonSchemaFile
	// byPath maps the path of every file that was looked for to the file, or
	// to nil if it can't be used.
	byPath map[string]*jsonSchemaFile
	// bySchema maps a schema to the file that it is written in, which its
	// `$ref` is relative to.
	bySchema map[*jsonschema.Schema]*jsonSchemaFile
	// rootNames holds the names that the references within the converted
	// file give to its definitions, which the schemas of the other files
	// don't take.
	rootNames map[string]bool
}

// newJsonSchemaFiles returns the files that the schema root, the content of
// the file filename, can refer to.
func newJsonSchemaFiles(filename string, root *jsonschema.Schema) *jsonSchemaFiles {
	file := &jsonSchemaFile{path: filepath.Base(filename), schema: root}
	files := &jsonSchemaFiles{
		dir:       filepath.Dir(filename),
		root:      file,
		byPath:    map[string]*jsonSchemaFile{file.path: file},
		bySchema:  make(map[*jsonschema.Schema]*jsonSchemaFile),
		rootNames: make(map[string]bool),
	}
	files.addSchemas(file, root)
	for s := range files.bySchema {
		if ref, ok := s.Keywords["$ref"].(*jsonschema.Ref); ok && strings.HasPrefix(ref.Reference, "#") {
			files.rootNames[files.refName(s, ref)] = true
		}
	}
	return files
}

// addSchemas records that s and the schemas in it are written in file. Only the
// keywords whose schemas are converted to KCL are followed.
func (f *jsonSchemaFiles) addSchemas(file *jsonSchemaFile, s *jsonschema.Schema) {
	if s == nil || f.bySchema[s] != nil {
		return
	}
	f.bySchema[s] = file
	for _, keyword := range s.Keywords {
		var schemas []*jsonschema.Schema
		switch v := keyword.(type) {
		case *jsonschema.Defs:
			schemas = slices.Collect(maps.Values(*v))
		case *jsonschema.Properties:
			for _, prop := range *v {
				schemas = append(schemas, prop.Value)
			}
		case *jsonschema.PatternProperties:
			for _, prop := range *v {
				schemas = append(schemas, prop.Schema)
			}
		case *jsonschema.AdditionalProperties:
			schemas = []*jsonschema.Schema{(*jsonschema.Schema)(v)}
		case *jsonschema.Items:
			schemas = v.Schemas
		case *jsonschema.AllOf:
			schemas = *v
		case *jsonschema.AnyOf:
			schemas = *v
		case *jsonschema.OneOf:
			schemas = *v
		}
		for _, schema := range schemas {
			f.addSchemas(file, schema)
		}
	}
}

// resolveRef returns the schema that the `$ref` keyword of s points to, or nil
// if s has no `$ref` or it can't be resolved.
//
// A relative path, e.g. `Circle.json` or `common/types.json#/$defs/Point`, is
// relative to the file that s is written in. Any other reference to another
// document, e.g. a URL, is left to the schema registry.
func (f *jsonSchemaFiles) resolveRef(s *jsonschema.Schema) *jsonschema.Schema {
	ref, ok := s.Keywords["$ref"].(*jsonschema.Ref)
	if !ok {
		return nil
	}
	var target *jsonSchemaFile
	address, fragment, _ := strings.Cut(ref.Reference, "#")
	if file := f.bySchema[s]; file != nil {
		if address == "" || address == strings.TrimSuffix(file.schema.Id, "#") {
			target = file
		} else if isRelativePath(address) {
			target = f.load(path.Join(path.Dir(file.path), address))
		}
	}
	if target == nil {
		return ref.ResolveRef(f.root.schema)
	}
	local := &jsonschema.Ref{Reference: "#" + fragment}
	refSch := local.ResolveRef(target.schema)
	f.addSchemas(target, refSch)
	return refSch
}

// refName returns the name that the `$ref` keyword of s gives to the schema it
// points to: the last segment of the reference, e.g. `Point` for both
// `Point.json` and `#/$defs/Point`, or the name of the file for a reference to
// the whole file, `#`.
func (f *jsonSchemaFiles) refName(s *jsonschema.Schema, ref *jsonschema.Ref) string {
	name := ref.Reference
	if file := f.bySchema[s]; file != nil && strings.Trim(name, "#") == "" {
		name = file.path
	}
	name = name[strings.LastIndex(name, "/")+1:]
	return convertPropertyName(strings.ReplaceAll(name, ".json", ""), CamelCase)
}

// load returns the file at the slash-separated path name, relative to f.dir,
// or nil if it can't be read. Each file is read, and warned about, once.
func (f *jsonSchemaFiles) load(name string) *jsonSchemaFile {
	if file, ok := f.byPath[name]; ok {
		return file
	}
	f.byPath[name] = nil
	if !filepath.IsLocal(filepath.FromSlash(name)) {
		logger.GetLogger().Warningf("the referenced schema file %s isn't read, as it is outside the directory of the converted file", name)
		return nil
	}
	filename := filepath.Join(f.dir, filepath.FromSlash(name))
	code, err := os.ReadFile(filename)
	if err != nil {
		logger.GetLogger().Warningf("failed to read the referenced schema file: %s", err)
		return nil
	}
	schema := &jsonschema.Schema{}
	if err := schema.UnmarshalJSON(code); err != nil {
		logger.GetLogger().Warningf("failed to parse the referenced schema file %s: %s", filename, err)
		return nil
	}
	file := &jsonSchemaFile{path: name, schema: schema}
	f.byPath[name] = file
	f.addSchemas(file, schema)
	return file
}

// isRelativePath reports whether address, the part of a `$ref` before the `#`,
// is a relative path rather than a URL or an absolute path.
func isRelativePath(address string) bool {
	u, err := url.Parse(address)
	return err == nil && !u.IsAbs() && u.Host == "" && !path.IsAbs(address)
}

// isPlainRef reports whether s, which has a `$ref`, has no other keywords than
// annotations, so that it describes the same KCL schema as every other plain
// reference to the same target.
func isPlainRef(s *jsonschema.Schema) bool {
	for _, keyword := range s.Keywords {
		switch keyword.(type) {
		case *jsonschema.Ref, *jsonschema.Title, *jsonschema.Description, *jsonschema.Comment,
			*jsonschema.Default, *jsonschema.Examples, *jsonschema.ReadOnly, *jsonschema.WriteOnly,
			*jsonschema.SchemaURI, *jsonschema.ID, *jsonschema.Defs:
		default:
			return false
		}
	}
	return true
}

// isDocumentKeyword reports whether a keyword identifies a schema or holds the
// definitions of its document. Unlike the other keywords, it isn't taken over
// by the schemas that refer to the schema.
func isDocumentKeyword(keyword jsonschema.Keyword) bool {
	switch keyword.(type) {
	case *jsonschema.SchemaURI, *jsonschema.ID, *jsonschema.Defs:
		return true
	}
	return false
}

// schemaName returns the name of the KCL schema generated for obj, a schema on
// the current conversion path. It is obj.name, followed by a number if another
// schema has that name, e.g. the second `Address` of two files that both define
// one. The schemas around obj are named first.
func (ctx *convertContext) schemaName(obj *pathObject) string {
	for _, o := range ctx.pathObjects {
		if o.result.IsSchema && o.schemaName == "" {
			target := o.schema
			if o.ref != nil {
				target = o.ref
			}
			o.schemaName = o.name
			for i := 2; !ctx.isFreeName(o.schemaName, target); i++ {
				o.schemaName = o.name + strconv.Itoa(i)
			}
			ctx.schemaNames[o.schemaName] = target
		}
		if o == obj {
			break
		}
	}
	return obj.schemaName
}

// isFreeName reports whether the KCL schema generated for s can be called name.
func (ctx *convertContext) isFreeName(name string, s *jsonschema.Schema) bool {
	if other := ctx.schemaNames[name]; other != nil {
		return other == s
	}
	return ctx.files.bySchema[s] == ctx.files.root || !ctx.files.rootNames[name]
}
