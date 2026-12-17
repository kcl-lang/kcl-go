package gen

import (
	"encoding/json"
	"testing"

	assert2 "github.com/stretchr/testify/assert"
	kcl "kcl-lang.io/kcl-go"
)

func TestKclStringValue(t *testing.T) {
	for _, tc := range []struct {
		literal string
		value   string
	}{
		{literal: `"use ports"`, value: "use ports"},
		{literal: `""`, value: ""},
		{literal: `'use "ports"'`, value: `use "ports"`},
		{literal: `"it\'s \"ports\""`, value: `it's "ports"`},
		{literal: `"a\tb\\c\101\x41\u00e9"`, value: "a\tb\\cAA\u00e9"},
		{literal: `"\d"`, value: `\d`},
		{literal: "\"\"\"multi\nline \"quoted\" \"\"\"", value: "multi\nline \"quoted\" "},
		{literal: "'''multi\\\nline'''", value: "multiline"},
		{literal: `r"\d+"`, value: `\d+`},
		{literal: `R'a\'b'`, value: `a\'b`},
	} {
		t.Run(tc.literal, func(t *testing.T) {
			assert2.Equal(t, tc.value, kclStringValue(tc.literal))
			// The KCL runtime agrees with the expected value.
			result, err := kcl.Run("main.k", kcl.WithCode("value = "+tc.literal))
			if err != nil {
				t.Fatal(err)
			}
			assert2.Equal(t, tc.value, result.First().Get("value"))
		})
	}

	// Other expressions are returned unchanged.
	for _, expr := range []string{"", "True", "1.16", "reason", `"a" + "b"`, `'a"`, `"a\"`, `r"a\"`, `"""a""""`} {
		assert2.Equal(t, expr, kclStringValue(expr))
	}
}

func TestKclLiteralValue(t *testing.T) {
	for _, tc := range []struct {
		literal string
		json    string
	}{
		{literal: `"TCP"`, json: `"TCP"`},
		{literal: `'it\'s'`, json: `"it's"`},
		{literal: `r"\d+"`, json: `"\\d+"`},
		{literal: `True`, json: `true`},
		{literal: `False`, json: `false`},
		{literal: `80`, json: `80`},
		{literal: `-1.5`, json: `-1.5`},
		{literal: `9007199254740993`, json: `9007199254740993`},
		{literal: `2Gi`, json: `2147483648`},
		{literal: `10k`, json: `10000`},
		{literal: `100m`, json: `0.1`},
		{literal: `[]`, json: `[]`},
		{literal: `["a", "b"]`, json: `["a","b"]`},
		{literal: `{"a": {"b": [1, 2]}}`, json: `{"a":{"b":[1,2]}}`},
	} {
		t.Run(tc.literal, func(t *testing.T) {
			value, ok := kclLiteralValue(tc.literal)
			assert2.True(t, ok)
			got, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			assert2.Equal(t, tc.json, string(got))
			// The KCL runtime agrees with the expected value.
			result, err := kcl.Run("main.k", kcl.WithCode("value = "+tc.literal))
			if err != nil {
				t.Fatal(err)
			}
			assert2.JSONEq(t, `{"value": `+tc.json+`}`, result.GetRawJsonResult())
		})
	}

	for _, expr := range []string{
		"", "None", "Undefined", "name", "name.first", "1 + 2", "10x", `"a" + "b"`, `"https://${host}"`,
		`["${host}"]`, `[host]`, `{a = 1}`, `Port {port = 80}`, `[i for i in [1, 2]]`, "lambda x: int -> int {\n    x\n}",
	} {
		_, ok := kclLiteralValue(expr)
		assert2.False(t, ok, expr)
	}
}
