// Copyright The KCL Authors. All rights reserved.

package kcl

import (
	"encoding/xml"
	"testing"

	assert2 "github.com/stretchr/testify/assert"
)

// TestRunXAMLOutputOrder verifies that the XAML rendering of a run is the
// same on every run and keeps the key order of the KCL output. Go
// randomises map iteration, so the program is run repeatedly.
func TestRunXAMLOutputOrder(t *testing.T) {
	const code = `
config = {
    name = "app"
    replicas = 3
    image = "nginx"
}
`
	for i := 0; i < 20; i++ {
		result, err := Run("main.k", WithCode(code), WithOutputFormat("xaml"))
		if err != nil {
			t.Fatal(err)
		}
		// The raw XAML result follows the key order of the raw YAML result.
		assert2.Equal(t, xml.Header+
			"<root><config><name>app</name><replicas>3</replicas><image>nginx</image></config></root>\n",
			result.GetRawXamlResult())
		// XAMLString renders the decoded result, which sorts its keys like
		// YAMLString does.
		assert2.Equal(t, xml.Header+
			"<root><config><image>nginx</image><name>app</name><replicas>3</replicas></config></root>\n",
			result.First().XAMLString())
	}
}

// TestRunXAMLStreamOutputOrder verifies the key order for each document of a
// YAML stream result.
func TestRunXAMLStreamOutputOrder(t *testing.T) {
	const code = `
import manifests

manifests.yaml_stream([
    {name = "a", kind = "A"}
    {name = "b", kind = "B"}
])
`
	for i := 0; i < 20; i++ {
		result, err := Run("main.k", WithCode(code), WithOutputFormat("xaml"))
		if err != nil {
			t.Fatal(err)
		}
		assert2.Equal(t, xml.Header+
			"<results>\n"+
			"  <root><name>a</name><kind>A</kind></root>\n"+
			"  <root><name>b</name><kind>B</kind></root>\n"+
			"</results>\n",
			result.GetRawXamlResult())
	}
}
