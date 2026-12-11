package gen

import (
	"encoding/json"
	"io"
	"reflect"
	"sort"
	"strconv"

	"github.com/iancoleman/strcase"
	"kcl-lang.io/kcl-go/pkg/logger"
	"kcl-lang.io/kcl-go/pkg/source"
)

type tfSchema struct {
	FormatVersion   string                      `json:"format_version"`
	ProviderSchemas map[string]tfProviderSchema `json:"provider_schemas"`
}

type tfProviderSchema struct {
	Provider          map[string]any              `json:"provider"`
	ResourceSchemas   map[string]tfResourceSchema `json:"resource_schemas"`
	DataSourceSchemas map[string]any              `json:"data_source_schemas"`
}

type tfResourceSchema struct {
	Version int     `json:"version"`
	Block   tfBlock `json:"block"`
}

type tfBlock struct {
	Attributes      map[string]tfAttribute `json:"attributes"`
	BlockTypes      map[string]tfBlockType `json:"block_types"`
	Description     string                 `json:"description"`
	DescriptionKind string                 `json:"description_kind"`
}

// tfBlockType is a nested block type of a block. In the list and set nesting
// modes, MinItems and MaxItems limit the number of blocks, and 0 means no
// limit. In the single mode, both are 1 if the block is required.
type tfBlockType struct {
	NestingMode string  `json:"nesting_mode"`
	Block       tfBlock `json:"block"`
	MinItems    int     `json:"min_items"`
	MaxItems    int     `json:"max_items"`
}

type tfAttribute struct {
	Type            any           `json:"type"`
	NestedType      *tfNestedType `json:"nested_type"`
	Description     string        `json:"description"`
	DescriptionKind string        `json:"description_kind"`
	Required        bool          `json:"required"`
	Optional        bool          `json:"optional"`
	Computed        bool          `json:"computed"`
}

// tfNestedType is the type of a nested attribute, which providers built on
// the Terraform plugin framework declare instead of a nested block: the value
// of the attribute is an object with the attributes Attributes, or a list, set
// or map of them, depending on NestingMode.
type tfNestedType struct {
	Attributes  map[string]tfAttribute `json:"attributes"`
	NestingMode string                 `json:"nesting_mode"`
}

// The nesting modes of nested blocks and nested attributes. See
// https://developer.hashicorp.com/terraform/cli/commands/providers/schema.
const (
	tfNestingSingle = "single"
	tfNestingGroup  = "group"
	tfNestingList   = "list"
	tfNestingSet    = "set"
	tfNestingMap    = "map"
)

type tfConvertContext struct {
	// resultMap maps the name of every converted schema to the schema.
	resultMap map[string]schema
	// resourceNames holds the names of the schemas of the resources, which
	// the schemas of nested blocks, nested attributes and objects don't take.
	resourceNames map[string]bool
	attrKeyNow    string
}

func (k *kclGenerator) genSchemaFromTerraformSchema(w io.Writer, filename string, src any) error {
	code, err := source.ReadSource(filename, src)
	if err != nil {
		return err
	}
	tfSch := &tfSchema{}
	if err = json.Unmarshal(code, tfSch); err != nil {
		return err
	}

	// convert terraform schema to kcl schema
	ctx := &tfConvertContext{
		resultMap:     make(map[string]schema),
		resourceNames: make(map[string]bool),
	}
	// The providers, resources, attributes and blocks are converted in the
	// order of their names, so that nested schemas whose names clash are
	// numbered in the same way on every run.
	providerKeys := getSortedKeys(tfSch.ProviderSchemas)
	for _, providerKey := range providerKeys {
		for resKey := range tfSch.ProviderSchemas[providerKey].ResourceSchemas {
			ctx.resourceNames[strcase.ToCamel(resKey)] = true
		}
	}
	for _, providerKey := range providerKeys {
		convertSchemaFromTFSchema(ctx, tfSch.ProviderSchemas[providerKey])
	}
	result := make([]schema, 0, len(ctx.resultMap))
	for _, sch := range ctx.resultMap {
		result = append(result, sch)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Name < result[j].Name
	})

	// generate kcl schema code
	kclSch := kclFile{
		Schemas: result,
	}
	return k.genKcl(w, kclSch)
}

// convertSchemaFromTFSchema converts terraform provider schema to kcl schema and save to ctx.resultMap
func convertSchemaFromTFSchema(ctx *tfConvertContext, tfSch tfProviderSchema) {
	for _, resKey := range getSortedKeys(tfSch.ResourceSchemas) {
		sch := convertTFBlock(ctx, strcase.ToCamel(resKey), tfSch.ResourceSchemas[resKey].Block)
		ctx.resultMap[sch.Name] = sch
	}
}

// convertTFBlock converts the attributes and the nested blocks of block to the
// properties of the kcl schema name. The schemas of the nested blocks and of
// the nested attributes are named after their path, e.g. `AwsInstanceTimeouts`
// for the block `timeouts` of the schema `AwsInstance`, and saved to
// ctx.resultMap.
func convertTFBlock(ctx *tfConvertContext, name string, block tfBlock) schema {
	sch := schema{
		Name:        name,
		Description: block.Description,
	}
	for _, attrKey := range getSortedKeys(block.Attributes) {
		attr := block.Attributes[attrKey]
		var typ typeInterface
		var unique bool
		if attr.NestedType != nil {
			nested := tfBlock{
				Attributes:  attr.NestedType.Attributes,
				Description: attr.Description,
			}
			typ, unique = convertTFNestedBlock(ctx, name+strcase.ToCamel(attrKey), attr.NestedType.NestingMode, nested)
		} else {
			ctx.attrKeyNow = attrKey
			typ = tfTypeToKclType(ctx, attr.Type)
			unique = isTFSetType(attr.Type)
		}
		sch.Properties = append(sch.Properties, property{
			Name:        attrKey,
			Description: attr.Description,
			Type:        typ,
			Required:    attr.Required,
		})
		if unique {
			sch.Validations = append(sch.Validations, validation{
				Required: attr.Required,
				Name:     attrKey,
				Unique:   true,
			})
		}
	}
	for _, blockKey := range getSortedKeys(block.BlockTypes) {
		blockType := block.BlockTypes[blockKey]
		// At least one block must be set if min_items is positive, which
		// marks a required block in the single mode too.
		required := blockType.MinItems > 0
		typ, unique := convertTFNestedBlock(ctx, name+strcase.ToCamel(blockKey), blockType.NestingMode, blockType.Block)
		sch.Properties = append(sch.Properties, property{
			Name:        blockKey,
			Description: blockType.Block.Description,
			Type:        typ,
			Required:    required,
		})
		check := validation{
			Required: required,
			Name:     blockKey,
			Unique:   unique,
		}
		if blockType.NestingMode == tfNestingList || blockType.NestingMode == tfNestingSet {
			if blockType.MinItems > 0 {
				check.MinLength = &blockType.MinItems
			}
			if blockType.MaxItems > 0 {
				check.MaxLength = &blockType.MaxItems
			}
		}
		if check.Unique || check.MinLength != nil || check.MaxLength != nil {
			sch.Validations = append(sch.Validations, check)
		}
	}
	sort.Slice(sch.Properties, func(i, j int) bool {
		return sch.Properties[i].Name < sch.Properties[j].Name
	})
	sort.Slice(sch.Validations, func(i, j int) bool {
		return sch.Validations[i].Name < sch.Validations[j].Name
	})
	return sch
}

// convertTFNestedBlock converts a nested block, or the nested type of a nested
// attribute, whose values have the attributes and nested blocks of block, to a
// kcl schema named name. It returns the type of the property that holds the
// values, which depends on the nesting mode, and whether the values must be
// unique, as in a set.
func convertTFNestedBlock(ctx *tfConvertContext, name, mode string, block tfBlock) (typeInterface, bool) {
	item := func() typeInterface {
		return typeCustom{Name: addTFSchema(ctx, convertTFBlock(ctx, name, block))}
	}
	switch mode {
	case tfNestingSingle, tfNestingGroup:
		return item(), false
	case tfNestingList:
		return typeArray{Items: item()}, false
	case tfNestingSet:
		return typeArray{Items: item()}, true
	case tfNestingMap:
		return typeDict{Key: typePrimitive(typStr), Value: item()}, false
	default:
		logger.GetLogger().Warningf("unknown nesting mode %q of %s, use the any type", mode, name)
		return typePrimitive(typAny), false
	}
}

// convertTFNestedSchema converts nested object schema to kcl schema, save to ctx.resultMap and return schema name
func convertTFNestedSchema(ctx *tfConvertContext, tfSchema map[string]any) string {
	sch := schema{
		Name: strcase.ToCamel(ctx.attrKeyNow + "Item"),
	}
	for _, key := range getSortedKeys(tfSchema) {
		typ := tfSchema[key]
		ctx.attrKeyNow = key
		sch.Properties = append(sch.Properties, property{
			Name: key,
			Type: tfTypeToKclType(ctx, typ),
		})
		if isTFSetType(typ) {
			sch.Validations = append(sch.Validations, validation{
				Name:   key,
				Unique: true,
			})
		}
	}
	return addTFSchema(ctx, sch)
}

// addTFSchema saves sch, the schema of a nested block, a nested attribute or
// an object, to ctx.resultMap and returns its name. An equal schema already
// saved under sch.Name is reused. Otherwise, if sch.Name is taken by another
// schema, the smallest number that makes it unique is appended to it, e.g.
// `ComplianceItem1`.
func addTFSchema(ctx *tfConvertContext, sch schema) string {
	name := sch.Name
	for i := 1; ; i++ {
		saved, ok := ctx.resultMap[sch.Name]
		if !ctx.resourceNames[sch.Name] && (!ok || reflect.DeepEqual(saved, sch)) {
			break
		}
		sch.Name = name + strconv.Itoa(i)
	}
	ctx.resultMap[sch.Name] = sch
	return sch.Name
}

// isTFSetType reports whether t is a terraform set type, e.g. ["set", "string"].
func isTFSetType(t any) bool {
	typ, ok := t.([]any)
	return ok && len(typ) > 0 && typ[0] == "set"
}

func tfTypeToKclType(ctx *tfConvertContext, t any) typeInterface {
	switch t := t.(type) {
	case string:
		return jsonTypeToKclType(t)
	case []any:
		switch t[0] {
		case "list":
			return typeArray{Items: tfTypeToKclType(ctx, t[1])}
		case "map":
			return typeDict{Key: typePrimitive(typStr), Value: tfTypeToKclType(ctx, t[1])}
		case "set":
			return typeArray{Items: tfTypeToKclType(ctx, t[1])}
		case "object":
			return typeCustom{Name: convertTFNestedSchema(ctx, t[1].(map[string]any))}
		case "tuple":
			// todo
			return typePrimitive(typAny)
		default:
			logger.GetLogger().Warningf("unknown type: %#v", t)
			return typePrimitive(typAny)
		}
	default:
		logger.GetLogger().Warningf("unknown type: %#v", t)
		return typePrimitive(typAny)
	}
}
