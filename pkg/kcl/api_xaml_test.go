// Copyright The KCL Authors. All rights reserved.

package kcl

import (
	"strings"
	"testing"

	assert2 "github.com/stretchr/testify/assert"
)

const xamlCode = `
schema TextView:
    @info(type="attr")
    "android:id": str
    @info(type="attr")
    "android:text": str
    hint?: str

schema LinearLayout:
    @info(type="attr")
    "android:orientation": str
    view: TextView

layout = LinearLayout {
    "android:orientation" = "vertical"
    view = TextView {
        "android:id" = "@+id/username"
        "android:text" = "用户名"
        hint = "enter"
    }
}
`

// TestRunXAMLOutput runs a program through the embedded runtime and checks
// that WithOutputFormat("xaml") renders the attributes decorated with
// `@info(type="attr")` as XML attributes of their own schema instance.
func TestRunXAMLOutput(t *testing.T) {
	result, err := Run("main.k", WithCode(xamlCode), WithOutputFormat("xaml"))
	if err != nil {
		t.Fatal(err)
	}
	expect := `<?xml version="1.0" encoding="UTF-8"?>` + "\n" +
		`<root><layout android:orientation="vertical">` +
		`<view android:id="@+id/username" android:text="用户名"><hint>enter</hint></view>` +
		`</layout></root>` + "\n"
	assert2.Equal(t, expect, result.GetRawXamlResult())
	assert2.Equal(t, expect, result.First().XAMLString())
}

// TestRunEmitAttributeMetadata checks that the runtime only adds the
// `__kcl_info_meta__` marker to the JSON/YAML results on request, so the
// default output stays unchanged.
func TestRunEmitAttributeMetadata(t *testing.T) {
	result, err := Run("main.k", WithCode(xamlCode))
	if err != nil {
		t.Fatal(err)
	}
	assert2.False(t, strings.Contains(result.GetRawYamlResult(), "__kcl_info_meta__"), result.GetRawYamlResult())
	assert2.Equal(t, "", result.GetRawXamlResult())

	result, err = Run("main.k", WithCode(xamlCode), WithEmitAttributeMetadata(true))
	if err != nil {
		t.Fatal(err)
	}
	layout, ok := result.First().Get("layout").(map[string]any)
	if !assert2.True(t, ok, result.GetRawYamlResult()) {
		return
	}
	assert2.Equal(t, []any{"android:orientation"}, layout["__kcl_info_meta__"])
	view, ok := layout["view"].(map[string]any)
	if !assert2.True(t, ok, result.GetRawYamlResult()) {
		return
	}
	assert2.Equal(t, []any{"android:id", "android:text"}, view["__kcl_info_meta__"])
	assert2.True(t, strings.Contains(result.GetRawJsonResult(), "__kcl_info_meta__"), result.GetRawJsonResult())
	// The XAML rendering is only computed when the XAML format is requested.
	assert2.Equal(t, "", result.GetRawXamlResult())
}
