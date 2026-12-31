# KCL Go SDK

[![GoDoc](https://godoc.org/github.com/kcl-lang/kcl-go?status.svg)](https://godoc.org/github.com/kcl-lang/kcl-go)
[![Coverage Status](https://coveralls.io/repos/github/kcl-lang/kcl-go/badge.svg)](https://coveralls.io/github/kcl-lang/kcl-go)
[![license](https://img.shields.io/github/license/kcl-lang/kcl-go.svg)](https://github.com/kcl-lang/kcl-go/blob/master/LICENSE)
[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2Fkcl-lang%2Fkcl-go.svg?type=shield)](https://app.fossa.com/projects/git%2Bgithub.com%2Fkcl-lang%2Fkcl-go?ref=badge_shield)

[KCL](https://github.com/kcl-lang/kcl) is an open-source, constraint-based record and functional language that enhances the writing of complex configurations, including those for cloud-native scenarios. With its advanced programming language technology and practices, KCL is dedicated to promoting better modularity, scalability, and stability for configurations. It enables simpler logic writing and offers ease of automation APIs and integration with homegrown systems.

## What is it for?

You can use KCL to

+ [Generate low-level static configuration data](https://kcl-lang.io/docs/user_docs/guides/configuration) such as JSON, YAML, etc., or [integrate with existing data](https://kcl-lang.io/docs/user_docs/guides/data-integration).
+ Reduce boilerplate in configuration data with the [schema modeling](https://kcl-lang.io/docs/user_docs/guides/schema-definition).
+ Define schemas with [rule constraints for configuration data and validate](https://kcl-lang.io/docs/user_docs/guides/validation) them automatically.
+ Organize, simplify, unify and manage large configurations without side effects through [gradient automation schemes and GitOps](https://kcl-lang.io/docs/user_docs/guides/automation).
+ Manage large configurations in a scalable way with [isolated configuration blocks](https://kcl-lang.io/docs/reference/lang/tour#config-operations).
+ Mutating or validating Kubernetes resources with [cloud-native configuration tool plugins](https://kcl-lang.io/docs/user_docs/guides/working-with-k8s/).
+ Used as a platform engineering programming language to deliver modern applications with [Kusion Stack](https://kusionstack.io).

## Building & Testing

- [Install Go 1.24+](https://go.dev/dl/)

```bash
go test ./...
```

## Run KCL Code with Go SDK

```go
package main

import (
	"fmt"

	kcl "kcl-lang.io/kcl-go"
)

func main() {
	yaml := kcl.MustRun("kubernetes.k", kcl.WithCode(code)).GetRawYamlResult()
	fmt.Println(yaml)
}

const code = `
apiVersion = "apps/v1"
kind = "Deployment"
metadata = {
    name = "nginx"
    labels.app = "nginx"
}
spec = {
    replicas = 3
    selector.matchLabels = metadata.labels
    template.metadata.labels = metadata.labels
    template.spec.containers = [
        {
            name = metadata.name
            image = "${metadata.name}:1.14.2"
            ports = [{ containerPort = 80 }]
        }
    ]
}
`
```

Run the command:

```bash
go run ./examples/kubernetes/main.go
```

Output:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: nginx
  labels:
    app: nginx
spec:
  replicas: 3
  selector:
    matchLabels:
      app: nginx
  template:
    metadata:
      labels:
        app: nginx
    spec:
      containers:
      - name: nginx
        image: nginx:1.14.2
        ports:
        - containerPort: 80
```

## Run KCL Code with Go Plugin

```go
package main

import (
	"fmt"

	"kcl-lang.io/kcl-go/pkg/kcl"
	_ "kcl-lang.io/kcl-go/pkg/plugin/hello_plugin" // Import the hello plugin
)

func main() {
	yaml := kcl.MustRun("main.k", kcl.WithCode(code)).GetRawYamlResult()
	fmt.Println(yaml)
}

const code = `
import kcl_plugin.hello

name = "kcl"
three = hello.add(1,2)  # hello.add is written by Go
`
```

> Note: CGO is required when using plugins

## Render Schema Attributes as XML Attributes

Decorate schema attributes with `@info(type="attr")` and run the code with `kcl.WithOutputFormat("xaml")` to render them as XML attributes of their schema instance instead of child elements, e.g. for Android layout files:

```go
package main

import (
	"fmt"

	kcl "kcl-lang.io/kcl-go"
)

func main() {
	xaml := kcl.MustRun("main.k", kcl.WithCode(code), kcl.WithOutputFormat("xaml")).GetRawXamlResult()
	fmt.Print(xaml)
}

const code = `
schema TextView:
    @info(type="attr")
    "android:id": str
    @info(type="attr")
    "android:text": str

view = TextView {
    "android:id" = "@+id/username"
    "android:text" = "Username"
}
`
```

Output:

```xml
<?xml version="1.0" encoding="UTF-8"?>
<root><view android:id="@+id/username" android:text="Username"></view></root>
```

## Test KCL Code with Go SDK

`kcl.Test` runs the `test_*` lambdas in the `*_test.k` files of KCL packages. Set `Coverage` to collect line coverage while the tests run, and `EvalOnce` to evaluate each package once for all of its test cases instead of once per case:

```go
package main

import (
	"os"

	kcl "kcl-lang.io/kcl-go"
	"kcl-lang.io/kcl-go/pkg/tools/testing"
)

func main() {
	result, err := kcl.Test(&kcl.TestOptions{
		PkgList:  []string{"./..."},
		Coverage: true,
	})
	if err != nil {
		panic(err)
	}
	testing.DefaultReporter(os.Stdout).Report(&result)
}
```

For a package with these files:

```python
# lib.k
grade = lambda score: int -> str {
    result = "C"
    if score >= 90:
        result = "A"
    elif score >= 50:
        result = "B"
    result
}

# lib_test.k
test_grade_a = lambda {
    assert grade(95) == "A"
}

test_grade_c = lambda {
    assert grade(10) == "C"
}
```

Output:

```
test_grade_a: PASS (25ms)
test_grade_c: PASS (1ms)
--------------------------------------------------------------------------------
PASS: 2/2
Coverage: 92.9% (13/14) lines
  /path/to/pkg/_kcl_test_67204.k: 3/3 (100.0%)
  /path/to/pkg/lib.k: 6/7 (85.7%)
  /path/to/pkg/lib_test.k: 4/4 (100.0%)
```

The report also counts the `_kcl_test_*.k` main file that the test tool generates to run the cases. `result.Coverage` holds the covered lines, executable lines and per-line hit counts of each file plus the summary, and the `LineHits` of each `result.Info` entry list the lines that test case entered.

## Generate Documents for KCL Packages

`gen.GenOpts` generates the Markdown, HTML, OpenAPI or JSON Schema documents of a KCL package, like `kcl doc generate`. Schemas and schema attributes decorated with `@deprecated` are marked as deprecated, and `IgnoreDeprecated` leaves them out:

```go
package main

import "kcl-lang.io/kcl-go/pkg/tools/gen"

func main() {
	opts := &gen.GenOpts{
		Path:   "path/to/pkg",
		Format: string(gen.Markdown),
		Target: "path/to/output",
		// IgnoreDeprecated: true,
	}
	ctx, err := opts.ValidateComplete()
	if err != nil {
		panic(err)
	}
	if err := ctx.GenDoc(); err != nil {
		panic(err)
	}
}
```

For a package with this schema:

```python
schema Server:
    """
    Server is a long-running service.

    Attributes
    ----------
    port: int, optional
        The port of the service.
    """
    name: str
    @deprecated(version="1.2", reason="use ports")
    port?: int
    ports?: [int]
```

`path/to/output/docs/main.md` documents the attributes as:

```markdown
| name | type | description | default value |
| --- | --- | --- | --- |
|**name** `required`|str|||
|**port** `deprecated`|int|The port of the service.<br />**Deprecated** since version 1.2: use ports||
|**ports**|[int]|||
```

With `IgnoreDeprecated: true`, the `port` row is left out. Deprecated schemas get a `**Deprecated** since version ...: ...` line under their heading, and `IgnoreDeprecated` leaves them out too, unless an attribute that isn't deprecated uses them. The OpenAPI and JSON Schema documents set `deprecated: true` on the deprecated schemas and attributes, except on attributes whose type is a schema, which are written as a bare `$ref`.

Pipes in types, e.g. `Port | int`, are written as `\|` so they stay in the type cell of the attribute table, with or without `EscapeHtml`. `EscapeHtml` still controls whether HTML in descriptions is escaped in the Markdown document.

### HTML Documents

With `Format: string(gen.Html)`, like `kcl doc generate --format html`, the package is written to `<package>.html`. The file is a page that can be opened in a browser or published as it is: it has a title, a UTF-8 character set and a small style sheet. Attributes are HTML tables, and the links in the index and the types go to the schemas. Markdown in the descriptions is rendered. HTML in them is shown as text, so nothing is lost and a script in a description cannot run.

### JSON Schema and OpenAPI Documents

With `Format: string(gen.JsonSchema)`, like `kcl doc generate --format json-schema`, each schema is written to a `<schema>.schema.json` file of its own. The file is a JSON Schema (draft-07) document that holds the definitions of the schemas it refers to, so other tools can use it on its own, e.g. to validate data or to generate a form. With `Format: string(gen.OpenAPI)`, all the schemas are written to one OpenAPI 3.0 document. For this package:

```python
schema Server:
    name: str
    ports: [Port]
    debug?: bool = False

schema Port:
    port: int = 80
    protocol: "TCP" | "UDP" = "TCP"
```

`Server.schema.json` is, without the `x-kcl-*` extensions:

```json
{
    "$schema": "http://json-schema.org/draft-07/schema#",
    "type": "object",
    "properties": {
        "name": {"type": "string"},
        "ports": {"type": "array", "items": {"$ref": "#/definitions/Port"}},
        "debug": {"type": "boolean", "default": false}
    },
    "required": ["name", "ports"],
    "definitions": {
        "Port": {
            "type": "object",
            "properties": {
                "port": {"type": "integer", "format": "int64", "default": 80},
                "protocol": {"type": "string", "enum": ["TCP", "UDP"], "default": "TCP"}
            },
            "required": ["port", "protocol"]
        }
    }
}
```

+ A union of literals is an `enum`, any other union is an `anyOf` of its member types, and `any` and function types have no `type`.
+ `required` lists the attributes that aren't optional (`?`), including those with a default value.
+ A default value is kept if it's a literal: a string, a number, a bool, or a list or dict written like in JSON. Any other default, e.g. `name`, `"${name}-svc"` or `Port {}`, is left out.
+ Schemas of other KCL modules aren't part of the documents. An attribute that uses one is an object with any attributes.
+ `check` blocks aren't converted.

`gen.SwaggerV2ToJsonSchema` returns the JSON Schema document of a single schema:

```go
spec, err := gen.ExportSwaggerV2Spec("path/to/pkg")
if err != nil {
	panic(err)
}
schema, err := gen.SwaggerV2ToJsonSchema(spec, "Server")
```

## Generate KCL Schemas from Protobuf Files

`gen.GenKcl` converts the messages and enums of a `.proto` file to KCL schemas, like `kcl import`. The messages and enums of the imported files are converted too when a field uses them, so the generated KCL file stands on its own:

```go
package main

import (
	"os"

	"kcl-lang.io/kcl-go/pkg/tools/gen"
)

func main() {
	err := gen.GenKcl(os.Stdout, "proto/demo/api/v1/app.proto", nil, &gen.GenKclOptions{Mode: gen.ModeProto})
	if err != nil {
		panic(err)
	}
}
```

For these files:

```protobuf
// proto/demo/api/v1/app.proto
syntax = "proto3";
package demo.api.v1;

import "demo/common/v1/meta.proto";

message App {
    demo.common.v1.ObjectMeta metadata = 1;
    int32 replicas = 2;
}

// proto/demo/common/v1/meta.proto
syntax = "proto3";
package demo.common.v1;

message ObjectMeta {
    string name = 1;
    map<string, string> labels = 2;
}
```

Output:

```python
schema App:
    metadata: ObjectMeta
    replicas: int

schema ObjectMeta:
    name: str
    labels: {str:str}
```

Comments are kept as documentation, read the way protoc reads them. The comment on the lines right above a message becomes the docstring of its schema, and the comment right above a field, or else the comment at the end of its line, describes its attribute:

```protobuf
// An App is a deployed application.
message App {
    // The name of the app.
    string name = 1;
    int32 replicas = 2; // The number of replicas.
}
```

Output:

```python
schema App:
    r"""
    An App is a deployed application.

    Attributes
    ----------
    name : str, required
        The name of the app.
    replicas : int, required
        The number of replicas.
    """

    name: str
    replicas: int
```

The comment of a oneof describes its attribute and is the docstring of the schemas of its fields. The comment of an enum is written as a `#` comment above its type alias. A comment that is separated from the declaration by a blank line, such as a license header, is left out. A schema gets a docstring only if its message or one of its fields is documented. An attribute whose name is a KCL keyword, such as `filter`, is written as `$filter`.

As with protoc, the path of an import is relative to an import root. The file is looked up in the directory of the importing file and then in each of its parent directories, so both `import "meta.proto"` next to the file and `import "demo/common/v1/meta.proto"` from the root of the source tree, `proto/` here, are found. An imported file that isn't found is skipped with a warning, and the conversion fails only if a field uses one of its types. The KCL names of the converted declarations must be unique, so two messages named `ObjectMeta` in different packages can't both be used. The files of the protobuf well-known types, such as `google/protobuf/timestamp.proto`, aren't read: `Timestamp`, `Duration`, `Struct`, the wrappers and the other well-known types are converted to the KCL types of their JSON forms.

## Generate KCL Schemas from JSON Schema Files

`gen.GenKcl` converts a JSON Schema to KCL schemas, like `kcl import -m jsonschema`. The schemas that a `$ref` points to are converted too, also when they are in other files, so the generated KCL file stands on its own. Tools such as TypeSpec write one file per type:

```go
package main

import (
	"os"

	"kcl-lang.io/kcl-go/pkg/tools/gen"
)

func main() {
	err := gen.GenKcl(os.Stdout, "schemas/Shape.json", nil, &gen.GenKclOptions{Mode: gen.ModeJsonSchema})
	if err != nil {
		panic(err)
	}
}
```

For these files:

```json
// schemas/Shape.json
{
    "$schema": "https://json-schema.org/draft/2020-12/schema",
    "type": "object",
    "properties": {
        "kind": {"$ref": "ShapeKind.json"},
        "center": {"$ref": "common/types.json#/$defs/Point"}
    },
    "required": ["kind"]
}

// schemas/ShapeKind.json
{"type": "string", "enum": ["circle", "square"]}

// schemas/common/types.json
{
    "$defs": {
        "Point": {
            "type": "object",
            "properties": {"x": {"type": "number"}, "y": {"type": "number"}}
        }
    }
}
```

Output, without the header and the docstrings:

```python
schema Shape:
    kind: "circle" | "square"
    center?: Point

schema Point:
    x?: float
    y?: float
```

The path in a `$ref` is relative to the file that contains it. Only files in the directory of the converted file and in its subdirectories are read. A `$ref` to a file outside of it, or to a file that is missing or isn't a valid JSON Schema, is converted to `any` with a warning. A KCL schema is named after the last part of the reference, `Point` here. If two schemas have the same name, the definitions of the converted file keep theirs and a number is added to the other one, e.g. `Point2`.

## Generate KCL Schemas from Terraform Provider Schemas

`gen.GenKcl` converts the resources of a Terraform provider schema, the output of `terraform providers schema -json`, to KCL schemas, like `kcl import -m terraformschema`. Nested blocks and the nested attributes of providers built on the plugin framework are converted to schemas too:

```go
package main

import (
	"os"

	"kcl-lang.io/kcl-go/pkg/tools/gen"
)

func main() {
	err := gen.GenKcl(os.Stdout, "schema.json", nil, &gen.GenKclOptions{Mode: gen.ModeTerraformSchema})
	if err != nil {
		panic(err)
	}
}
```

For this provider schema:

```json
{
    "format_version": "1.0",
    "provider_schemas": {
        "registry.terraform.io/hashicorp/aws": {
            "resource_schemas": {
                "aws_instance": {
                    "version": 1,
                    "block": {
                        "attributes": {
                            "ami": {"type": "string", "optional": true, "computed": true},
                            "instance_type": {"type": "string", "optional": true, "computed": true}
                        },
                        "block_types": {
                            "ebs_block_device": {
                                "nesting_mode": "set",
                                "block": {
                                    "attributes": {
                                        "device_name": {"type": "string", "required": true},
                                        "volume_size": {"type": "number", "optional": true, "computed": true}
                                    }
                                }
                            },
                            "root_block_device": {
                                "nesting_mode": "list",
                                "block": {
                                    "attributes": {
                                        "volume_size": {"type": "number", "optional": true, "computed": true}
                                    }
                                },
                                "max_items": 1
                            },
                            "timeouts": {
                                "nesting_mode": "single",
                                "block": {
                                    "attributes": {
                                        "create": {"type": "string", "optional": true}
                                    }
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}
```

Output, without the header and the docstrings:

```python
schema AwsInstance:
    ami?: str
    ebs_block_device?: [AwsInstanceEbsBlockDevice]
    instance_type?: str
    root_block_device?: [AwsInstanceRootBlockDevice]
    timeouts?: AwsInstanceTimeouts

    check:
        isunique(list(ebs_block_device)) if ebs_block_device
        len(root_block_device) <= 1 if root_block_device

schema AwsInstanceEbsBlockDevice:
    device_name: str
    volume_size?: float

schema AwsInstanceRootBlockDevice:
    volume_size?: float

schema AwsInstanceTimeouts:
    create?: str
```

The nesting mode of a nested block or nested attribute gives the type of the KCL attribute: its schema for `single` and `group`, a list of it for `list` and `set`, and a dict of it, keyed by the block labels, for `map`. The elements of a `set` must be unique, and the `min_items` and `max_items` of a `list` or `set` block are checked. A block is required if `min_items` is at least 1, and a nested attribute if it is `required`.

The schema of a nested block or nested attribute is named after its path, e.g. `AwsInstanceRootBlockDevice` for the block `root_block_device` of `aws_instance`. The schema of an `object` type is named after the attribute with an `Item` suffix, e.g. `ComplianceItem`, and is shared by the attributes with the same name and object type. If another schema has the name of a nested schema already, a number is appended to it, e.g. `ComplianceItem1`. The numbers are the same on every run.

## Documents

See the [KCL website](https://kcl-lang.io)

## License

Apache License Version 2.0

[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2Fkcl-lang%2Fkcl-go.svg?type=large)](https://app.fossa.com/projects/git%2Bgithub.com%2Fkcl-lang%2Fkcl-go?ref=badge_large)
