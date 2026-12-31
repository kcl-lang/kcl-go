package gen

import (
	"bytes"
	_ "embed"
	"fmt"
	htmlTmpl "html/template"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"text/template"
)

//go:embed templates/doc/schemaDoc.gotmpl
var schemaDocTmpl string

//go:embed templates/doc/packageDoc.gotmpl
var packageDocTmpl string

//go:embed templates/doc/schemaListDoc.gotmpl
var schemaListDocTmpl string

const (
	schemaDocTmplFile     = "schemaDoc.gotmpl"
	packageDocTmplFile    = "packageDoc.gotmpl"
	schemaListDocTmplFile = "schemaListDoc.gotmpl"
)

// GenContext defines the context during the generation
type GenContext struct {
	// PackagePath is the package path to the package or module to generate docs for
	PackagePath string
	// Format is the doc format to output
	Format Format
	// Target is the target directory to output the docs
	Target string
	// IgnoreDeprecated leaves the schemas and the schema attributes decorated
	// with @deprecated out of the documentation. A deprecated schema is still
	// documented if an attribute that isn't deprecated uses it.
	IgnoreDeprecated bool
	// EscapeHtml defines whether to escape html symbols when the output format is markdown
	EscapeHtml bool
	// SchemaDocTmpl defines the content of the schemaDoc template
	SchemaDocTmpl string
	// PackageDocTmpl defines the content of the packageDoc template
	PackageDocTmpl string
	// SchemaListDocTmpl defines the content of the schemaListDoc template
	SchemaListDocTmpl string
	// Template is the doc render template
	Template *template.Template
	// IncludePaths is an optional list of directory paths (absolute or relative
	// to Path) used to limit generation to a subset of the module. When empty,
	// the entire module is generated. Each path is matched against the dotted
	// package name on each schema's KclExtensions.XKclModelType.Import.Package
	// field, plus any transitively referenced schemas.
	IncludePaths []string
}

// GenOpts is the user interface defines the doc generate options
type GenOpts struct {
	// Path is the path to the directory or file to generate docs for
	Path string
	// Format is the doc format to output
	Format string
	// Target is the target directory to output the docs
	Target string
	// IgnoreDeprecated leaves the schemas and the schema attributes decorated
	// with @deprecated out of the documentation. A deprecated schema is still
	// documented if an attribute that isn't deprecated uses it.
	IgnoreDeprecated bool
	// EscapeHtml defines whether to escape html symbols when the output format is markdown
	EscapeHtml bool
	// TemplateDir defines the relative path from the package root to the template directory
	TemplateDir string
	// IncludePaths is an optional list of directory paths (absolute or
	// relative to Path) used to limit generation to a subset of the module.
	// When empty, the entire module is generated. Each path is matched
	// against the dotted package name on each schema's
	// KclExtensions.XKclModelType.Import.Package field, plus any transitively
	// referenced schemas.
	IncludePaths []string
}

type Format string

const (
	Html       Format = "html"
	Markdown   Format = "md"
	OpenAPI    Format = "openapi"
	JsonSchema Format = "json-schema"
)

// KclPackage contains package information of package metadata(such as name, version, description, ...) and exported models(such as schemas)
type KclPackage struct {
	Name              string `json:"name,omitempty"`        // kcl package name
	Version           string `json:"version,omitempty"`     // kcl package version
	Description       string `json:"description,omitempty"` // summary of the kcl package
	schemaMapping     map[string]*KclOpenAPIType
	subPackageMapping map[string]*KclPackage
	SchemaList        []*KclOpenAPIType `json:"schemaList,omitempty"`     // the schema list sorted by name in the KCL package
	SubPackageList    []*KclPackage     `json:"subPackageList,omitempty"` // the sub package list sorted by name in the KCL package
}

// RenderSwaggerV2 renders swagger v2 definitions to generated documents.
func (g *GenContext) RenderSwaggerV2(spec *SwaggerV2Spec) error {
	return g.render(spec)
}

func (g *GenContext) render(spec *SwaggerV2Spec) error {
	if g.IgnoreDeprecated {
		spec = filterDeprecatedSchemas(spec)
	}
	// make directory
	err := os.MkdirAll(g.Target, 0755)
	if err != nil {
		return fmt.Errorf("failed to create docs/ directory under the target directory: %s", err)
	}
	// render the package
	err = g.renderPackage(spec, g.Target)
	if err != nil {
		return err
	}
	return nil
}

// toKclPackage extracts a kcl package and sub packages, schemas from a SwaggerV2 spec
func (spec SwaggerV2Spec) toKclPackage() *KclPackage {
	rootPkg := &KclPackage{
		Name:        spec.Info.Title,
		Version:     spec.Info.Version,
		Description: spec.Info.Description,
	}

	for schemaName, schema := range spec.Definitions {
		pkgName := schema.KclExtensions.XKclModelType.Import.Package
		if pkgName == "" {
			addOrCreateSchema(rootPkg, schemaName, schema)
			continue
		}
		parentPkg := rootPkg
		subs := strings.Split(pkgName, ".")
		for _, sub := range subs {
			if parentPkg.subPackageMapping == nil {
				parentPkg.subPackageMapping = map[string]*KclPackage{}
			}
			if _, ok := parentPkg.subPackageMapping[sub]; !ok {
				parentPkg.subPackageMapping[sub] = &KclPackage{
					Name: sub,
				}
			}
			parentPkg = parentPkg.subPackageMapping[sub]
		}

		addOrCreateSchema(parentPkg, schemaName, schema)
	}
	return rootPkg
}

func (pkg *KclPackage) sortSchemasAndPkgs() {
	pkg.SubPackageList = sortMapToSlice(pkg.subPackageMapping)
	pkg.SchemaList = sortMapToSlice(pkg.schemaMapping)
	for _, sub := range pkg.SubPackageList {
		sub.sortSchemasAndPkgs()
	}
}

func sortMapToSlice[T any](mapping map[string]T) []T {
	keys := make([]string, 0, len(mapping))
	for k := range mapping {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	sorted := make([]T, 0, len(mapping))
	for _, k := range keys {
		sorted = append(sorted, mapping[k])
	}
	return sorted
}

func addOrCreateSchema(pkg *KclPackage, schemaName string, schema *KclOpenAPIType) {
	if pkg.schemaMapping == nil {
		pkg.schemaMapping = map[string]*KclOpenAPIType{schemaName: schema}
	} else {
		if existingSchema, ok := pkg.schemaMapping[schemaName]; ok {
			*existingSchema = *schema
		} else {
			pkg.schemaMapping[schemaName] = schema
		}
	}
}

func (pkg *KclPackage) populateReferencedBy() {
	for _, schema := range pkg.SchemaList {
		for _, otherSchema := range pkg.SchemaList {
			if schema == otherSchema {
				continue
			}
			if otherSchema.referencesSchema(schema) {
				schema.ReferencedBy = append(schema.ReferencedBy, otherSchema.Description)
			}
		}
	}
}

// Function to check if one schema references another
func (schema *KclOpenAPIType) referencesSchema(targetSchema *KclOpenAPIType) bool {
	if schema.Properties == nil || targetSchema.Properties == nil {
		return false
	}

	for _, property := range schema.Properties {
		if property == targetSchema {
			return true
		}
	}
	return false
}

func funcMap() template.FuncMap {
	return template.FuncMap{
		"containsString": func(list []string, elem string) bool {
			for _, s := range list {
				if s == elem {
					return true
				}
			}
			return false
		},
		"kclType": func(tpe KclOpenAPIType, escapeHtml bool) string {
			return tpe.GetKclTypeName(false, true, escapeHtml)
		},
		"fullTypeName": func(tpe KclOpenAPIType) string {
			if tpe.KclExtensions.XKclModelType.Import.Package != "" {
				return fmt.Sprintf("%s.%s", tpe.KclExtensions.XKclModelType.Import.Package, tpe.KclExtensions.XKclModelType.Type)
			}
			return tpe.KclExtensions.XKclModelType.Type
		},
		"escapeHtml": func(original string, escapeHtml bool) string {
			// escape html symbols if needed
			if escapeHtml {
				original = htmlTmpl.HTMLEscapeString(original)
			}
			original = strings.Replace(original, "|", "\\|", -1)
			original = strings.Replace(original, "\n", "<br />", -1)
			original = strings.Replace(original, "&#34;", "\"", -1)
			return original
		},
		"arr": func(els ...any) []any {
			return els
		},
		"sourcePath": func(tpe KclOpenAPIType) string {
			// todo: let users specify the source code base path
			return filepath.Join(tpe.GetSchemaPkgDir(""), tpe.KclExtensions.XKclModelType.Import.Alias)
		},
		"indexContent": func(pkg *KclPackage) string {
			return pkg.getIndexContent(0, "  ")
		},
	}
}

func (pkg *KclPackage) getPackageIndexContent(level int, indentation string) string {
	return fmt.Sprintf(`%s- %s
%s`, strings.Repeat(indentation, level), pkg.Name, pkg.getIndexContent(level+1, indentation))
}

func (tpe *KclOpenAPIType) getSchemaIndexContent(level int, indentation string) string {
	return fmt.Sprintf(`%s- [%s](#%s)
`, strings.Repeat(indentation, level), tpe.KclExtensions.XKclModelType.Type, strings.ToLower(tpe.KclExtensions.XKclModelType.Type))
}

func (pkg *KclPackage) getIndexContent(level int, indentation string) string {
	var content string
	if len(pkg.SchemaList) > 0 {
		for _, sch := range pkg.SchemaList {
			content += sch.getSchemaIndexContent(level, indentation)
		}
	}
	if len(pkg.SubPackageList) > 0 {
		for _, pkg := range pkg.SubPackageList {
			content += pkg.getPackageIndexContent(level, indentation)
		}
	}
	return content
}

func (g *GenContext) renderPackage(spec *SwaggerV2Spec, parentDir string) error {
	// extract kcl package from swaggerV2 spec
	pkg := spec.toKclPackage()
	// sort schemas and subpackages by their names
	pkg.sortSchemasAndPkgs()
	pkgName := pkg.Name
	if pkg.Name == "" {
		pkgName = "main"
	}
	fmt.Printf("generating doc for package %s\n", pkgName)
	// Populate "referencedBy" field on schemas
	pkg.populateReferencedBy()
	// --- format ---
	switch strings.ToLower(string(g.Format)) {
	case string(Markdown):
		docFileName := fmt.Sprintf("%s.%s", pkgName, g.Format)

		// Escape pipe symbols in all string fields of the package before templating
		escapedPkg := DeepEscapePipesInPackage(pkg)

		var buf bytes.Buffer
		err := g.Template.ExecuteTemplate(&buf, "packageDoc", struct {
			EscapeHtml bool
			Data       *KclPackage
		}{
			EscapeHtml: g.EscapeHtml,
			Data:       escapedPkg,
		})
		if err != nil {
			return fmt.Errorf("failed to render package %s with template, err: %s", pkg.Name, err)
		}
		// write content to file
		err = os.WriteFile(filepath.Join(parentDir, docFileName), buf.Bytes(), 0644)
		if err != nil {
			return fmt.Errorf("failed to write file %s in %s: %v", docFileName, parentDir, err)
		}
	case string(Html):
		var mdBuf bytes.Buffer
		// Always escape HTML in descriptions so tags such as <host> are
		// shown as text and a script in a description cannot run. The
		// --escape-html flag still controls Markdown output only.
		err := g.Template.ExecuteTemplate(&mdBuf, "packageDoc", struct {
			EscapeHtml bool
			Data       *KclPackage
		}{
			EscapeHtml: true,
			Data:       pkg,
		})
		if err != nil {
			return fmt.Errorf("failed to render package %s with template, err: %s", pkg.Name, err)
		}
		htmlBody, err := convertMarkdownDocToHTML(mdBuf.Bytes())
		if err != nil {
			return fmt.Errorf("failed to convert package %s to HTML: %s", pkg.Name, err)
		}
		docFileName := fmt.Sprintf("%s.%s", pkgName, g.Format)
		// write content to file
		err = os.WriteFile(filepath.Join(parentDir, docFileName), wrapHTMLDocument(pkgName, htmlBody), 0644)
		if err != nil {
			return fmt.Errorf("failed to write file %s in %s: %v", docFileName, parentDir, err)
		}
	case string(OpenAPI):
		docFileName := fmt.Sprintf("%s.%s", pkgName, "json")
		spec := SwaggerV2ToOpenAPIV3Spec(spec)
		json, err := spec.MarshalJSON()
		if err != nil {
			return err
		}
		// write content to file
		err = os.WriteFile(filepath.Join(parentDir, docFileName), json, 0644)
		if err != nil {
			return fmt.Errorf("failed to write file %s in %s: %v", docFileName, parentDir, err)
		}
	case string(JsonSchema):
		// Emit one <Schema>.schema.json per top-level schema. We deliberately
		// skip the OpenAPI 3.0 envelope (paths/components) and write raw JSON
		// Schema documents so the output is consumable by JsonSchema tooling.
		// Each document holds the definitions of the schemas it refers to.
		// Schemas are walked in stable (sorted) order to keep the file set
		// reproducible across runs.
		names := make([]string, 0, len(spec.Definitions))
		for name := range spec.Definitions {
			names = append(names, name)
		}
		sort.Strings(names)
		for _, name := range names {
			schema, err := SwaggerV2ToJsonSchema(spec, name)
			if err != nil {
				return err
			}
			data, err := schema.MarshalJSON()
			if err != nil {
				return fmt.Errorf("failed to marshal JSON Schema for %s: %s", name, err)
			}
			fileName := fmt.Sprintf("%s.schema.json", name)
			if err := os.WriteFile(filepath.Join(parentDir, fileName), data, 0644); err != nil {
				return fmt.Errorf("failed to write file %s in %s: %v", fileName, parentDir, err)
			}
		}
	default:
		return fmt.Errorf("invalid generate format. Allow values: %s", []Format{Markdown, Html, OpenAPI, JsonSchema})
	}
	return nil
}

func (opts *GenOpts) ValidateComplete() (*GenContext, error) {
	g := &GenContext{}
	// --- format ---
	switch strings.ToLower(opts.Format) {
	case string(Markdown):
		g.Format = Markdown
	case string(Html):
		g.Format = Html
	case string(OpenAPI):
		g.Format = OpenAPI
	case string(JsonSchema):
		g.Format = JsonSchema
	default:
		return nil, fmt.Errorf("invalid generate format. Allow values: %s", []Format{Markdown, Html, OpenAPI, JsonSchema})
	}

	// --- package path ---
	absPath, err := filepath.Abs(opts.Path)
	if err != nil {
		return nil, fmt.Errorf("invalid file path(%s) to generate document from, can not get the absolute path: %s", opts.Path, err)
	}
	_, err = os.Stat(absPath)
	if err != nil {
		return nil, fmt.Errorf("invalid file path(%s) to generate document from, path not exists: %s", opts.Path, err)
	}
	g.PackagePath = absPath

	// --- include paths (post-filter on the rendered spec) ---
	g.IncludePaths = append([]string(nil), opts.IncludePaths...)
	for _, p := range g.IncludePaths {
		var resolved string
		if filepath.IsAbs(p) {
			resolved = p
		} else {
			resolved = filepath.Join(g.PackagePath, p)
		}
		if _, err := os.Stat(resolved); err != nil {
			return nil, fmt.Errorf("invalid include path %q (resolved to %s): %s", p, resolved, err)
		}
	}

	// --- template directory ---
	g.SchemaDocTmpl = schemaDocTmpl
	g.PackageDocTmpl = packageDocTmpl
	g.SchemaListDocTmpl = schemaListDocTmpl
	if opts.TemplateDir != "" {
		tmplAbsPath := filepath.Join(g.PackagePath, opts.TemplateDir)
		templatesDirInfo, err := os.Stat(tmplAbsPath)
		if err != nil {
			return nil, fmt.Errorf("invalid template directory path: %s. error: %s", opts.TemplateDir, err.Error())
		}
		if !templatesDirInfo.IsDir() {
			return nil, fmt.Errorf("template path is not a directory: %s", opts.TemplateDir)
		}
		err = filepath.Walk(tmplAbsPath, func(path string, info os.FileInfo, _ error) error {
			if info.IsDir() {
				// skip directories
				return nil
			}
			rel, err := filepath.Rel(tmplAbsPath, path)
			if err != nil {
				return err
			}
			switch rel {
			case schemaDocTmplFile:
				// use custom schema Doc Template file
				content, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				g.SchemaDocTmpl = string(content)
				return nil
			case packageDocTmplFile:
				// use custom package Doc Template file
				content, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				g.PackageDocTmpl = string(content)
				return nil
			case schemaListDocTmplFile:
				// use custom schema list Doc Template file
				content, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				g.SchemaListDocTmpl = string(content)
				return nil
			default:
				return fmt.Errorf("unexpected template file: %s", path)
			}
		})
		if err != nil {
			return nil, err
		}
	}
	// parse template
	g.Template = template.New("").Funcs(funcMap())
	_, err = g.Template.Parse(g.SchemaDocTmpl)
	if err != nil {
		return nil, err
	}
	_, err = g.Template.Parse(g.PackageDocTmpl)
	if err != nil {
		return nil, err
	}
	_, err = g.Template.Parse(g.SchemaListDocTmpl)
	if err != nil {
		return nil, err
	}

	// --- target ---
	if opts.Target == "" {
		// complete target output directory
		cwd, err := os.Getwd()
		if err != nil {
			return nil, fmt.Errorf("failed to get default target directory: %s", err)
		}
		g.Target = cwd
	} else {
		// check if the target output directory is a valid directory path
		file, err := os.Stat(opts.Target)
		if err != nil {
			return nil, fmt.Errorf("invalid target directory(%s) to output the doc files, path not exists: %s", opts.Target, err)
		}
		if !file.IsDir() {
			return nil, fmt.Errorf("invalid target directory(%s) to output the doc files: not a directory", opts.Target)
		}
		g.Target = opts.Target
	}
	g.Target = path.Join(g.Target, "docs")
	if _, err := os.Stat(g.Target); err == nil {
		// check and warn if the docs directory already exists
		fmt.Printf("[Warn] path %s exists, all the content will be overwritten\n", g.Target)
		if err := os.RemoveAll(g.Target); err != nil {
			return nil, fmt.Errorf("failed to remove existing content in %s:%s", g.Target, err)
		}
	}
	g.IgnoreDeprecated = opts.IgnoreDeprecated
	g.EscapeHtml = opts.EscapeHtml
	return g, nil
}

// GenDoc generate document files from KCL source files
func (g *GenContext) GenDoc() error {
	spec, err := ExportSwaggerV2Spec(g.PackagePath)
	if err != nil {
		return err
	}
	if len(g.IncludePaths) > 0 {
		spec, err = filterSpecByIncludePaths(spec, g.PackagePath, g.IncludePaths)
		if err != nil {
			return err
		}
	}
	err = g.render(spec)
	if err != nil {
		return fmt.Errorf("render doc failed: %s", err)
	}
	return nil
}
