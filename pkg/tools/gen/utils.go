// Copyright 2023 The KCL Authors. All rights reserved.

package gen

import (
	"encoding/json"
	"fmt"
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
	s := expr
	raw := strings.HasPrefix(s, "r") || strings.HasPrefix(s, "R")
	if raw {
		s = s[1:]
	}
	for _, quote := range []string{`"""`, `'''`, `"`, `'`} {
		if len(s) >= 2*len(quote) && strings.HasPrefix(s, quote) && strings.HasSuffix(s, quote) {
			if value, ok := unquoteKclString(s[len(quote):], quote, raw); ok {
				return value
			}
			return expr
		}
	}
	return expr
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
