package gen

import (
	"encoding/json"
	"strings"
	"testing"

	assert2 "github.com/stretchr/testify/assert"
	kcl "kcl-lang.io/kcl-go"
)

// TestFormatNameEvaluates checks that the keys written by formatName are
// valid KCL and evaluate to the original key.
func TestFormatNameEvaluates(t *testing.T) {
	for _, name := range []string{
		"name",
		"if",
		"a-b",
		"127.0.0.1",
		`a"b`,
		`a\b`,
		`a\\b`,
		`C:\`,
		"${HOME}",
		"a${b}c",
		"$5",
		"new\nline",
		"tab\there",
		"cr\rlf",
		"nul\x00",
		"é 日本 😀",
		"",
	} {
		t.Run(name, func(t *testing.T) {
			code := "{" + formatName(name) + " = 1}"
			result, err := kcl.Run("main.k", kcl.WithCode(code))
			if err != nil {
				t.Fatalf("%s: %v", code, err)
			}
			var got map[string]int
			if err := json.Unmarshal([]byte(result.GetRawJsonResult()), &got); err != nil {
				t.Fatal(err)
			}
			assert2.Equal(t, map[string]int{name: 1}, got, code)
		})
	}
}

// TestFormatComment checks that formatComment writes each line of a text as a
// KCL comment line.
func TestFormatComment(t *testing.T) {
	for _, tc := range []struct {
		text string
		want string
	}{
		{text: "A const.\n", want: "# A const."},
		{text: "A const\non two lines.", want: "# A const\n# on two lines."},
		{text: "A const.\n\nMore.\n", want: "# A const.\n#\n# More."},
		{text: "A const.\r\nMore.\r\n", want: "# A const.\n# More."},
		{text: "Indented:\n\tcode\n", want: "# Indented:\n# \tcode"},
	} {
		got := formatComment(tc.text)
		assert2.Equal(t, tc.want, got, tc.text)
		// The comment is valid KCL in front of a statement.
		if _, err := kcl.Run("main.k", kcl.WithCode(got+"\na = 1\n")); err != nil {
			t.Errorf("%q: %v", got, err)
		}
	}
}

// TestFormatValueStringEvaluates checks that the strings written by
// formatValue are valid KCL and evaluate to the original string, and that
// the readable raw triple-quoted form is kept where it can be.
func TestFormatValueStringEvaluates(t *testing.T) {
	for _, tc := range []struct {
		value   string
		wantRaw bool
	}{
		{value: "hello"},
		{value: ""},
		{value: `^\d+(\.\d+)?$`, wantRaw: true},
		{value: "set -e\necho \"$HOME\"\n", wantRaw: true},
		{value: `\\server\share\\`, wantRaw: true},
		{value: "${HOME}/bin", wantRaw: true},
		{value: `"leading quote`, wantRaw: true},
		// Written as a double-quoted string with escapes.
		{value: "tab\there"},
		{value: `a\"b`},
		{value: `C:\Program Files\App\`},
		{value: `a\\\`},
		{value: `say "hi"`},
		{value: `"`},
		{value: `""`},
		{value: `"""Summary."""`},
		{value: `a """ b`},
		{value: "line 1\r\nline 2"},
		{value: "ding\a"},
		{value: "nul\x00"},
		{value: "${HOME}\\"},
		{value: "é 日本 😀"},
	} {
		t.Run(tc.value, func(t *testing.T) {
			literal := formatValue(tc.value)
			assert2.Equal(t, tc.wantRaw, strings.HasPrefix(literal, `r"""`), literal)
			result, err := kcl.Run("main.k", kcl.WithCode("value = "+literal))
			if err != nil {
				t.Fatalf("value = %s: %v", literal, err)
			}
			var got map[string]string
			if err := json.Unmarshal([]byte(result.GetRawJsonResult()), &got); err != nil {
				t.Fatal(err)
			}
			assert2.Equal(t, tc.value, got["value"], literal)
		})
	}
}
