package gen

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/emicklei/proto"
	"github.com/iancoleman/strcase"
	"kcl-lang.io/kcl-go/pkg/logger"
	"kcl-lang.io/kcl-go/pkg/source"
)

var defaultFieldTypeMap = map[string]string{
	"uint32":   "int",
	"uint64":   "int",
	"int32":    "int",
	"int64":    "int",
	"sint32":   "int",
	"sint64":   "int",
	"fixed32":  "int",
	"fixed64":  "int",
	"sfixed32": "int",
	"sfixed64": "int",
	"string":   "str",
	"bytes":    "str",
	"bool":     "bool",
	"float":    "float",
	"double":   "float",
}

// protoWellKnownTypes maps the fully-qualified names of the messages
// declared in protoWellKnownTypeFiles to the KCL types of their JSON
// representations, which is how the data is written in JSON and YAML: a
// Timestamp is an RFC 3339 string and a Struct is an object, for example,
// rather than the fields of the message. The 64-bit wrappers map to int like
// int64 and uint64 do, although protobuf writes them as JSON strings.
// See https://protobuf.dev/programming-guides/json/.
var protoWellKnownTypes = map[string]string{
	pbTypAny:                      "any",
	"google.protobuf.Timestamp":   "str",
	"google.protobuf.Duration":    "str",
	"google.protobuf.FieldMask":   "str",
	"google.protobuf.Struct":      "{str:any}",
	"google.protobuf.ListValue":   "[any]",
	"google.protobuf.Value":       "any",
	"google.protobuf.Empty":       "{str:any}",
	"google.protobuf.BoolValue":   "bool",
	"google.protobuf.StringValue": "str",
	"google.protobuf.BytesValue":  "str",
	"google.protobuf.Int32Value":  "int",
	"google.protobuf.Int64Value":  "int",
	"google.protobuf.UInt32Value": "int",
	"google.protobuf.UInt64Value": "int",
	"google.protobuf.FloatValue":  "float",
	"google.protobuf.DoubleValue": "float",
}

// protoNullValue is the fully-qualified name of the enum NullValue declared
// in google/protobuf/struct.proto, whose only value is NULL_VALUE = 0.
const protoNullValue = "google.protobuf.NullValue"

// protoWellKnownTypeFiles are the files of the well-known types that the
// importer knows without reading them, so they aren't looked for like the
// other imported files.
var protoWellKnownTypeFiles = map[string]bool{
	pbTypAnyPkgPath:                    true,
	"google/protobuf/duration.proto":   true,
	"google/protobuf/empty.proto":      true,
	"google/protobuf/field_mask.proto": true,
	"google/protobuf/struct.proto":     true,
	"google/protobuf/timestamp.proto":  true,
	"google/protobuf/wrappers.proto":   true,
}

// genKclFromProto converts the .proto config to KCL schema.
func (k *kclGenerator) genKclFromProto(w io.Writer, filename string, src any) error {
	code, err := source.ReadSource(filename, src)
	if err != nil {
		return err
	}
	parser := proto.NewParser(bytes.NewBuffer(code))
	definitions, err := parser.Parse()
	if err != nil {
		return fmt.Errorf(`error parsing proto file %v: %v`, filename, err)
	}
	// Convert the whole file before writing anything, so that a field type
	// that can't be converted doesn't leave partial KCL code in w.
	var buf bytes.Buffer
	if err = newProtoGenerator(k.opts).genKclFromProtoDef(&buf, filename, definitions); err != nil {
		return fmt.Errorf(`error converting proto file %v: %w`, filename, err)
	}
	_, err = buf.WriteTo(w)
	return err
}

// protoType is the KCL conversion of a message or enum declared in a .proto
// file.
type protoType struct {
	// name is the name of the KCL schema or type alias generated for the
	// declaration. The name of a nested declaration is prefixed with the
	// names of its enclosing messages, e.g. `Outer_Inner` for the message
	// `Inner` declared in the message `Outer`.
	name string
	// kclType is the KCL type of the fields declared with this type: the
	// schema name of a message, or the union of the values of an enum.
	kclType string
	// def is the declaration, a *proto.Message or a *proto.Enum.
	def proto.Visitee
}

// protoOneOfSchema is the KCL schema generated for a field of a oneof.
type protoOneOfSchema struct {
	name      string
	fieldName string
	fieldType string
}

// protoGenerator converts the definitions of a .proto file to KCL schemas and
// type aliases.
type protoGenerator struct {
	opts      *GenKclOptions
	lineBreak string
	// types maps the fully-qualified name of every message and enum declared
	// in the file, e.g. `pkg.Outer.Inner`, to its KCL conversion.
	types map[string]protoType
	// fullNames maps the KCL name of every declaration in types back to its
	// fully-qualified name.
	fullNames map[string]string
	// imported maps the fully-qualified name of every message and enum
	// declared in the files that the file imports, directly or through
	// other imported files, to its KCL conversion. Unlike the declarations
	// of the file, they are only converted if a field refers to them: they
	// are then added to types and queued in importedQueue.
	imported map[string]protoType
	// importedQueue holds the fully-qualified names of the imported
	// declarations that fields refer to, in the order of the first
	// reference. They are written after the declarations of the file.
	importedQueue []string
	// loadedFiles holds the absolute paths of the converted file and of the
	// imported files that have been read.
	loadedFiles map[string]bool
	// oneOfSchemas are the schemas generated for the fields of oneofs. They
	// are written after all other declarations.
	oneOfSchemas []protoOneOfSchema
}

func newProtoGenerator(opts *GenKclOptions) *protoGenerator {
	lineBreak := "\n"
	if runtime.GOOS == "windows" {
		lineBreak = "\r\n"
	}
	return &protoGenerator{
		opts:        opts,
		lineBreak:   lineBreak,
		types:       make(map[string]protoType),
		fullNames:   make(map[string]string),
		imported:    make(map[string]protoType),
		loadedFiles: make(map[string]bool),
	}
}

// genKclFromProtoDef converts the definitions of the .proto file filename to
// KCL schema, along with the messages and enums of the imported files that
// its fields refer to.
func (g *protoGenerator) genKclFromProtoDef(w *bytes.Buffer, filename string, definitions *proto.Proto) error {
	pkg := protoPackage(definitions.Elements)
	if err := g.collectTypes(definitions.Elements, pkg, "", g.addType); err != nil {
		return err
	}
	if path, err := filepath.Abs(filename); err == nil {
		g.loadedFiles[path] = true
	}
	if err := g.loadImports(filename, definitions.Elements); err != nil {
		return err
	}
	if err := g.genDefinitions(w, definitions.Elements, pkg); err != nil {
		return err
	}
	// Writing an imported message can queue the declarations its own
	// fields refer to, so the length of the queue is read on each turn.
	for i := 0; i < len(g.importedQueue); i++ {
		fullName := g.importedQueue[i]
		switch def := g.types[fullName].def.(type) {
		case *proto.Message:
			if err := g.genMessage(w, def, fullName); err != nil {
				return err
			}
		case *proto.Enum:
			g.genEnum(w, fullName)
		}
	}
	for _, oneOfSchema := range g.oneOfSchemas {
		w.WriteString("schema ")
		w.WriteString(oneOfSchema.name)
		w.WriteString(":")
		w.WriteString(g.lineBreak)
		w.WriteString("    ")
		w.WriteString(oneOfSchema.fieldName)
		w.WriteString(": ")
		w.WriteString(oneOfSchema.fieldType)
		w.WriteString(g.lineBreak)
		w.WriteString(g.lineBreak)
	}
	return nil
}

// collectTypes passes the KCL conversion of the messages and enums declared
// in elements, including the nested ones, to add. scope is the fully-qualified
// name of the package or message that declares elements, and prefix is the
// KCL name of that message, or empty at the top level.
func (g *protoGenerator) collectTypes(elements []proto.Visitee, scope, prefix string, add func(fullName string, t protoType) error) error {
	for _, element := range elements {
		switch def := element.(type) {
		case *proto.Message:
			if def.IsExtend {
				continue
			}
			fullName := protoFullName(scope, def.Name)
			name := protoKclName(prefix, def.Name)
			if err := add(fullName, protoType{name: name, kclType: name, def: def}); err != nil {
				return err
			}
			if err := g.collectTypes(def.Elements, fullName, name, add); err != nil {
				return err
			}
		case *proto.Enum:
			var values []string
			for _, e := range def.Elements {
				v, ok := e.(*proto.EnumField)
				if !ok {
					continue
				}
				values = append(values, g.enumValue(v.Name, v.Integer))
			}
			fullName := protoFullName(scope, def.Name)
			name := protoKclName(prefix, def.Name)
			if err := add(fullName, protoType{name: name, kclType: strings.Join(values, " | "), def: def}); err != nil {
				return err
			}
		}
	}
	return nil
}

// enumValue returns the KCL literal type of the enum value name, whose number
// is number: the name as a string, or the number if UseIntegersForNumbers is
// set.
func (g *protoGenerator) enumValue(name string, number int) string {
	if g.opts.UseIntegersForNumbers {
		return strconv.Itoa(number)
	}
	return fmt.Sprintf(`"%v"`, name)
}

// addType records t as the KCL conversion of the message or enum fullName.
func (g *protoGenerator) addType(fullName string, t protoType) error {
	if other, ok := g.fullNames[t.name]; ok {
		return fmt.Errorf(`"%v" and "%v" both convert to the KCL name "%v"`, other, fullName, t.name)
	}
	g.fullNames[t.name] = fullName
	g.types[fullName] = t
	return nil
}

// genDefinitions writes the KCL code of the messages and enums declared in
// elements, each one followed by the messages and enums nested in it. scope
// is the fully-qualified name of the package or message that declares
// elements.
func (g *protoGenerator) genDefinitions(w *bytes.Buffer, elements []proto.Visitee, scope string) error {
	for _, element := range elements {
		switch def := element.(type) {
		// Convert proto message to kcl schema
		case *proto.Message:
			if def.IsExtend {
				// An extension adds fields to a message that is usually
				// declared in another file, which a KCL schema can't express.
				logger.GetLogger().Warningf("unsupported extend statement for %v", def.Name)
				continue
			}
			fullName := protoFullName(scope, def.Name)
			if err := g.genMessage(w, def, fullName); err != nil {
				return err
			}
			if err := g.genDefinitions(w, def.Elements, fullName); err != nil {
				return err
			}
		// Convert proto enum to kcl type alias
		case *proto.Enum:
			g.genEnum(w, protoFullName(scope, def.Name))
		}
	}
	return nil
}

// genEnum writes the KCL type alias of the enum whose fully-qualified name is
// fullName.
func (g *protoGenerator) genEnum(w *bytes.Buffer, fullName string) {
	t := g.types[fullName]
	w.WriteString("type ")
	w.WriteString(t.name)
	w.WriteString(" = ")
	w.WriteString(t.kclType)
	w.WriteString(g.lineBreak)
}

// genMessage writes the KCL schema of the message def, whose fully-qualified
// name is fullName. The messages and enums nested in it are left to the
// caller.
func (g *protoGenerator) genMessage(w *bytes.Buffer, def *proto.Message, fullName string) error {
	name := g.types[fullName].name
	w.WriteString("schema ")
	w.WriteString(name)
	w.WriteString(":")
	w.WriteString(g.lineBreak)

	for _, element := range def.Elements {
		switch field := element.(type) {
		case *proto.NormalField:
			fieldType, err := g.resolveType(fullName, field.Type)
			if err != nil {
				return err
			}
			w.WriteString("    ")
			w.WriteString(field.Name)
			if field.Optional {
				w.WriteString("?")
			}
			w.WriteString(": ")
			if field.Repeated {
				w.WriteString("[")
			}
			w.WriteString(fieldType)
			if field.Repeated {
				w.WriteString("]")
			}
			w.WriteString(g.lineBreak)
		case *proto.Oneof:
			var oneOfSchemaNames []string
			for i, element := range field.Elements {
				oneOfField, ok := element.(*proto.OneOfField)
				if !ok {
					continue
				}
				fieldType, err := g.resolveType(fullName, oneOfField.Type)
				if err != nil {
					return err
				}
				oneOfSchemaName := fmt.Sprintf("%s%sOneOf%v", name, strcase.ToCamel(field.Name), i)
				oneOfSchemaNames = append(oneOfSchemaNames, oneOfSchemaName)
				g.oneOfSchemas = append(g.oneOfSchemas, protoOneOfSchema{
					name:      oneOfSchemaName,
					fieldName: oneOfField.Name,
					fieldType: fieldType,
				})
			}
			w.WriteString("    ")
			w.WriteString(field.Name)
			w.WriteString(": ")
			w.WriteString(strings.Join(oneOfSchemaNames, " | "))
			w.WriteString(g.lineBreak)
		case *proto.MapField:
			keyType, err := g.resolveType(fullName, field.KeyType)
			if err != nil {
				return err
			}
			fieldType, err := g.resolveType(fullName, field.Type)
			if err != nil {
				return err
			}
			w.WriteString("    ")
			w.WriteString(field.Name)
			w.WriteString(": {")
			w.WriteString(keyType)
			w.WriteString(":")
			w.WriteString(fieldType)
			w.WriteString("}")
			w.WriteString(g.lineBreak)
		}
	}

	w.WriteString(g.lineBreak)
	return nil
}

// resolveType returns the KCL type of a field declared with the type typ in
// the message whose fully-qualified name is scope. Like protoc, it looks typ
// up in scope first and then in each enclosing scope up to the root, unless
// typ is fully-qualified with a leading dot. In each scope, the messages and
// enums of the imported files are looked up after the ones declared in the
// file, and the well-known types last. An imported declaration is queued to
// be converted the first time a field refers to it.
func (g *protoGenerator) resolveType(scope, typ string) (string, error) {
	name := typ
	if strings.HasPrefix(name, ".") {
		name, scope = name[1:], ""
	}
	if kclType, ok := defaultFieldTypeMap[name]; ok {
		return kclType, nil
	}
	for {
		fullName := protoFullName(scope, name)
		if t, ok := g.types[fullName]; ok {
			return t.kclType, nil
		}
		if t, ok := g.imported[fullName]; ok {
			if err := g.addType(fullName, t); err != nil {
				return "", err
			}
			g.importedQueue = append(g.importedQueue, fullName)
			return t.kclType, nil
		}
		if kclType, ok := protoWellKnownTypes[fullName]; ok {
			return kclType, nil
		}
		if fullName == protoNullValue {
			// Converted like the enums declared in the file. protobuf
			// reads NULL_VALUE and 0 like JSON null, which only an
			// optional KCL attribute accepts.
			return g.enumValue("NULL_VALUE", 0), nil
		}
		if scope == "" {
			return "", fmt.Errorf(`this "%v" is not currently supported`, typ)
		}
		scope = scope[:max(strings.LastIndex(scope, "."), 0)]
	}
}

// loadImports reads the files imported by the file filename, whose top-level
// definitions are elements, and then the files they import in turn, and
// records the messages and enums they declare in g.imported. Like protoc, it
// takes the path of an import relative to an import root: it is looked up in
// the directory of the importing file and then in each of its parent
// directories, so that both `import "meta.proto"` next to the file and
// `import "demo/common/v1/meta.proto"` from the root of a source tree are
// found. An import that isn't found only logs a warning, since its types
// might not be used by any field, as for the files of custom options.
func (g *protoGenerator) loadImports(filename string, elements []proto.Visitee) error {
	dir := filepath.Dir(filename)
	for _, element := range elements {
		imp, ok := element.(*proto.Import)
		if !ok || protoWellKnownTypeFiles[imp.Filename] {
			continue
		}
		path, err := findProtoImport(dir, imp.Filename)
		if err != nil {
			logger.GetLogger().Warningf("%v", err)
			continue
		}
		if g.loadedFiles[path] {
			continue
		}
		g.loadedFiles[path] = true
		code, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf(`error reading imported proto file %v: %w`, path, err)
		}
		definitions, err := proto.NewParser(bytes.NewBuffer(code)).Parse()
		if err != nil {
			return fmt.Errorf(`error parsing imported proto file %v: %v`, path, err)
		}
		if err := g.collectTypes(definitions.Elements, protoPackage(definitions.Elements), "", g.addImportedType); err != nil {
			return err
		}
		if err := g.loadImports(path, definitions.Elements); err != nil {
			return err
		}
	}
	return nil
}

// addImportedType records t as the KCL conversion of the message or enum
// fullName declared in an imported file. A declaration with the same
// fully-qualified name in another file, which protoc rejects, is ignored.
func (g *protoGenerator) addImportedType(fullName string, t protoType) error {
	if _, ok := g.imported[fullName]; !ok {
		g.imported[fullName] = t
	}
	return nil
}

// findProtoImport returns the absolute path of the file imported as name, a
// slash-separated path relative to an import root, from a file in the
// directory dir. The file is looked up in dir and then in each parent
// directory of dir.
func findProtoImport(dir, name string) (string, error) {
	rel := filepath.FromSlash(name)
	if !filepath.IsLocal(rel) {
		return "", fmt.Errorf("invalid import path %v", name)
	}
	start, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for dir := start; ; {
		path := filepath.Join(dir, rel)
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("imported file %v not found in %v or its parent directories", name, start)
		}
		dir = parent
	}
}

// protoPackage returns the package declared in elements, the top-level
// definitions of a .proto file, or an empty string if there is none.
func protoPackage(elements []proto.Visitee) string {
	var pkg string
	for _, element := range elements {
		if p, ok := element.(*proto.Package); ok {
			pkg = p.Name
		}
	}
	return pkg
}

// protoFullName returns the fully-qualified name of the declaration name in
// scope, the fully-qualified name of a package or message.
func protoFullName(scope, name string) string {
	if scope == "" {
		return name
	}
	return scope + "." + name
}

// protoKclName returns the KCL name of the declaration name nested in the
// message whose KCL name is prefix. It mirrors the Go names that
// protoc-gen-go generates for nested declarations, e.g. `Outer_Inner`.
func protoKclName(prefix, name string) string {
	if prefix == "" {
		return name
	}
	return prefix + "_" + name
}
