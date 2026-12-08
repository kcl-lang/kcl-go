package gen

import (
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
