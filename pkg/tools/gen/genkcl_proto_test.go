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
