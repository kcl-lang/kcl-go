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
