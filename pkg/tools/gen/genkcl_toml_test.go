package gen

import (
	"bytes"
	"testing"

	assert2 "github.com/stretchr/testify/assert"
	kcl "kcl-lang.io/kcl-go"
)

// TestGenKclFromTomlEvaluates runs the KCL code generated from TOML documents
// and checks that it evaluates to the data of the document.
func TestGenKclFromTomlEvaluates(t *testing.T) {
	for _, tc := range []struct {
		name string
		toml string
		json string
	}{
		{
			name: "array of tables",
			toml: "[[bin]]\nname = \"server\"\n\n[[bin]]\nname = \"client\"\ntest = false\n",
			json: `{"bin": [{"name": "server"}, {"name": "client", "test": false}]}`,
		},
		{
			name: "nested arrays of tables",
			toml: "[[a]]\nx = 1\n[a.b]\ny = 2\n[[a.c]]\nz = 3\n[[a.c]]\nz = 4\n[[a]]\nx = 5\n",
			json: `{"a": [{"x": 1, "b": {"y": 2}, "c": [{"z": 3}, {"z": 4}]}, {"x": 5}]}`,
		},
		{
			name: "inline tables in arrays",
			toml: "points = [{x = 1, y = 2}, {x = 3}]\ngroups = [[{id = 1}], []]\n",
			json: `{"points": [{"x": 1, "y": 2}, {"x": 3}], "groups": [[{"id": 1}], []]}`,
		},
		{
			name: "quoted keys with dots",
			toml: "\"a.b\" = 1\nsite.\"google.com\" = true\n[\"x.y\".z]\nw = \"v\"\n",
			json: `{"a.b": 1, "site": {"google.com": true}, "x.y": {"z": {"w": "v"}}}`,
		},
		{
			name: "dates and times",
			toml: "odt = 1979-05-27T00:32:00.999999-07:00\nldt = 1979-05-27T07:32:00\nld = 1979-05-27\nlt = 07:32:00\nall = [1979-05-27T07:32:00Z, 1979-05-27, 07:32:00.5]\n",
			json: `{"odt": "1979-05-27T00:32:00.999999-07:00", "ldt": "1979-05-27T07:32:00", "ld": "1979-05-27", "lt": "07:32:00", "all": ["1979-05-27T07:32:00Z", "1979-05-27", "07:32:00.5"]}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			if err := GenKcl(&buf, "data.toml", tc.toml, &GenKclOptions{}); err != nil {
				t.Fatal(err)
			}
			result, err := kcl.Run("data.k", kcl.WithCode(buf.String()))
			if err != nil {
				t.Fatalf("%v\n%s", err, buf.String())
			}
			assert2.JSONEq(t, tc.json, result.GetRawJsonResult())
		})
	}
}
