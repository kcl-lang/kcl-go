// Copyright The KCL Authors. All rights reserved.

//go:build cgo

package gen

import (
	"bytes"
	"testing"

	kcl "kcl-lang.io/kcl-go"
)

// TestGenKclFromProtoNested executes the schemas generated for nested
// messages and enums and asserts that every field is type-checked against the
// declaration that protobuf name resolution picks for it.
func TestGenKclFromProtoNested(t *testing.T) {
	var buf bytes.Buffer
	if err := GenKcl(&buf, "testdata/proto/nested.proto", nil, &GenKclOptions{}); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		instance string
		wantErr  bool
	}{
		{`d = Deployment {
    name = "web"
    containers = [{
        image = "nginx"
        pull_policy = "IF_NOT_PRESENT"
        ports = [{container_port = 80, protocol = "TCP"}]
        env = {LOG_LEVEL = {value = "debug"}}
    }]
    strategy = {kind = "RECREATE", default_pull_policy = "NEVER"}
    source = {template = {image = "nginx", pull_policy = "ALWAYS", ports = [], env = {}}}
    metadata = {}
    service_port = {name = "http", number = 80}
}`, false},
		// The nested enum PullPolicy.
		{`c = Deployment_Container {image = "nginx", pull_policy = "SOMETIMES", ports = [], env = {}}`, true},
		// The doubly nested message Port.
		{`c = Deployment_Container {image = "nginx", pull_policy = "ALWAYS", ports = [{container_port = "80", protocol = "TCP"}], env = {}}`, true},
		// Inside Container, Port is the nested message, not the top-level one.
		{`c = Deployment_Container {image = "nginx", pull_policy = "ALWAYS", ports = [{name = "http", number = 80}], env = {}}`, true},
		// The fully-qualified map value type .demo.v1.EnvVar.
		{`c = Deployment_Container {image = "nginx", pull_policy = "ALWAYS", ports = [], env = {LOG_LEVEL = {value = 1}}}`, true},
		// The nested enum referenced as Deployment.Container.PullPolicy.
		{`s = Strategy {kind = "RECREATE", default_pull_policy = "SOMETIMES"}`, true},
		// The nested enum Kind.
		{`s = Strategy {kind = "BLUE_GREEN", default_pull_policy = "NEVER"}`, true},
		// The nested message Container as a oneof member.
		{`d = Deployment {name = "web", containers = [], source = {template = {image = 1, pull_policy = "ALWAYS", ports = [], env = {}}}, metadata = {}, service_port = {name = "http", number = 80}}`, true},
		// Nested enums also get a type alias.
		{`policy: Deployment_Container_PullPolicy = "NEVER"
kind: Strategy_Kind = "RECREATE"`, false},
		{`policy: Deployment_Container_PullPolicy = "SOMETIMES"`, true},
	}
	for _, c := range cases {
		_, err := kcl.Run("test.k", kcl.WithCode(buf.String()+"\n"+c.instance))
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err=%v, wantErr=%v", c.instance, err, c.wantErr)
		}
	}
}

// TestGenKclFromProtoWellKnownTypes executes the schemas generated for the
// protobuf well-known types and asserts that a field accepts the JSON
// representation of its type, e.g. an RFC 3339 string for a Timestamp, and
// rejects other values.
func TestGenKclFromProtoWellKnownTypes(t *testing.T) {
	var buf bytes.Buffer
	if err := GenKcl(&buf, "testdata/proto/well_known.proto", nil, &GenKclOptions{}); err != nil {
		t.Fatal(err)
	}
	event := func(fields string) string {
		return `e = Event {
    name = "deploy"
    create_time = "2024-01-01T00:00:00.500Z"
    ttl = "90.5s"
    update_mask = "name,createTime"
    labels = {team = "infra", tier = 1, nested = {args = [1, None]}}
    args = ["--verbose", True, None, 1.5]
    payload = {k = [1]}
    nothing = "NULL_VALUE"
    empty = {}
    detail = {"@type" = "type.googleapis.com/google.protobuf.Duration", value = "1s"}
    enabled = True
    description = "an event"
    checksum = "AQI="
    replicas = 3
    size = 9007199254740993
    port = 8080
    offset = 42
    ratio = 0.5
    score = 2
    history = ["1970-01-01T00:00:00Z"]
    annotations = {a = "b", c = 1}
    expiration = EventExpirationOneOf1 {expire_after = "3600s"}
` + fields + `}`
	}
	cases := []struct {
		instance string
		wantErr  bool
	}{
		{event(""), false},
		{event(`    owner = "me"
    cleared = None
`), false},
		{event(`    cleared = "NULL_VALUE"
`), false},
		// A Value holds any JSON value.
		{event(`    payload = "text"
`), false},
		// A Timestamp, Duration or FieldMask is a string, not the fields
		// of the message.
		{event(`    create_time = {seconds = 1704067200}
`), true},
		{event(`    ttl = 90
`), true},
		{event(`    update_mask = ["name"]
`), true},
		{event(`    history = [1704067200]
`), true},
		// A Struct is an object and a ListValue is an array.
		{event(`    labels = ["infra"]
`), true},
		{event(`    args = {verbose = True}
`), true},
		{event(`    empty = []
`), true},
		// A wrapper is its wrapped value.
		{event(`    enabled = {value = True}
`), true},
		{event(`    replicas = "3"
`), true},
		{event(`    ratio = "0.5"
`), true},
		{event(`    owner = 1
`), true},
		// NullValue is an enum with the single value NULL_VALUE.
		{event(`    nothing = "NULL"
`), true},
		{event(`    cleared = 0
`), true},
		{`s = EventExpirationOneOf0 {expire_time = 1704067200}`, true},
		// The nested message Duration shadows google.protobuf.Duration.
		{`s = Schedule {slot = {minutes = 5}, timeout = "30s"}`, false},
		{`s = Schedule {slot = "5m", timeout = "30s"}`, true},
		{`s = Schedule {slot = {minutes = 5}, timeout = {minutes = 5}}`, true},
	}
	for _, c := range cases {
		_, err := kcl.Run("test.k", kcl.WithCode(buf.String()+"\n"+c.instance))
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err=%v, wantErr=%v", c.instance, err, c.wantErr)
		}
	}
}

// TestGenKclFromProtoImportedTypes executes the schemas generated for a file
// whose fields refer to the messages and enums of imported files and asserts
// that the fields are type-checked against the imported declarations.
func TestGenKclFromProtoImportedTypes(t *testing.T) {
	var buf bytes.Buffer
	if err := GenKcl(&buf, "testdata/proto/imports/demo/api/v1/app.proto", nil, &GenKclOptions{}); err != nil {
		t.Fatal(err)
	}
	app := func(fields string) string {
		return `a = App {
    metadata = {
        name = "web"
        labels = {values = {tier = "frontend"}}
        create_time = "2024-01-01T00:00:00Z"
        owners = [{kind = "Team", name = "infra"}]
    }
    phase = "PHASE_RUNNING"
    containers = [{image = "nginx", resources = {cpu = "500m", memory = "128Mi"}, phase = "PHASE_STOPPED"}]
    resources_by_name = {web = {cpu = "1", memory = "1Gi"}}
    owner = AppOwnerOneOf0 {owner_ref = {kind = "Team", name = "infra"}}
    conditions = [{type = "Ready", ready = True}]
` + fields + `}`
	}
	cases := []struct {
		instance string
		wantErr  bool
	}{
		{app(""), false},
		// The imported enum Phase.
		{app(`    phase = "PHASE_PAUSED"
`), true},
		// The message Labels of a file imported by an imported file.
		{app(`    metadata = {name = "web", labels = {values = {replicas = 3}}, create_time = "2024-01-01T00:00:00Z", owners = []}
`), true},
		// The well-known type Timestamp in an imported file.
		{app(`    metadata = {name = "web", labels = {values = {}}, create_time = 1704067200, owners = []}
`), true},
		// The message nested in the imported message ObjectMeta.
		{app(`    owner = AppOwnerOneOf0 {owner_ref = {kind = "Team"}}
`), true},
		// The message Resources declared in another file of the package.
		{app(`    containers = [{image = "nginx", resources = {cpu = 1, memory = "1Gi"}, phase = "PHASE_RUNNING"}]
`), true},
		{app(`    resources_by_name = {web = {cpu = "1"}}
`), true},
		// Condition is the message declared in the file, not the one of
		// the imported file that no field refers to.
		{app(`    conditions = [{reason = "Ready"}]
`), true},
	}
	for _, c := range cases {
		_, err := kcl.Run("test.k", kcl.WithCode(buf.String()+"\n"+c.instance))
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err=%v, wantErr=%v", c.instance, err, c.wantErr)
		}
	}
}

// TestGenKclFromProtoComments reads the documentation of the schemas
// generated for a file with comments back with KCL, and asserts that each
// schema and attribute has the documentation of its message or field.
func TestGenKclFromProtoComments(t *testing.T) {
	var buf bytes.Buffer
	if err := GenKcl(&buf, "testdata/proto/comments.proto", nil, &GenKclOptions{}); err != nil {
		t.Fatal(err)
	}
	types, err := kcl.GetSchemaTypeMapping("test.k", buf.String(), "")
	if err != nil {
		t.Fatal(err)
	}
	source := "Where the configuration of the service comes from."
	want := map[string]struct {
		doc   string
		attrs map[string]string
	}{
		"Service": {
			// KCL joins the lines of the description of a schema.
			doc: `A Service runs replicas of a container image.  The replicas are spread over the zones:  zones: ["a", "b"]`,
			attrs: map[string]string{
				"name":     "The name of the service.",
				"replicas": "The number of replicas.",
				"image":    "The container image.",
				"ports":    "The ports that the service listens on,\nby name.",
				"labels":   "The labels of the service.",
				"zones":    "The zones of the service,\nin order of preference.",
				"source":   source,
				"protocol": "",
				"filter": "Only these services may call the service, e.g. \"frontend\". A \"\"\\\" in a\n" +
					"comment can't end the docstring, and \\d+ or ${name} are kept as written.",
				"description": "An optional field.",
			},
		},
		"Config":   {attrs: map[string]string{"data": ""}},
		"Endpoint": {doc: "Endpoint", attrs: map[string]string{"host": "The host name.", "port": "", "protocol": "The protocol of the endpoint."}},
		"Ping":     {doc: "A Ping has no fields.", attrs: map[string]string{}},
		// The comments at the end of the lines of the message, of the
		// nested message and enum and of the oneof aren't documentation.
		"Rule":                {doc: "A Rule matches requests.", attrs: map[string]string{"path": "", "action": "The action to take.", "target": ""}},
		"Rule_Match":          {attrs: map[string]string{}},
		"RuleTargetOneOf0":    {attrs: map[string]string{"host": ""}},
		"RuleTargetOneOf1":    {doc: "RuleTargetOneOf1", attrs: map[string]string{"url": "The URL of the target."}},
		"RuleTargetOneOf2":    {attrs: map[string]string{"service": ""}},
		"ServiceSourceOneOf0": {doc: source, attrs: map[string]string{"config": "The configuration, inline."}},
		"ServiceSourceOneOf1": {doc: source, attrs: map[string]string{"config_ref": "The name of a stored configuration."}},
		"ServiceSourceOneOf2": {doc: source, attrs: map[string]string{"config_url": "The URL of the configuration."}},
		"ServiceSourceOneOf3": {doc: source, attrs: map[string]string{"config_data": "The configuration, encoded."}},
		"ServiceSourceOneOf5": {doc: source, attrs: map[string]string{"config_path": ""}},
	}
	if len(types) != len(want) {
		t.Errorf("got %d schemas, want %d", len(types), len(want))
	}
	for name, w := range want {
		typ, ok := types[name]
		if !ok {
			t.Errorf("schema %s not found", name)
			continue
		}
		if typ.Description != w.doc {
			t.Errorf("schema %s: got doc %q, want %q", name, typ.Description, w.doc)
		}
		if len(typ.Properties) != len(w.attrs) {
			t.Errorf("schema %s: got %d attributes, want %d", name, len(typ.Properties), len(w.attrs))
		}
		for attr, doc := range w.attrs {
			prop, ok := typ.Properties[attr]
			if !ok {
				t.Errorf("schema %s: attribute %s not found", name, attr)
				continue
			}
			if prop.Description != doc {
				t.Errorf("schema %s: attribute %s: got doc %q, want %q", name, attr, prop.Description, doc)
			}
		}
	}

	// The field named after the KCL keyword filter can be set.
	result, err := kcl.Run("test.k", kcl.WithCode(buf.String()+`
s = Service {
    name = "web"
    replicas = 2
    image = "nginx"
    ports = {http = 80}
    labels = []
    zones = ["a"]
    source = ServiceSourceOneOf1 {config_ref = "web"}
    protocol = "TCP"
    $filter = "frontend"
}
`))
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := result.First().GetValue("s.filter"); got != "frontend" {
		t.Errorf("got s.filter %v, want frontend", got)
	}
}
