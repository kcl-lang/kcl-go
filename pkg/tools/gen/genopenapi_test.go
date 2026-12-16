package gen

import (
	"os"
	"path/filepath"
	"testing"

	assert2 "github.com/stretchr/testify/assert"
	kcl "kcl-lang.io/kcl-go"
	"kcl-lang.io/kcl-go/pkg/spec/gpyrpc"
)

func TestExportOpenAPIV3Spec(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal("get work directory failed")
	}
	pkgPath := filepath.Join(cwd, "testdata", "openapi", "app")
	spec, err := ExportOpenAPIV3Spec(pkgPath)
	if err != nil {
		t.Fatal(err)
	}
	json, err := spec.Components.Schemas["models.schema.v1.AppConfiguration"].MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	got := string(json)

	expect := `{"description":"AppConfiguration is a developer-centric definition that describes how to run an Application. This application model builds upon a decade of experience at AntGroup running super large scale internal developer platform, combined with best-of-breed ideas and practices from the community.","properties":{"annotations":{"additionalProperties":{"type":"string"},"description":"Annotations are key/value pairs that attach arbitrary non-identifying metadata to resources.","type":"object","x-kcl-decorators":[{"name":"info","keywords":{"hidden":"True"}}],"x-kcl-dict-key-type":{"type":"string"}},"database":{"$ref":"#/components/schemas/models.schema.v1.accessories.Database"},"labels":{"additionalProperties":{"type":"string"},"description":"Labels can be used to attach arbitrary metadata as key-value pairs to resources.","type":"object","x-kcl-decorators":[{"name":"info","keywords":{"hidden":"True"}}],"x-kcl-dict-key-type":{"type":"string"}},"monitoring":{"$ref":"#/components/schemas/models.schema.v1.monitoring.Prometheus"},"opsRule":{"$ref":"#/components/schemas/models.schema.v1.trait.OpsRule"},"workload":{"anyOf":[{"$ref":"#/components/schemas/models.schema.v1.workload.Service"},{"$ref":"#/components/schemas/models.schema.v1.workload.Job"}],"description":"Workload defines how to run your application code. Currently supported workload profile\nincludes Service and Job.","x-kcl-union-types":[{"description":"Service is a kind of workload profile that describes how to run your application code. This is typically used for long-running web applications that should \"never\" go down, and handle short-lived latency-sensitive web requests, or events.","ref":"#/definitions/models.schema.v1.workload.Service","baseSchema":{"description":"WorkloadBase defines set of attributes shared by different workload profile, e.g Service and Job. You can inherit this Schema to reuse these common attributes.","ref":"#/definitions/models.schema.v1.workload.WorkloadBase","referencedBy":["models.schema.v1.workload.Service"]}},{"description":"Job is a kind of workload profile that describes how to run your application code. This is typically used for tasks that take from a few seconds to a few days to complete.","ref":"#/definitions/models.schema.v1.workload.Job","baseSchema":{"description":"WorkloadBase defines set of attributes shared by different workload profile, e.g Service and Job. You can inherit this Schema to reuse these common attributes.","ref":"#/definitions/models.schema.v1.workload.WorkloadBase","referencedBy":["models.schema.v1.workload.Job"]}}]}},"required":["workload"],"type":"object","x-kcl-examples":{"Default example":{"value":"# Instantiate an App with a long-running service and its image is \"nginx:v1\"\n\nimport models.schema.v1 as ac\nimport models.schema.v1.workload as wl\nimport models.schema.v1.workload.container as c\n\nappConfiguration = ac.AppConfiguration {\n    workload: wl.Service {\n        containers: {\n            \"nginx\": c.Container {\n                image: \"nginx:v1\"\n            }\n        }\n    }\n}"}},"x-kcl-type":{"type":"AppConfiguration","import":{"package":"models.schema.v1","alias":"app_configuration.k"}}}`
	assert2.Equal(t, expect, got)
}

// TestGetKclOpenAPITypeSchemaDescription is a direct unit test for the
// regression fix in kcl-lang/kcl-go#518: when GetKclOpenAPIType is called for a
// schema-typed attribute whose parent supplied an explicit description (the
// `Attributes` section of the owning schema), that per-attribute description
// must win over the nested schema's own docstring (`SchemaDoc`).
//
// The fixture-based test TestDocGenerateAttributeDescription does not actually
// exercise this branch: it only inspects the parent's attribute table, where
// the per-attribute description was already preserved by an earlier step. So
// this test constructs a KclType pair by hand and asserts on the resolved
// KclOpenAPIType directly.
func TestGetKclOpenAPITypeSchemaDescription(t *testing.T) {
	from := &gpyrpc.KclType{
		Type:        "schema",
		SchemaName:  "Container",
		SchemaDoc:   "Container is the nested schema docstring.",
		Description: "Container description authored in the parent's Attributes section.",
		Filename:    "container.k",
		PkgPath:     "api",
		Properties:  map[string]*kcl.KclType{},
	}

	got := GetKclOpenAPIType("api", from, false)
	if got == nil {
		t.Fatal("GetKclOpenAPIType returned nil")
	}
	assert2.Equal(t,
		from.Description,
		got.Description,
		"per-attribute description must win over the nested schema's docstring")

	// Fallback: when the parent attribute did not provide a description, the
	// nested schema's own docstring should be used.
	from.Description = ""
	got = GetKclOpenAPIType("api", from, false)
	assert2.Equal(t,
		from.SchemaDoc,
		got.Description,
		"empty per-attribute description should fall back to SchemaDoc")
}

func TestExportSwaggerV2Spec(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal("get work directory failed")
	}
	pkgPath := filepath.Join(cwd, "testdata", "doc", "k8s")
	got, err := ExportSwaggerV2SpecString(pkgPath)
	if err != nil {
		t.Fatal(err)
	}

	expect := `{
    "definitions": {
        "apps.Deployment": {
            "type": "object",
            "properties": {
                "metadata": {
                    "type": "string"
                },
                "podSpec": {
                    "type": "object"
                }
            },
            "required": [
                "metadata",
                "podSpec"
            ],
            "x-kcl-type": {
                "type": "Deployment",
                "import": {
                    "package": "apps",
                    "alias": "deployment.k"
                }
            }
        },
        "core.PodSpec": {
            "type": "object",
            "properties": {
                "image": {
                    "type": "string"
                }
            },
            "required": [
                "image"
            ],
            "x-kcl-type": {
                "type": "PodSpec",
                "import": {
                    "package": "core",
                    "alias": "podSpec.k"
                }
            }
        }
    },
    "paths": {},
    "swagger": "2.0",
    "info": {
        "title": "",
        "version": ""
    }
}`

	assert2.Equal(t, expect, got)
}

func TestExportSwaggerV2SpecWithIndexSignatureAndFunction(t *testing.T) {
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal("get work directory failed")
	}
	pkgPath := filepath.Join(cwd, "testdata", "openapi", "types")
	got, err := ExportSwaggerV2SpecString(pkgPath)
	if err != nil {
		t.Fatal(err)
	}

	expect := `{
    "definitions": {
        "AppConfig": {
            "type": "object",
            "properties": {
                "maps": {
                    "ref": "#/definitions/TestMap"
                },
                "my_func": {
                    "type": "object",
                    "x-kcl-func-type": {
                        "params": [
                            {
                                "type": "integer",
                                "format": "int64"
                            }
                        ],
                        "return_ty": {
                            "type": "integer",
                            "format": "int64"
                        }
                    }
                },
                "replicas": {
                    "type": "integer",
                    "format": "int64"
                }
            },
            "required": [
                "replicas"
            ],
            "x-kcl-type": {
                "type": "AppConfig",
                "import": {
                    "alias": "schema.k"
                }
            }
        },
        "Test": {
            "type": "object",
            "properties": {
                "name": {
                    "type": "string"
                },
                "surname": {
                    "type": "string"
                }
            },
            "required": [
                "name"
            ],
            "x-kcl-type": {
                "type": "Test",
                "import": {
                    "alias": "schema.k"
                }
            }
        },
        "TestMap": {
            "type": "object",
            "additionalProperties": {
                "type": "object",
                "properties": {
                    "name": {
                        "type": "string"
                    },
                    "surname": {
                        "type": "string"
                    }
                },
                "required": [
                    "name"
                ],
                "x-kcl-type": {
                    "type": "Test",
                    "import": {
                        "alias": "schema.k"
                    }
                }
            },
            "x-kcl-type": {
                "type": "TestMap",
                "import": {
                    "alias": "schema.k"
                }
            },
            "x-kcl-dict-key-type": {
                "type": "string"
            },
            "x-kcl-is-index-signature": true
        }
    },
    "paths": {},
    "swagger": "2.0",
    "info": {
        "title": "",
        "version": ""
    }
}`

	assert2.Equal(t, expect, got)
}

func TestSwaggerV2ToJsonSchema(t *testing.T) {
	ref := func(id string) *KclOpenAPIType {
		return &KclOpenAPIType{Ref: SchemaId2Ref(id), Description: id + " doc"}
	}
	spec := &SwaggerV2Spec{
		Definitions: map[string]*KclOpenAPIType{
			"App": {
				Type: Object,
				Properties: map[string]*KclOpenAPIType{
					"server": ref("api.Server"),
					// A schema of an external package isn't in the spec.
					"pod":  ref("k8s.api.core.v1.Pod"),
					"pods": {Type: Array, Items: ref("k8s.api.core.v1.Pod")},
				},
			},
			"api.Server": {Type: Object, Properties: map[string]*KclOpenAPIType{"port": ref("api.Port")}},
			"api.Port":   {Type: Object, Properties: map[string]*KclOpenAPIType{"next": ref("api.Port")}},
			"api.Unused": {Type: Object, Properties: map[string]*KclOpenAPIType{"app": ref("App")}},
		},
	}
	for _, tc := range []struct {
		id     string
		expect string
	}{
		{
			id: "App",
			expect: `{
				"$schema": "http://json-schema.org/draft-07/schema#",
				"type": "object",
				"properties": {
					"server": {"$ref": "#/definitions/api.Server"},
					"pod": {"type": "object", "description": "k8s.api.core.v1.Pod doc"},
					"pods": {"type": "array", "items": {"type": "object", "description": "k8s.api.core.v1.Pod doc"}}
				},
				"definitions": {
					"api.Server": {"type": "object", "properties": {"port": {"$ref": "#/definitions/api.Port"}}},
					"api.Port": {"type": "object", "properties": {"next": {"$ref": "#/definitions/api.Port"}}}
				}
			}`,
		},
		{
			// The definitions hold a recursive schema too.
			id: "api.Port",
			expect: `{
				"$schema": "http://json-schema.org/draft-07/schema#",
				"type": "object",
				"properties": {"next": {"$ref": "#/definitions/api.Port"}},
				"definitions": {
					"api.Port": {"type": "object", "properties": {"next": {"$ref": "#/definitions/api.Port"}}}
				}
			}`,
		},
	} {
		t.Run(tc.id, func(t *testing.T) {
			schema, err := SwaggerV2ToJsonSchema(spec, tc.id)
			if err != nil {
				t.Fatal(err)
			}
			got, err := schema.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			assert2.JSONEq(t, tc.expect, string(got))
		})
	}

	_, err := SwaggerV2ToJsonSchema(spec, "Server")
	assert2.EqualError(t, err, "schema Server not found in the spec")
}

func TestExportOpenAPITypeToSchema(t *testing.T) {
	literal := func(ty SwaggerTypeName, format TypeFormat, value string) *KclOpenAPIType {
		return &KclOpenAPIType{Type: ty, Format: format, ReadOnly: true, Enum: []string{value}, Default: value}
	}
	union := func(members ...*KclOpenAPIType) *KclOpenAPIType {
		return &KclOpenAPIType{Type: Object, KclExtensions: &KclExtensions{XKclUnionTypes: members}}
	}
	str := &KclOpenAPIType{Type: String}
	for _, tc := range []struct {
		name   string
		ty     *KclOpenAPIType
		expect string
	}{
		{name: "bool", ty: &KclOpenAPIType{Type: Bool, Default: "True"}, expect: `{"type": "boolean", "default": true}`},
		{name: "any", ty: &KclOpenAPIType{Type: Object}, expect: `{}`},
		{name: "number multiplier", ty: &KclOpenAPIType{Type: Integer, Format: NumberMultiplier}, expect: `{"type": "number", "format": "units.NumberMultiplier"}`},
		{name: "default that isn't a literal", ty: &KclOpenAPIType{Type: String, Default: "name"}, expect: `{"type": "string"}`},
		{
			name:   "function",
			ty:     &KclOpenAPIType{Type: Object, KclExtensions: &KclExtensions{XKclFunctionType: &XKclFunctionType{ReturnTy: str}}},
			expect: `{}`,
		},
		{
			name:   "reference",
			ty:     &KclOpenAPIType{Ref: SchemaId2Ref("api.Port")},
			expect: `{"$ref": "#/components/schemas/api.Port"}`,
		},
		{
			// The text of a string literal type isn't interpolated.
			name:   "literal",
			ty:     &KclOpenAPIType{Type: String, ReadOnly: true, Enum: []string{`"${a}\n\"b\""`}},
			expect: `{"type": "string", "readOnly": true, "enum": ["${a}\n\"b\""]}`,
		},
		{
			name:   "union of literals",
			ty:     union(literal(Integer, Int64, "1"), literal(Integer, Int64, "2")),
			expect: `{"type": "integer", "format": "int64", "enum": [1, 2]}`,
		},
		{
			name:   "union of literals of different types",
			ty:     union(literal(String, "", `"a"`), literal(Integer, Int64, "1"), literal(String, "", `"b"`)),
			expect: `{"anyOf": [{"type": "string", "enum": ["a", "b"]}, {"type": "integer", "format": "int64", "enum": [1]}]}`,
		},
		{
			// The members are type aliases of unions.
			name: "union of unions",
			ty: union(
				union(literal(String, "", `"a"`), literal(String, "", `"b"`)),
				union(literal(Integer, Int64, "1"), literal(Integer, Int64, "2")),
				literal(String, "", `"c"`),
			),
			expect: `{"anyOf": [{"type": "string", "enum": ["a", "b", "c"]}, {"type": "integer", "format": "int64", "enum": [1, 2]}]}`,
		},
		{
			name:   "union of types",
			ty:     union(str, &KclOpenAPIType{Type: Array, Items: &KclOpenAPIType{Ref: SchemaId2Ref("Port")}}),
			expect: `{"anyOf": [{"type": "string"}, {"type": "array", "items": {"$ref": "#/components/schemas/Port"}}]}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ref := ExportOpenAPITypeToSchema(tc.ty)
			// The unions are also kept as they are written in KCL.
			delete(ref.Value.Extensions, ExtensionKclUnionTypes)
			got, err := ref.MarshalJSON()
			if err != nil {
				t.Fatal(err)
			}
			assert2.JSONEq(t, tc.expect, string(got))
		})
	}
}

func TestKclOpenAPITypeGetDeprecation(t *testing.T) {
	decorated := func(decorators ...*XKclDecorator) *KclOpenAPIType {
		return &KclOpenAPIType{KclExtensions: &KclExtensions{XKclDecorators: decorators}}
	}
	for _, tc := range []struct {
		name   string
		tpe    *KclOpenAPIType
		expect *KclDeprecation
	}{
		{
			name: "nil",
		},
		{
			name: "no decorators",
			tpe:  &KclOpenAPIType{Type: String},
		},
		{
			name: "other decorator",
			tpe:  decorated(&XKclDecorator{Name: "info", Keywords: map[string]string{"hidden": "True"}}),
		},
		{
			name:   "no arguments",
			tpe:    decorated(&XKclDecorator{Name: "deprecated"}),
			expect: &KclDeprecation{},
		},
		{
			name: "keyword arguments",
			tpe: decorated(&XKclDecorator{Name: "deprecated", Keywords: map[string]string{
				"version": `"1.16"`,
				"reason":  `'use "Server" instead'`,
				"strict":  "False",
			}}),
			expect: &KclDeprecation{Version: "1.16", Reason: `use "Server" instead`},
		},
		{
			// The KCL runtime ignores positional arguments.
			name:   "positional arguments",
			tpe:    decorated(&XKclDecorator{Name: "deprecated", Arguments: []string{`"1.16"`, `"use Server instead"`}}),
			expect: &KclDeprecation{},
		},
		{
			name: "after another decorator",
			tpe: decorated(
				&XKclDecorator{Name: "info", Keywords: map[string]string{"hidden": "True"}},
				&XKclDecorator{Name: "deprecated", Keywords: map[string]string{"reason": `"use ports"`}},
			),
			expect: &KclDeprecation{Reason: "use ports"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert2.Equal(t, tc.expect, tc.tpe.GetDeprecation())
			assert2.Equal(t, tc.expect != nil, tc.tpe.IsDeprecated())
		})
	}
}

func TestFilterDeprecatedSchemas(t *testing.T) {
	deprecated := func() *KclExtensions {
		return &KclExtensions{XKclDecorators: XKclDecorators{{Name: "deprecated"}}}
	}
	ref := func(id string) *KclOpenAPIType {
		return &KclOpenAPIType{Ref: SchemaId2Ref(id)}
	}
	spec := &SwaggerV2Spec{
		Swagger: "2.0",
		Info:    SpecInfo{Title: "demo"},
		Definitions: map[string]*KclOpenAPIType{
			"Server": {
				Type: Object,
				Properties: map[string]*KclOpenAPIType{
					"name": {Type: String},
					"host": {Type: String, KclExtensions: deprecated()},
					// The deprecated Proxy schema is kept because this
					// attribute isn't deprecated.
					"upstream": {Type: Object, KclExtensions: &KclExtensions{
						XKclUnionTypes: []*KclOpenAPIType{ref("Proxy"), {Type: String}},
					}},
					// The deprecated Backup schema is left out with the
					// deprecated attribute that uses it.
					"backup": {Ref: SchemaId2Ref("Backup"), KclExtensions: deprecated()},
				},
				Required: []string{"name", "host"},
			},
			"Proxy": {
				Type:          Object,
				Properties:    map[string]*KclOpenAPIType{"target": ref("Target")},
				KclExtensions: deprecated(),
			},
			"Target":  {Type: Object, KclExtensions: deprecated()},
			"Backup":  {Type: Object, KclExtensions: deprecated()},
			"Unused":  {Type: Object, KclExtensions: deprecated()},
			"Address": {Type: Object},
		},
	}

	filtered := filterDeprecatedSchemas(spec)
	assert2.Equal(t, spec.Swagger, filtered.Swagger)
	assert2.Equal(t, spec.Info, filtered.Info)
	assert2.Equal(t, []string{"Address", "Proxy", "Server", "Target"}, getSortedKeys(filtered.Definitions))
	server := filtered.Definitions["Server"]
	assert2.Equal(t, []string{"name", "upstream"}, getSortedKeys(server.Properties))
	assert2.Equal(t, []string{"name"}, server.Required)
	assert2.Same(t, spec.Definitions["Proxy"], filtered.Definitions["Proxy"], "a schema without deprecated attributes isn't copied")

	// The input spec is left unchanged.
	assert2.Len(t, spec.Definitions, 6)
	assert2.Equal(t, []string{"backup", "host", "name", "upstream"}, getSortedKeys(spec.Definitions["Server"].Properties))
	assert2.Equal(t, []string{"name", "host"}, spec.Definitions["Server"].Required)
}

func TestKeepReferencedSchemas(t *testing.T) {
	ref := func(id string) *KclOpenAPIType {
		return &KclOpenAPIType{Ref: SchemaId2Ref(id)}
	}
	definitions := map[string]*KclOpenAPIType{
		"A": {
			Type: Object,
			Properties: map[string]*KclOpenAPIType{
				"list":  {Type: Array, Items: ref("B")},
				"union": {Type: Object, KclExtensions: &KclExtensions{XKclUnionTypes: []*KclOpenAPIType{ref("C"), {Type: String}}}},
				"func": {Type: Object, KclExtensions: &KclExtensions{XKclFunctionType: &XKclFunctionType{
					Params:   []*KclOpenAPIType{ref("D")},
					ReturnTy: ref("E"),
				}}},
				// A schema of an external package isn't in the definitions.
				"external": ref("k8s.api.core.v1.Pod"),
			},
		},
		"B": {Type: Object, AdditionalProperties: ref("F")},
		"C": {Type: Object},
		"D": {Type: Object},
		"E": {Type: Object},
		"F": {Type: Object},
		"G": {Type: Object, Properties: map[string]*KclOpenAPIType{"a": ref("A")}},
	}
	keep := map[string]bool{"A": true}
	keepReferencedSchemas(definitions, keep)
	assert2.Equal(t, []string{"A", "B", "C", "D", "E", "F"}, getSortedKeys(keep))
}
