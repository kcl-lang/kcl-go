package gen

import (
	"errors"
	"fmt"

	"github.com/getkin/kin-openapi/openapi3"
	"kcl-lang.io/kcl-go/pkg/spec/gpyrpc"

	"os"
	"path/filepath"
	"strings"

	kcl "kcl-lang.io/kcl-go"

	api "kcl-lang.io/kcl-go/pkg/kcl"
)

// No kcl files
var ErrNoKclFiles = errors.New("No input KCL files")

const (
	ExtensionKclType             = "x-kcl-type"
	ExtensionKclDecorators       = "x-kcl-decorators"
	ExtensionKclUnionTypes       = "x-kcl-union-types"
	ExtensionKclDictKeyType      = "x-kcl-dict-key-type"
	ExtensionKclIsIndexSignature = "x-kcl-is-index-signature"
	ExtensionKclExamples         = "x-kcl-examples"
)

// An additional field 'Name' is added to the original 'KclType'.
//
// 'Name' is the name of the kcl type.
//
// 'RelPath' is the relative path to the package home path.
type NamedKclType struct {
	*gpyrpc.KclType
	Name    string
	RelPath string
}

// IsSchema returns true if the type is schema.
func IsSchema(kt *NamedKclType) bool {
	return kt.Type == "schema"
}

// IsSchemaType returns true if the type is schema type.
func IsSchemaType(kt *NamedKclType) bool {
	return IsSchema(kt) && kt.SchemaName == kt.Name
}

// IsSchemaInstance returns true if the type is schema instance.
func IsSchemaInstance(kt *NamedKclType) bool {
	return IsSchema(kt) && kt.SchemaName != kt.Name
}

// IsSchemaNamed returns true if the type is schema and the name is equal to the given name.
func IsSchemaNamed(kt *NamedKclType, name string) bool {
	return IsSchema(kt) && kt.Name == name
}

// Get all schema type mapping within the root path.
func GetSchemaTypeMappingByPath(root string) (map[string]map[string]*NamedKclType, error) {
	schemaTypes := make(map[string]map[string]*NamedKclType)
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			filteredTypeMap := make(map[string]*NamedKclType)
			opts := kcl.NewOption()
			schemaTypeMap, err := api.GetFullSchemaTypeMapping([]string{path}, "", *opts)
			if err != nil && err.Error() != ErrNoKclFiles.Error() {
				return err
			}
			relPath, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			if len(schemaTypeMap) != 0 && schemaTypeMap != nil {
				for kName, kType := range schemaTypeMap {
					kTy := &NamedKclType{
						KclType: kType,
						Name:    kName,
						RelPath: relPath,
					}
					if IsSchemaType(kTy) {
						filteredTypeMap[kName] = kTy
					}
				}
				if len(filteredTypeMap) > 0 {
					schemaTypes[relPath] = filteredTypeMap
				}
			}
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return schemaTypes, nil
}

// ExportOpenAPIV3Spec exports open api v3 spec of a kcl package
func ExportOpenAPIV3Spec(pkgPath string) (*openapi3.T, error) {
	s, err := ExportSwaggerV2Spec(pkgPath)
	if err != nil {
		return nil, err
	}
	return SwaggerV2ToOpenAPIV3Spec(s), nil
}

// ExportOpenAPITypeToSchema exports open api v3 schema ref from the kcl type.
// References to other schemas point to the components of the document.
func ExportOpenAPITypeToSchema(ty *KclOpenAPIType) *openapi3.SchemaRef {
	e := schemaExporter{refPrefix: oaiV3Ref}
	return e.export(ty)
}

// schemaExporter converts kcl types to the schemas of an OpenAPI v3 or a JSON
// Schema document.
type schemaExporter struct {
	// refPrefix is the location of the definitions in the document.
	refPrefix string
	// definitions holds the schemas that the document can refer to. Any other
	// schema, e.g. one of an external package, is exported as an object
	// instead of a reference that can't be resolved. If definitions is nil,
	// all the references are kept.
	definitions map[string]*KclOpenAPIType
}

func (e *schemaExporter) export(ty *KclOpenAPIType) *openapi3.SchemaRef {
	s := &openapi3.Schema{
		Type:        ty.jsonTypes(),
		Format:      string(ty.Format),
		Enum:        ty.GetAnyEnum(),
		ReadOnly:    ty.ReadOnly,
		Deprecated:  ty.IsDeprecated(),
		Description: ty.Description,
		Properties:  make(openapi3.Schemas),
		Required:    ty.Required,
		Extensions:  ty.GetExtensionsMapping(),
	}
	if value, ok := kclLiteralValue(ty.Default); ok {
		s.Default = value
	}
	for i, t := range ty.Properties {
		s.Properties[i] = e.export(t)
	}
	if ty.Items != nil {
		s.Items = e.export(ty.Items)
	}
	if ty.AdditionalProperties != nil {
		s.AdditionalProperties = openapi3.AdditionalProperties{
			Schema: e.export(ty.AdditionalProperties),
		}
	}
	if ty.KclExtensions != nil {
		e.exportUnion(s, ty.XKclUnionTypes)
	}
	if len(ty.Examples) > 0 {
		// The examples are KCL code, not instances of the schema, so they
		// can't be the standard example of the schema.
		s.Extensions[ExtensionKclExamples] = ty.Examples
	}
	if len(ty.ExternalDocs) > 0 {
		s.ExternalDocs = &openapi3.ExternalDocs{
			Description: ty.ExternalDocs,
		}
	}
	ref := &openapi3.SchemaRef{Value: s}
	if ty.Ref != "" {
		id := Ref2SchemaId(ty.Ref)
		if _, ok := e.definitions[id]; ok || e.definitions == nil {
			ref.Ref = e.refPrefix + id
		}
	}
	return ref
}

// exportUnion adds the member types of a union type to its schema s. The
// literals of the same type are combined into one enum, so that a union of
// them, e.g. "TCP" | "UDP", is exported as a plain enum.
func (e *schemaExporter) exportUnion(s *openapi3.Schema, members []*KclOpenAPIType) {
	var anyOf openapi3.SchemaRefs
	enums := make(map[string]*openapi3.Schema)
	for _, member := range members {
		schema := e.export(member)
		if len(schema.Value.Enum) == 0 {
			anyOf = append(anyOf, schema)
			continue
		}
		// The member can be a union of literals itself, e.g. a type alias, so
		// take the type and format from its schema.
		key := strings.Join(schema.Value.Type.Slice(), ",") + "/" + schema.Value.Format
		if enum, ok := enums[key]; ok {
			enum.Enum = append(enum.Enum, schema.Value.Enum...)
			continue
		}
		enums[key] = &openapi3.Schema{
			Type:   schema.Value.Type,
			Format: schema.Value.Format,
			Enum:   schema.Value.Enum,
		}
		anyOf = append(anyOf, &openapi3.SchemaRef{Value: enums[key]})
	}
	if len(anyOf) == 1 && len(enums) == 1 {
		enum := anyOf[0].Value
		s.Type, s.Format, s.Enum = enum.Type, enum.Format, enum.Enum
		return
	}
	s.AnyOf = anyOf
}

// ExportSwaggerV2Spec extracts the swagger v2 representation of a
// kcl package without the external dependencies in kcl.mod
func ExportSwaggerV2Spec(path string) (*SwaggerV2Spec, error) {
	spec := &SwaggerV2Spec{
		Swagger:     "2.0",
		Definitions: make(map[string]*KclOpenAPIType),
		Paths:       map[string]any{},
	}
	pkgMapping, err := GetSchemaTypeMappingByPath(path)
	if err != nil {
		return spec, err
	}
	// package path -> package
	for packagePath, p := range pkgMapping {
		// schema name -> schema type
		for _, t := range p {
			id := SchemaId(packagePath, t.KclType)
			spec.Definitions[id] = GetKclOpenAPIType(packagePath, t.KclType, false)
		}
	}
	return spec, nil
}

// filterSpecByIncludePaths returns a copy of spec that keeps only schemas
// whose dotted package name (KclExtensions.XKclModelType.Import.Package)
// matches one of the includePaths, plus any schema transitively referenced
// via $ref by a kept schema.
//
// Empty includePaths returns spec unchanged. Paths that are not absolute are
// resolved against pkgPath. Matching uses dotted, slash-normalised package
// names so callers can pass either "./api" or "api" or "api/v1".
func filterSpecByIncludePaths(spec *SwaggerV2Spec, pkgPath string, includePaths []string) (*SwaggerV2Spec, error) {
	if len(includePaths) == 0 {
		return spec, nil
	}
	includeSet := make(map[string]struct{}, len(includePaths))
	for _, p := range includePaths {
		resolved := p
		if !filepath.IsAbs(resolved) {
			resolved = filepath.Join(pkgPath, resolved)
		}
		rel, err := filepath.Rel(pkgPath, resolved)
		if err != nil {
			return nil, fmt.Errorf("include path %q could not be resolved against %s: %s", p, pkgPath, err)
		}
		if rel == "." {
			includeSet[""] = struct{}{}
			continue
		}
		dotted := strings.Join(strings.Split(filepath.ToSlash(rel), "/"), ".")
		includeSet[dotted] = struct{}{}
	}
	// First pass: mark schemas whose package matches an include path.
	keep := make(map[string]bool, len(spec.Definitions))
	for id, schema := range spec.Definitions {
		if schema == nil || schema.KclExtensions == nil || schema.KclExtensions.XKclModelType == nil {
			continue
		}
		if schema.KclExtensions.XKclModelType.Import == nil {
			continue
		}
		pkg := schema.KclExtensions.XKclModelType.Import.Package
		if _, ok := includeSet[pkg]; ok {
			keep[id] = true
		}
	}
	// Second pass: also keep the transitive dependencies of the kept
	// schemas.
	keepReferencedSchemas(spec.Definitions, keep)
	return copySpecWithDefinitions(spec, spec.Definitions, keep), nil
}

// filterDeprecatedSchemas returns a copy of spec without the schemas and the
// schema attributes decorated with @deprecated. A deprecated schema is kept
// if an attribute that isn't deprecated still uses it, directly or through
// other schemas, so that the documentation of the attribute doesn't link to
// a missing schema. spec itself is left unchanged.
func filterDeprecatedSchemas(spec *SwaggerV2Spec) *SwaggerV2Spec {
	definitions := make(map[string]*KclOpenAPIType, len(spec.Definitions))
	keep := make(map[string]bool, len(spec.Definitions))
	for id, schema := range spec.Definitions {
		definitions[id] = withoutDeprecatedAttributes(schema)
		if !schema.IsDeprecated() {
			keep[id] = true
		}
	}
	keepReferencedSchemas(definitions, keep)
	return copySpecWithDefinitions(spec, definitions, keep)
}

// withoutDeprecatedAttributes returns a copy of schema without the attributes
// decorated with @deprecated, or schema itself if none of its attributes is
// deprecated.
func withoutDeprecatedAttributes(schema *KclOpenAPIType) *KclOpenAPIType {
	if schema == nil {
		return nil
	}
	deprecated := make(map[string]bool)
	for name, property := range schema.Properties {
		if property.IsDeprecated() {
			deprecated[name] = true
		}
	}
	if len(deprecated) == 0 {
		return schema
	}
	filtered := *schema
	filtered.Properties = make(map[string]*KclOpenAPIType, len(schema.Properties)-len(deprecated))
	for name, property := range schema.Properties {
		if !deprecated[name] {
			filtered.Properties[name] = property
		}
	}
	filtered.Required = nil
	for _, name := range schema.Required {
		if !deprecated[name] {
			filtered.Required = append(filtered.Required, name)
		}
	}
	return &filtered
}

// keepReferencedSchemas adds to keep every schema of definitions that a kept
// schema references, directly or transitively. References to schemas that
// aren't in definitions, e.g. the schemas of external packages, are skipped.
func keepReferencedSchemas(definitions map[string]*KclOpenAPIType, keep map[string]bool) {
	for {
		progressed := false
		for id := range keep {
			for _, ref := range collectSchemaRefs(definitions[id]) {
				if _, ok := definitions[ref]; ok && !keep[ref] {
					keep[ref] = true
					progressed = true
				}
			}
		}
		if !progressed {
			return
		}
	}
}

// copySpecWithDefinitions returns a copy of spec that holds the schemas of
// definitions whose IDs are in keep.
func copySpecWithDefinitions(spec *SwaggerV2Spec, definitions map[string]*KclOpenAPIType, keep map[string]bool) *SwaggerV2Spec {
	filtered := &SwaggerV2Spec{
		Swagger:     spec.Swagger,
		Info:        spec.Info,
		Definitions: make(map[string]*KclOpenAPIType, len(keep)),
		Paths:       spec.Paths,
	}
	for id := range keep {
		filtered.Definitions[id] = definitions[id]
	}
	return filtered
}

// collectSchemaRefs returns the schema IDs referenced from a single
// KclOpenAPIType (via $ref on properties, items, additionalProperties, union
// types, dict key types and function types). It is used by
// keepReferencedSchemas to compute the transitive closure of the kept
// schemas.
func collectSchemaRefs(schema *KclOpenAPIType) []string {
	if schema == nil {
		return nil
	}
	seen := map[string]struct{}{}
	var visit func(t *KclOpenAPIType)
	visit = func(t *KclOpenAPIType) {
		if t == nil {
			return
		}
		if t.Ref != "" {
			if id := Ref2SchemaId(t.Ref); id != "" {
				seen[id] = struct{}{}
			}
		}
		for _, p := range t.Properties {
			visit(p)
		}
		if t.Items != nil {
			visit(t.Items)
		}
		if t.AdditionalProperties != nil {
			visit(t.AdditionalProperties)
		}
		if t.KclExtensions != nil {
			for _, u := range t.XKclUnionTypes {
				visit(u)
			}
			visit(t.XKclDictKeyType)
			if fn := t.XKclFunctionType; fn != nil {
				for _, p := range fn.Params {
					visit(p)
				}
				visit(fn.ReturnTy)
			}
		}
	}
	visit(schema)
	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	return out
}

// SwaggerV2ToOpenAPIV3Spec converts swagger v2 spec to open api v3 spec.
func SwaggerV2ToOpenAPIV3Spec(s *SwaggerV2Spec) *openapi3.T {
	t := &openapi3.T{
		OpenAPI: oaiV3Version,
		Info: &openapi3.Info{
			Title:       s.Info.Title,
			Description: s.Info.Description,
			Version:     s.Info.Version,
		},
		Paths: &openapi3.Paths{},
		Components: &openapi3.Components{
			Schemas: make(openapi3.Schemas),
		},
	}
	e := schemaExporter{refPrefix: oaiV3Ref, definitions: s.Definitions}
	for i, d := range s.Definitions {
		t.Components.Schemas[i] = e.export(d)
	}
	return t
}

// SwaggerV2ToJsonSchema converts the schema with the given ID, e.g.
// "api.v1.App", in the swagger v2 spec to a JSON Schema (draft-07) document.
// The document also holds the definitions of the schemas that the schema
// refers to, directly or through other schemas, so it can be used on its own.
func SwaggerV2ToJsonSchema(s *SwaggerV2Spec, id string) (*openapi3.Schema, error) {
	root, ok := s.Definitions[id]
	if !ok {
		return nil, fmt.Errorf("schema %s not found in the spec", id)
	}
	e := schemaExporter{refPrefix: oaiV2Ref, definitions: s.Definitions}
	schema := e.export(root).Value
	schema.SchemaDialect = jsonSchemaDraft7
	// The root schema is only in the definitions if it's recursive.
	referenced := make(map[string]bool)
	for _, ref := range collectSchemaRefs(root) {
		if _, ok := s.Definitions[ref]; ok {
			referenced[ref] = true
		}
	}
	keepReferencedSchemas(s.Definitions, referenced)
	if len(referenced) > 0 {
		definitions := make(openapi3.Schemas, len(referenced))
		for ref := range referenced {
			definitions[ref] = e.export(s.Definitions[ref])
		}
		schema.Extensions["definitions"] = definitions
	}
	return schema, nil
}

// ExportSwaggerV2SpecString exports swagger v2 spec of a kcl package
func ExportSwaggerV2SpecString(pkgPath string) (string, error) {
	spec, err := ExportSwaggerV2Spec(pkgPath)
	if err != nil {
		return "", err
	}
	return jsonString(spec), nil
}

// SwaggerV2Spec defines KCL OpenAPI Spec based on Swagger v2.0
type SwaggerV2Spec struct {
	Definitions map[string]*KclOpenAPIType `json:"definitions"`
	Paths       map[string]any             `json:"paths"`
	Swagger     string                     `json:"swagger"`
	Info        SpecInfo                   `json:"info"`
}

// SpecInfo defines KCL package info
type SpecInfo struct {
	Title       string `json:"title"`
	Version     string `json:"version"`
	Description string `json:"description,omitempty"`
}

// KclOpenAPIType defines the KCL representation of SchemaObject field in Swagger v2.0.
// And the mapping between kcl type and the Kcl OpenAPI type is:
/*

## basic types
	┌───────────────────────┬──────────────────────────────────────┐
	│      KCL Types        │      KCL OpenAPI Types (format)      │
	├───────────────────────┼──────────────────────────────────────┤
	│       str             │         string                       │
	├───────────────────────┼──────────────────────────────────────┤
	│       int             │        integer(int64)                │
	├───────────────────────┼──────────────────────────────────────┤
	│      float            │         number(float)                │
	├───────────────────────┼──────────────────────────────────────┤
	│       bool            │             bool                     │
	├───────────────────────┼──────────────────────────────────────┤
	│   number_multiplier   │    string(units.NumberMultiplier)    │
	└───────────────────────┴──────────────────────────────────────┘
## Composite Types
	┌───────────────────────┬───────────────────────────────────────────────────────────────────────────────┐
	│      KCL Types        │      KCL OpenAPI Types (format)                                               │
	├───────────────────────┼───────────────────────────────────────────────────────────────────────────────┤
	│       list            │   type:array, items: itemType                                                 │
	├───────────────────────┼───────────────────────────────────────────────────────────────────────────────┤
	│       dict            │   type: object, additionalProperties: valueType, x-kcl-dict-key-type: keyType │
	├───────────────────────┼───────────────────────────────────────────────────────────────────────────────┤
	│      union            │   type: object, x-kcl-union-types: unionTypes                                 │
	├───────────────────────┼───────────────────────────────────────────────────────────────────────────────┤
	│      schema           │   type: object, properties: propertyTypes, required, x-kcl-type               │
	├───────────────────────┼───────────────────────────────────────────────────────────────────────────────┤
	│    nested schema      │   type: object, ref: jsonRefPath                                              │
	└───────────────────────┴───────────────────────────────────────────────────────────────────────────────┘
*/
type KclOpenAPIType struct {
	Type                 SwaggerTypeName            `json:"type,omitempty"`                 // object, string, array, integer, number, bool
	Format               TypeFormat                 `json:"format,omitempty"`               // type format
	Default              string                     `json:"default,omitempty"`              // default value
	Enum                 []string                   `json:"enum,omitempty"`                 // enum values
	ReadOnly             bool                       `json:"readOnly,omitempty"`             // readonly
	Description          string                     `json:"description,omitempty"`          // description
	Properties           map[string]*KclOpenAPIType `json:"properties,omitempty"`           // schema properties
	Required             []string                   `json:"required,omitempty"`             // list of required schema property names
	Items                *KclOpenAPIType            `json:"items,omitempty"`                // list item type
	AdditionalProperties *KclOpenAPIType            `json:"additionalProperties,omitempty"` // dict value type
	Examples             map[string]KclExample      `json:"examples,omitempty"`             // examples
	ExternalDocs         string                     `json:"externalDocs,omitempty"`         // externalDocs
	Ref                  string                     `json:"ref,omitempty"`                  // reference to schema path
	BaseSchema           *KclOpenAPIType            `json:"baseSchema,omitempty"`
	ReferencedBy         []string                   `json:"referencedBy,omitempty"` // schemas referncing this schema
	*KclExtensions                                  // x-kcl- extensions
}

// SwaggerTypeName defines possible values of "type" field in Swagger v2.0 spec
type SwaggerTypeName string

const (
	Object  SwaggerTypeName = "object"
	String  SwaggerTypeName = "string"
	Array   SwaggerTypeName = "array"
	Integer SwaggerTypeName = "integer"
	Number  SwaggerTypeName = "number"
	Bool    SwaggerTypeName = "bool"
)

const (
	// oaiV2Ref and oaiV3Ref are the locations of the schemas in a Swagger v2.0
	// and an OpenAPI v3.0 document. A JSON Schema document uses the former.
	oaiV2Ref = "#/definitions/"
	oaiV3Ref = "#/components/schemas/"

	oaiV3Version     = "3.0.3"
	jsonSchemaDraft7 = "http://json-schema.org/draft-07/schema#"
)

// TypeFormat defines possible values of "format" field in Swagger v2.0 spec
type TypeFormat string

const (
	Int64            TypeFormat = "int64"
	Float            TypeFormat = "float"
	NumberMultiplier TypeFormat = "units.NumberMultiplier"
)

// KclExample defines the example code snippet of the schema
type KclExample struct {
	Summary     string `json:"summary,omitempty"`
	Description string `json:"description,omitempty"`
	Value       string `json:"value,omitempty"`
}

// KclExtensions defines all the KCL specific extensions patched to OpenAPI
type KclExtensions struct {
	XKclModelType        *XKclModelType    `json:"x-kcl-type,omitempty"`
	XKclDecorators       XKclDecorators    `json:"x-kcl-decorators,omitempty"`
	XKclUnionTypes       []*KclOpenAPIType `json:"x-kcl-union-types,omitempty"`
	XKclFunctionType     *XKclFunctionType `json:"x-kcl-func-type,omitempty"`
	XKclDictKeyType      *KclOpenAPIType   `json:"x-kcl-dict-key-type,omitempty"`      // dict key type
	XKclIsIndexSignature bool              `json:"x-kcl-is-index-signature,omitempty"` // true if this is a schema index signature
}

// XKclModelType defines the `x-kcl-type` extension
type XKclModelType struct {
	Type   string              `json:"type,omitempty"`   // schema short name
	Import *KclModelImportInfo `json:"import,omitempty"` // import information
}

type XKclFunctionType struct {
	Params   []*KclOpenAPIType `json:"params,omitempty"`
	ReturnTy *KclOpenAPIType   `json:"return_ty,omitempty"`
}

// KclModelImportInfo defines how to import the current type
type KclModelImportInfo struct {
	Package string `json:"package,omitempty"` // import package path
	Alias   string `json:"alias,omitempty"`   // import alias
}

// XKclDecorators defines the `x-kcl-decorators` extension
type XKclDecorators []*XKclDecorator

// XKclDecorator definition
type XKclDecorator struct {
	Name      string            `json:"name,omitempty"`
	Arguments []string          `json:"arguments,omitempty"`
	Keywords  map[string]string `json:"keywords,omitempty"`
}

// deprecatedDecorator is the name of the KCL decorator that deprecates a
// schema or a schema attribute.
const deprecatedDecorator = "deprecated"

// KclDeprecation holds the arguments of the @deprecated decorator of a schema
// or a schema attribute.
type KclDeprecation struct {
	Version string // the version since which it is deprecated
	Reason  string // why it is deprecated, e.g. what to use instead
}

// GetKclTypeName get the string representation of a KclOpenAPIType
func (tpe *KclOpenAPIType) GetKclTypeName(omitAny bool, addLink bool, escapeHtml bool) string {
	// Handle function type first
	if tpe.KclExtensions != nil && tpe.KclExtensions.XKclFunctionType != nil {
		fn := tpe.KclExtensions.XKclFunctionType
		params := make([]string, len(fn.Params))
		for i, param := range fn.Params {
			params[i] = param.GetKclTypeName(true, addLink, escapeHtml)
		}
		returnTy := fn.ReturnTy.GetKclTypeName(true, addLink, escapeHtml)
		// Format: (param1, param2) -> returnType
		return fmt.Sprintf("(%s) -> %s", strings.Join(params, ", "), returnTy)
	}

	if tpe.Ref != "" {
		schemaId := Ref2SchemaId(tpe.Ref)
		schemaName := schemaId[strings.LastIndex(schemaId, ".")+1:]
		if addLink {
			return fmt.Sprintf("[%s](#%s)", schemaName, strings.ToLower(schemaName))
		} else {
			return schemaName
		}
	}

	// Handle schema type (object with XKclModelType but no Ref)
	// This happens for inline schema definitions in index signatures
	if tpe.Type == Object && tpe.KclExtensions != nil && tpe.KclExtensions.XKclModelType != nil && tpe.KclExtensions.XKclModelType.Type != "" {
		schemaName := tpe.KclExtensions.XKclModelType.Type
		// Only add link if it's a top-level schema (not inline)
		if addLink && tpe.Properties != nil && len(tpe.Properties) > 0 {
			return fmt.Sprintf("[%s](#%s)", schemaName, strings.ToLower(schemaName))
		}
		return schemaName
	}
	switch tpe.Type {
	case String:
		if tpe.ReadOnly {
			return tpe.Default
		}
		return typStr
	case Integer:
		if tpe.Format == Int64 {
			if tpe.ReadOnly {
				return tpe.Default
			}
			return typInt
		}
		if tpe.Format == NumberMultiplier {
			if tpe.ReadOnly {
				return tpe.Default
			}
			return string(NumberMultiplier)
		}
		panic(fmt.Errorf("unexpected KCL OpenAPI type and format: %s(%s)", tpe.Type, tpe.Format))
	case Number:
		if tpe.Format == Float {
			if tpe.ReadOnly {
				return tpe.Default
			}
			return typFloat
		}
		panic(fmt.Errorf("unexpected KCL OpenAPI type and format: %s(%s)", tpe.Type, tpe.Format))
	case Bool:
		if tpe.ReadOnly {
			return tpe.Default
		}
		return typBool
	case Array:
		return fmt.Sprintf("[%s]", tpe.Items.GetKclTypeName(true, addLink, escapeHtml))
	case Object:
		// Check for index signature (AdditionalProperties with key type)
		if tpe.AdditionalProperties != nil && tpe.KclExtensions.XKclDictKeyType != nil && tpe.KclExtensions.XKclIsIndexSignature {
			// Index signature type: [key]: value
			keyTy := tpe.KclExtensions.XKclDictKeyType.GetKclTypeName(true, addLink, escapeHtml)
			valueTy := tpe.AdditionalProperties.GetKclTypeName(true, addLink, escapeHtml)
			return fmt.Sprintf("[%s]: %s", keyTy, valueTy)
		}
		// Regular dict type
		if tpe.AdditionalProperties != nil {
			if tpe.KclExtensions.XKclDictKeyType.isAnyType() && tpe.AdditionalProperties.isAnyType() {
				return "{}"
			}
			return fmt.Sprintf("{%s:%s}", tpe.KclExtensions.XKclDictKeyType.GetKclTypeName(true, addLink, escapeHtml), tpe.AdditionalProperties.GetKclTypeName(true, addLink, escapeHtml))
		}
		if tpe.KclExtensions != nil && len(tpe.KclExtensions.XKclUnionTypes) > 0 {
			// union type
			tpes := make([]string, len(tpe.KclExtensions.XKclUnionTypes))
			for i, unionType := range tpe.KclExtensions.XKclUnionTypes {
				tpes[i] = unionType.GetKclTypeName(true, addLink, escapeHtml)
			}
			// Always escape the union separator so a type such as
			// "Port | int" stays in one Markdown table cell, with or
			// without --escape-html. The escapeHtml flag is kept for
			// API compatibility.
			return strings.Join(tpes, " \\| ")
		}
		if tpe.isAnyType() {
			if omitAny {
				return ""
			} else {
				return "any"
			}
		}
	default:
		panic(fmt.Errorf("unexpected KCL OpenAPI type: %s", tpe.Type))
	}
	return string(tpe.Type)
}

// isAnyType checks if a KclOpenAPIType is any type
func (tpe *KclOpenAPIType) isAnyType() bool {
	return tpe.Type == Object && tpe.Properties == nil && tpe.AdditionalProperties == nil && tpe.Ref == "" && (tpe.KclExtensions == nil || tpe.KclExtensions.XKclUnionTypes == nil)
}

// GetDeprecation returns the version and the reason of the @deprecated
// decorator of a schema or a schema attribute, or nil if it isn't
// deprecated. Like the KCL runtime, it only reads the version and reason
// keyword arguments of the decorator.
func (tpe *KclOpenAPIType) GetDeprecation() *KclDeprecation {
	if tpe == nil || tpe.KclExtensions == nil {
		return nil
	}
	for _, d := range tpe.XKclDecorators {
		if d != nil && d.Name == deprecatedDecorator {
			return &KclDeprecation{
				Version: kclStringValue(d.Keywords["version"]),
				Reason:  kclStringValue(d.Keywords["reason"]),
			}
		}
	}
	return nil
}

// IsDeprecated returns true if a schema or a schema attribute is decorated
// with @deprecated.
func (tpe *KclOpenAPIType) IsDeprecated() bool {
	return tpe.GetDeprecation() != nil
}

func (tpe *KclOpenAPIType) GetSchemaPkgDir(base string) string {
	return GetPkgDir(base, tpe.KclExtensions.XKclModelType.Import.Package)
}

func (tpe *KclOpenAPIType) GetExtensionsMapping() map[string]any {
	m := make(map[string]any)
	if tpe.KclExtensions != nil {
		if tpe.XKclModelType != nil {
			m[ExtensionKclType] = tpe.XKclModelType
		}
		if tpe.XKclDecorators != nil {
			m[ExtensionKclDecorators] = tpe.XKclDecorators
		}
		if tpe.XKclUnionTypes != nil {
			m[ExtensionKclUnionTypes] = tpe.XKclUnionTypes
		}
		if tpe.XKclDictKeyType != nil {
			m[ExtensionKclDictKeyType] = tpe.XKclDictKeyType
		}
		if tpe.XKclIsIndexSignature {
			m[ExtensionKclIsIndexSignature] = tpe.XKclIsIndexSignature
		}
	}
	return m
}

// GetAnyEnum returns the JSON values of the enum, e.g. the string TCP for the
// KCL literal "TCP". It returns nil if the enum is empty or if one of the
// literals has no JSON value.
func (tpe *KclOpenAPIType) GetAnyEnum() []any {
	var e []any
	for _, v := range tpe.Enum {
		var value any
		var ok bool
		if tpe.Type == String {
			// The text of a string literal type isn't interpolated.
			value, ok = unquoteKclLiteral(v)
		} else {
			value, ok = kclLiteralValue(v)
		}
		if !ok {
			return nil
		}
		e = append(e, value)
	}
	return e
}

// jsonTypes returns the JSON Schema types of the values of the KCL type, or
// nil if the type itself doesn't limit them: any accepts every value, the
// values of a union type are limited by its member types, and a function has
// no JSON value.
func (tpe *KclOpenAPIType) jsonTypes() *openapi3.Types {
	switch {
	case tpe.Ref != "":
		return &openapi3.Types{openapi3.TypeObject}
	case tpe.Type == Bool:
		return &openapi3.Types{openapi3.TypeBoolean}
	case tpe.Format == NumberMultiplier:
		// The value of e.g. 100m is 0.1.
		return &openapi3.Types{openapi3.TypeNumber}
	case tpe.isAnyType(), tpe.KclExtensions != nil && len(tpe.XKclUnionTypes) > 0:
		return nil
	default:
		return &openapi3.Types{string(tpe.Type)}
	}
}

func GetPkgDir(base string, pkgName string) string {
	return filepath.Join(append([]string{base}, strings.Split(pkgName, ".")...)...)
}

// GetKclOpenAPIType converts the kcl.KclType(the representation of Type in KCL API) to KclOpenAPIType(the representation of Type in KCL Open API)
func GetKclOpenAPIType(pkgPath string, from *kcl.KclType, nested bool) *KclOpenAPIType {
	var baseSchema *KclOpenAPIType

	if nested && from.BaseSchema != nil {
		baseSchema = GetKclOpenAPIType(pkgPath, from.BaseSchema, true)
		baseSchema.ReferencedBy = append(baseSchema.ReferencedBy, SchemaId(pkgPath, from))
	}

	t := KclOpenAPIType{
		Description: from.Description,
		Default:     from.Default,
		BaseSchema:  baseSchema,
	}

	// Get decorators
	decorators := from.GetDecorators()
	if len(decorators) > 0 {
		t.KclExtensions = &KclExtensions{
			XKclDecorators: make(XKclDecorators, 0),
		}
	}
	for _, d := range decorators {
		t.KclExtensions.XKclDecorators = append(t.KclExtensions.XKclDecorators, &XKclDecorator{
			Name:      d.Name,
			Arguments: d.Arguments,
			Keywords:  d.Keywords,
		})
	}
	switch from.Type {
	case typInt:
		t.Type = Integer
		t.Format = Int64
		return &t
	case typFloat:
		t.Type = Number
		t.Format = Float
		return &t
	case typBool:
		t.Type = Bool
		return &t
	case typStr:
		t.Type = String
		return &t
	case typAny:
		t.Type = Object
		return &t
	case typNumberMultiplier:
		t.Type = Integer
		t.Format = NumberMultiplier
		return &t
	case typList:
		t.Type = Array
		t.Items = GetKclOpenAPIType(pkgPath, from.Item, true)
		return &t
	case typDict:
		t.Type = Object
		t.AdditionalProperties = GetKclOpenAPIType(pkgPath, from.Item, true)
		ty := GetKclOpenAPIType(pkgPath, from.Key, true)
		if t.KclExtensions == nil {
			t.KclExtensions = &KclExtensions{
				XKclDictKeyType: ty,
			}
		} else {
			t.KclExtensions.XKclDictKeyType = ty
		}
		return &t
	case typSchema:
		id := SchemaId(pkgPath, from)
		if nested {
			// for nested type reference, just return the ref object
			t.Ref = SchemaId2Ref(id)
			return &t
		}
		// resolve schema type
		t.Type = Object
		// Prefer the per-attribute doc (from.Description, populated from the
		// `Attributes` section in KCL) when available, falling back to the
		// nested schema's own docstring. Previously this always used
		// from.SchemaDoc, which silently dropped any description authors had
		// written for schema-typed properties. Fixes kcl-lang/kcl-go#518.
		if from.Description != "" {
			t.Description = from.Description
		} else {
			t.Description = from.SchemaDoc
		}
		t.Properties = make(map[string]*KclOpenAPIType, len(from.Properties))
		for name, fromProp := range from.Properties {
			t.Properties[name] = GetKclOpenAPIType(pkgPath, fromProp, true)
		}
		t.Required = from.Required
		packageName := PackageName(pkgPath, from)
		ty := &XKclModelType{
			Import: &KclModelImportInfo{
				Package: packageName,
				Alias:   filepath.Base(from.Filename),
			},
			Type: from.SchemaName,
		}
		if t.KclExtensions == nil {
			t.KclExtensions = &KclExtensions{
				XKclModelType: ty,
			}
		} else {
			t.KclExtensions.XKclModelType = ty
		}
		t.Examples = make(map[string]KclExample, len(from.GetExamples()))
		for name, example := range from.GetExamples() {
			t.Examples[name] = KclExample{
				Summary:     example.Summary,
				Description: example.Description,
				Value:       example.Value,
			}
		}
		if from.IndexSignature != nil {
			t.AdditionalProperties = GetKclOpenAPIType(pkgPath, from.IndexSignature.Val, nested)
			keyTy := GetKclOpenAPIType(pkgPath, from.IndexSignature.Key, true)
			if t.KclExtensions == nil {
				t.KclExtensions = &KclExtensions{
					XKclModelType:        ty,
					XKclDictKeyType:      keyTy,
					XKclIsIndexSignature: true,
				}
			} else {
				t.KclExtensions.XKclDictKeyType = keyTy
				t.KclExtensions.XKclIsIndexSignature = true
			}
		}
		// todo externalDocs(see also)
		return &t
	case typUnion:
		t.Type = Object
		tps := make([]*KclOpenAPIType, len(from.UnionTypes))
		for i, unionType := range from.UnionTypes {
			tps[i] = GetKclOpenAPIType(pkgPath, unionType, true)
		}
		if t.KclExtensions == nil {
			t.KclExtensions = &KclExtensions{
				XKclUnionTypes: tps,
			}
		} else {
			t.KclExtensions.XKclUnionTypes = tps
		}
		return &t
	case typFunction:
		t.Type = Object
		paramsTypes := make([]*KclOpenAPIType, len(from.Function.Params))
		for i, param := range from.Function.Params {
			paramsTypes[i] = GetKclOpenAPIType(pkgPath, param.Ty, true)
		}
		returnTy := GetKclOpenAPIType(pkgPath, from.Function.ReturnTy, true)
		if t.KclExtensions == nil {
			t.KclExtensions = &KclExtensions{
				XKclFunctionType: &XKclFunctionType{
					Params:   paramsTypes,
					ReturnTy: returnTy,
				},
			}
		} else {
			t.KclExtensions.XKclFunctionType = &XKclFunctionType{
				Params:   paramsTypes,
				ReturnTy: returnTy,
			}
		}
		return &t
	default:
		if isLit, basicType, litValue := IsLitType(from); isLit {
			t.ReadOnly = true
			t.Enum = []string{litValue}
			t.Default = litValue
			switch basicType {
			case typBool:
				t.Type = Bool
				return &t
			case typInt:
				t.Type = Integer
				t.Format = Int64
				return &t
			case typFloat:
				t.Type = Number
				t.Format = Float
				return &t
			case typStr:
				t.Type = String
				return &t
			case typNumberMultiplier:
				t.Type = Integer
				t.Format = NumberMultiplier
			default:
				panic(fmt.Errorf("unexpected lit type: %s", from.Type))
			}
			return &t
		}
		panic(fmt.Errorf("unexpected KCL type: %s", from.Type))
	}
}

// PackageName resolves the package name from the PkgPath and the PkgRoot of the type
func PackageName(pkgPath string, t *kcl.KclType) string {
	// pkgPath is the relative path to the package root path
	// t.PkgPath is the "." joined path from the package root

	// use the resolved pkgPath instead of t.PkgPath if t.PkgPath is __main__
	if t.PkgPath == "__main__" {
		// should be resolved by pkgPath
		if pkgPath == "." {
			return ""
		} else {
			return strings.Join(strings.Split(pkgPath, string(os.PathSeparator)), ".")
		}
	}

	// use resolved t.PkgPath if t.PkgPath is not __main__
	pkgs := strings.Split(t.PkgPath, ".")
	last := pkgs[len(pkgs)-1]
	if filepath.Base(filepath.Dir(t.Filename)) == last {
		return t.PkgPath
	} else {
		return strings.Join(pkgs[:len(pkgs)-1], ".")
	}
}

func SchemaId(pkgPath string, t *kcl.KclType) string {
	pkgName := PackageName(pkgPath, t)
	if pkgName == "" {
		return t.SchemaName
	}
	return fmt.Sprintf("%s.%s", pkgName, t.SchemaName)
}

func SchemaId2Ref(id string) string {
	return fmt.Sprintf("%s%s", oaiV2Ref, id)
}

func Ref2SchemaId(ref string) string {
	return strings.TrimPrefix(ref, oaiV2Ref)
}
