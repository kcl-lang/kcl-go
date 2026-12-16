// Copyright 2023 The KCL Authors. All rights reserved.

package gen

import (
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

var _ = assert
var _ = assertf

func assert(ok bool, a ...any) {
	if !ok {
		panic(fmt.Sprint(a...))
	}
}

func assertf(ok bool, format string, a ...any) {
	if !ok {
		panic(fmt.Sprintf(format, a...))
	}
}

func jsonString(p any) string {
	x, err := json.MarshalIndent(p, "", "    ")
	if err != nil {
		return ""
	}
	return string(x)
}

// getSortedKeys returns the keys sorted in alphabetical order of a map.
func getSortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// kclStringValue returns the value of a KCL string literal written as in the
// source code, e.g. `"use Server"`, `'1.0'`, `"""a\nb"""` or `r"\d+"`. Any
// other expression, e.g. a variable name or a number, is returned unchanged.
func kclStringValue(expr string) string {
	if value, ok := unquoteKclLiteral(expr); ok {
		return value
	}
	return expr
}

// kclUnits maps the unit suffixes of KCL numbers, e.g. 10Mi, to their values.
var kclUnits = map[string]float64{
	"n": 1e-9, "u": 1e-6, "m": 1e-3, "k": 1e3, "K": 1e3, "M": 1e6, "G": 1e9, "T": 1e12, "P": 1e15,
	"Ki": 1 << 10, "Mi": 1 << 20, "Gi": 1 << 30, "Ti": 1 << 40, "Pi": 1 << 50,
}

var kclUnitNumberRegexp = regexp.MustCompile(`^([0-9]+)([a-zA-Z]+)$`)

// kclLiteralValue returns the JSON value of a KCL literal written as in the
// source code: a string, a bool, a number with or without a unit, or a list
// or dict that is also valid JSON, e.g. `["a", "b"]`. It returns false for
// any other expression, e.g. a variable name, a schema instance or a string
// interpolation, which have no value without running the code.
func kclLiteralValue(expr string) (any, bool) {
	switch expr {
	case "True":
		return true, true
	case "False":
		return false, true
	}
	if strings.Contains(expr, "${") {
		return nil, false
	}
	if value, ok := unquoteKclLiteral(expr); ok {
		return value, true
	}
	if m := kclUnitNumberRegexp.FindStringSubmatch(expr); m != nil {
		number, err := strconv.ParseFloat(m[1], 64)
		unit, ok := kclUnits[m[2]]
		return number * unit, ok && err == nil
	}
	if !json.Valid([]byte(expr)) {
		return nil, false
	}
	var value any
	// Keep the numbers as they are written.
	decoder := json.NewDecoder(strings.NewReader(expr))
	decoder.UseNumber()
	if err := decoder.Decode(&value); err != nil {
		return nil, false
	}
	return value, true
}

// unquoteKclLiteral returns the value of a KCL string literal, or false if
// expr is any other expression.
func unquoteKclLiteral(expr string) (string, bool) {
	s := expr
	raw := strings.HasPrefix(s, "r") || strings.HasPrefix(s, "R")
	if raw {
		s = s[1:]
	}
	for _, quote := range []string{`"""`, `'''`, `"`, `'`} {
		if len(s) >= 2*len(quote) && strings.HasPrefix(s, quote) && strings.HasSuffix(s, quote) {
			return unquoteKclString(s[len(quote):], quote, raw)
		}
	}
	return "", false
}

// unquoteKclString returns the value of a KCL string literal delimited by
// quote, given the rest of the literal after its opening quote. The escape
// sequences are decoded unless the literal is raw. It returns false if the
// literal doesn't end at the end of rest, e.g. for `"a" + "b"`.
func unquoteKclString(rest, quote string, raw bool) (string, bool) {
	var b strings.Builder
	for len(rest) > 0 && !strings.HasPrefix(rest, quote) {
		if rest[0] != '\\' || len(rest) == 1 {
			b.WriteByte(rest[0])
			rest = rest[1:]
			continue
		}
		switch {
		case raw:
			// A raw literal keeps its escape sequences, but an escaped
			// quote doesn't end it.
			b.WriteString(rest[:2])
			rest = rest[2:]
		case rest[1] == '\n':
			// A backslash at the end of a line continues the line.
			rest = rest[2:]
		case rest[1] == '\'' || rest[1] == '"':
			b.WriteByte(rest[1])
			rest = rest[2:]
		default:
			value, _, tail, err := strconv.UnquoteChar(rest, 0)
			if err != nil {
				// Like Python, keep an unknown escape sequence as it is.
				b.WriteString(rest[:2])
				rest = rest[2:]
				continue
			}
			b.WriteRune(value)
			rest = tail
		}
	}
	return b.String(), rest == quote
}
