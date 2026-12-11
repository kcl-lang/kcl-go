// Copyright The KCL Authors. All rights reserved.

//go:build cgo

package gen

import (
	"bytes"
	"testing"

	kcl "kcl-lang.io/kcl-go"
)

// TestGenKclFromTerraformNested executes the schemas generated for nested
// blocks and nested attributes and asserts that the nesting modes, the
// required blocks and attributes, the limits on the number of blocks and the
// uniqueness of sets are checked.
func TestGenKclFromTerraformNested(t *testing.T) {
	var buf bytes.Buffer
	if err := GenKcl(&buf, "testdata/terraform/nested/schema.json", nil, &GenKclOptions{}); err != nil {
		t.Fatal(err)
	}
	instance := func(fields string) string {
		return `i = CloudInstance {
    name = "web"
    network_interface = [{subnet_id = "subnet-1", access_config = [{nat_ip = "10.0.0.1"}]}]
    placement = {zone = "zone-a"}
` + fields + `}`
	}
	release := func(fields string) string {
		return `r = CloudRelease {
    name = "web"
    kubernetes = {host = "https://example.com"}
` + fields + `}`
	}
	cases := []struct {
		instance string
		wantErr  bool
	}{
		{instance(""), false},
		{instance(`    root_block_device = [{volume_size = 8, encrypted = True}]
    ebs_block_device = [{device_name = "/dev/sdb"}, {device_name = "/dev/sdc", volume_size = 100}]
    timeouts = {create = "10m"}
    metadata_options = {http_tokens = "required"}
    disk = {data = {size = 100}, logs = {size = 10}}
`), false},
		// A required block in the single mode.
		{`i = CloudInstance {
    name = "web"
    network_interface = [{subnet_id = "subnet-1"}]
}`, true},
		// A list block with min_items = 1.
		{`i = CloudInstance {
    name = "web"
    network_interface = []
    placement = {zone = "zone-a"}
}`, true},
		// A list block with max_items = 1.
		{instance(`    root_block_device = [{volume_size = 8}, {volume_size = 16}]
`), true},
		// A list block with max_items = 2 nested in a list block.
		{`i = CloudInstance {
    name = "web"
    network_interface = [{subnet_id = "subnet-1", access_config = [{}, {}, {}]}]
    placement = {zone = "zone-a"}
}`, true},
		// A required attribute of a nested block.
		{instance(`    ebs_block_device = [{volume_size = 100}]
`), true},
		// The blocks of a set are unique.
		{instance(`    ebs_block_device = [{device_name = "/dev/sdb"}, {device_name = "/dev/sdb"}]
`), true},
		// The blocks of a map are keyed by their labels.
		{instance(`    disk = [{size = 100}]
`), true},
		{instance(`    disk = {data = {size = "100"}}
`), true},
		// A block in the single mode is an object.
		{instance(`    timeouts = {create = 10}
`), true},
		{instance(`    timeouts = [{create = "10m"}]
`), true},
		{release(""), false},
		{release(`    $set = [{name = "replicas", value = "2", $type = "string"}]
    values = [{key = "a", value = "1"}, {key = "b", value = "1"}]
    endpoints = {api = {url = "https://api.example.com"}}
    metadata = {revision = 1, chart = {name = "nginx", version = "1.0.0"}}
`), false},
		// A required nested attribute in the single mode.
		{`r = CloudRelease {
    name = "web"
}`, true},
		// A required attribute of a nested attribute.
		{release(`    $set = [{value = "2"}]
`), true},
		{`r = CloudRelease {
    name = "web"
    kubernetes = {insecure = True}
}`, true},
		// The objects of a nested attribute in the set mode are unique.
		{release(`    values = [{key = "a", value = "1"}, {key = "a", value = "1"}]
`), true},
		{release(`    endpoints = {api = {url = 443}}
`), true},
		// A nested attribute nested in a nested attribute.
		{release(`    metadata = {chart = {name = 1}}
`), true},
	}
	for _, c := range cases {
		_, err := kcl.Run("test.k", kcl.WithCode(buf.String()+"\n"+c.instance))
		if (err != nil) != c.wantErr {
			t.Errorf("%s: err=%v, wantErr=%v", c.instance, err, c.wantErr)
		}
	}
}
