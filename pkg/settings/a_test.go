// Copyright The KCL Authors. All rights reserved.

package settings

import (
	"strings"
	"testing"
)

func TestLoadFile(t *testing.T) {
	f, err := LoadFile("../../testdata/app0/kcl.yaml", nil)
	if err != nil {
		t.Fatal(err)
	}

	f.To_ExecProgramArgs()
	_ = f
}

func _TestLoadFile_testFormat(t *testing.T) {
	// kcl_options: -D key1=val -D key2=2 -D key3=4.4 -D key4=[1,2,3] -D key5={'key':'value'} -S app.value
	f, err := LoadFile("../../../test/grammar/option/complex_type_option/settings.yaml", nil)
	if err != nil {
		t.Fatal(err)
	}

	f.To_ExecProgramArgs()
	_ = f
}

func TestLoadFile_xtype(t *testing.T) {
	_, err := LoadFile("settings.yaml", "")
	if err != nil {
		t.Fatal(err)
	}
	_, err = LoadFile("settings.yaml", strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	_, err = LoadFile("settings.yaml", []byte(""))
	if err != nil {
		t.Fatal(err)
	}
}

func TestOptionValues(t *testing.T) {
	tests := []struct{ name, value, expected string }{
		{"alias", "*base", `{"cpu":1,"mem":2}`},
		{"nested alias", "{z: *base, a: [*base]}", `{"z":{"cpu":1,"mem":2},"a":[{"cpu":1,"mem":2}]}`},
		{"scalar alias", "{a: *num}", `{"a":1.5}`},
		{"merge", "{z: 0, <<: *base, cpu: 3}", `{"z":0,"mem":2,"cpu":3}`},
		{"merge list", "{<<: [*other, *base]}", `{"cpu":9,"mem":2}`},
		{"null", "null", "null"},
		{"empty", "", "null"},
		{"date", "2026-01-02", "2026-01-02"},
		{"date alias", "*date", "2026-01-02"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := LoadFile("kcl.yaml", `
base: &base {cpu: 1, mem: 2}
other: &other {cpu: 9}
num: &num 1.5
date: &date 2026-01-02
kcl_options:
- key: x
  value: `+tt.value)
			if err != nil {
				t.Fatal(err)
			}
			got := f.To_ExecProgramArgs().Args[0].Value
			tAssert(t, got == tt.expected, "expected", tt.expected, "got", got)
		})
	}
}

func tAssert(t *testing.T, ok bool, a ...any) {
	if !ok {
		t.Helper()
		t.Fatal(a...)
	}
}
