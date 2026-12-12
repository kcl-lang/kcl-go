package gen

import (
	"errors"
	"testing"

	"github.com/goccy/go-yaml"
	assert2 "github.com/stretchr/testify/assert"
)

type failingMarshaler struct{}

func (failingMarshaler) MarshalKcl() ([]byte, error) {
	return nil, errors.New("cannot marshal")
}

func TestMarshalReturnsNestedValueErrors(t *testing.T) {
	tests := []struct {
		name  string
		input any
	}{
		{name: "map", input: map[string]any{"a": func() {}}},
		{name: "yaml.MapSlice value", input: yaml.MapSlice{{Key: "a", Value: func() {}}}},
		{name: "yaml.MapSlice key", input: yaml.MapSlice{{Key: func() {}, Value: 1}}},
		{name: "yaml.MapSlice marshaler", input: yaml.MapSlice{{Key: "a", Value: failingMarshaler{}}}},
		{name: "ordered data", input: []data{{Key: "a", Value: func() {}}}},
		{name: "ordered data marshaler", input: []data{{Key: "a", Value: failingMarshaler{}}}},
		{
			name:  "nested yaml.MapSlice",
			input: yaml.MapSlice{{Key: "a", Value: yaml.MapSlice{{Key: "b", Value: func() {}}}}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, err := Marshal(tt.input)
			assert2.Error(t, err)
			assert2.Empty(t, out)
		})
	}
}
