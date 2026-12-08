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

## Documents

See the [KCL website](https://kcl-lang.io)

## License

Apache License Version 2.0

[![FOSSA Status](https://app.fossa.com/api/projects/git%2Bgithub.com%2Fkcl-lang%2Fkcl-go.svg?type=large)](https://app.fossa.com/projects/git%2Bgithub.com%2Fkcl-lang%2Fkcl-go?ref=badge_large)
