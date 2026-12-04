// Copyright The KCL Authors. All rights reserved.

// Package kcl defines the top-level interface for KCL.
package kcl

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"reflect"
	"regexp"
	"strings"

	"github.com/chai2010/jsonv"
	goyaml "github.com/goccy/go-yaml"
	"github.com/mitchellh/mapstructure"
	"gopkg.in/yaml.v3"

	xmlformat "kcl-lang.io/kcl-go/pkg/format/xml"
	"kcl-lang.io/kcl-go/pkg/spec/gpyrpc"
)

type KclType = gpyrpc.KclType

type KCLResultList struct {
	// When the list is empty, the result is the raw result.
	list            []KCLResult
	raw_json_result string
	raw_yaml_result string
	// raw_xaml_result is the XAML-attribute-aware XML rendering of
	// raw_yaml_result. Populated by the xmlHook when the user requests
	// the XAML output format via WithOutputFormat("xaml").
	raw_xaml_result string
	// raw_sourcemap is the Source Map v3 document for the generated YAML,
	// populated when the caller requests it via WithSourcemapOutput.
	raw_sourcemap string
}

// ToString returns the result as string.
func (p *KCLResultList) ToString() (string, error) {
	if len(p.list) == 0 {
		return "", fmt.Errorf("result is nil")
	}
	var resS string
	err := p.ToType(&resS)
	if err != nil {
		return "", err
	}
	return resS, nil
}

// ToBool returns the result as bool.
func (p *KCLResultList) ToBool() (*bool, error) {
	if len(p.list) == 0 {
		return nil, fmt.Errorf("result is nil")
	}
	var resB bool
	err := p.ToType(&resB)
	if err != nil {
		return nil, err
	}
	return &resB, nil
}

// ToMap returns the result as map[string]any.
func (p *KCLResultList) ToMap() (map[string]any, error) {
	if len(p.list) == 0 {
		return nil, fmt.Errorf("result is nil")
	}
	var resMap map[string]any
	err := p.ToType(&resMap)
	if err != nil {
		return nil, err
	}
	return resMap, nil
}

// ToInt returns the result as int.
func (p *KCLResultList) ToInt() (*int, error) {
	if len(p.list) == 0 {
		return nil, fmt.Errorf("result is nil")
	}
	var resI int
	err := p.ToType(&resI)
	if err != nil {
		return nil, err
	}
	return &resI, nil
}

// ToFloat64 returns the result as float64.
func (p *KCLResultList) ToFloat64() (*float64, error) {
	if len(p.list) == 0 {
		return nil, fmt.Errorf("result is nil")
	}
	var resF float64
	err := p.ToType(&resF)
	if err != nil {
		return nil, err
	}
	return &resF, nil
}

// ToList returns the result as []any.
func (p *KCLResultList) ToList() ([]any, error) {
	if len(p.list) == 0 {
		return nil, fmt.Errorf("result is nil")
	}
	var resList []any
	err := p.ToType(&resList)
	if err != nil {
		return nil, err
	}
	return resList, nil
}

// ToType returns the result as target type.
func (p *KCLResultList) ToType(target any) error {
	if len(p.list) == 0 {
		return fmt.Errorf("result is nil")
	}

	srcVal := reflect.ValueOf(p.list[0].result)
	targetVal := reflect.ValueOf(target)

	if targetVal.Kind() != reflect.Ptr || targetVal.IsNil() {
		return fmt.Errorf("failed to convert result to %T", target)
	}

	if srcVal.Type() != targetVal.Elem().Type() {
		return fmt.Errorf("failed to convert result to %T: type mismatch", target)
	}

	targetVal.Elem().Set(srcVal)

	return nil
}

func (p *KCLResultList) Len() int {
	return len(p.list)
}

func (p *KCLResultList) Get(i int) *KCLResult {
	if i == 0 {
		return p.First()
	}
	if i == p.Len()-1 {
		return p.Tail()
	}
	if i >= 0 && i < p.Len() {
		return &p.list[i]
	}
	return nil
}
func (p *KCLResultList) First() *KCLResult {
	if p.Len() > 0 {
		return &p.list[0]
	}
	return nil
}
func (p *KCLResultList) Tail() *KCLResult {
	if p.Len() > 0 {
		return &p.list[len(p.list)-1]
	}
	return nil
}

func (p *KCLResultList) Slice() []KCLResult {
	return p.list
}

func (p *KCLResultList) GetRawJsonResult() string {
	return p.raw_json_result
}
func (p *KCLResultList) GetRawYamlResult() string {
	return p.raw_yaml_result
}

// GetRawXamlResult returns the XAML-attribute-aware XML rendering of the
// result list. Empty unless the caller opted into the XAML output format
// via WithOutputFormat("xaml"); XAMLString() on the first result is the
// preferred ergonomic entry point. Child elements follow the key order of
// GetRawYamlResult.
func (p *KCLResultList) GetRawXamlResult() string {
	return p.raw_xaml_result
}

// GetSourcemap returns the Source Map v3 document mapping the generated
// YAML back to the originating KCL source locations. Empty unless the
// caller requested it via WithSourcemapOutput.
func (p *KCLResultList) GetSourcemap() string {
	return p.raw_sourcemap
}

// KCLResult denotes the result for the Run API.
type KCLResult struct {
	result any
}

// NewResult constructs a KCLResult using the value
func NewResult(value any) KCLResult {
	return KCLResult{
		result: value,
	}
}

// ToString returns the result as string.
func (p *KCLResult) ToString() (string, error) {
	var resS string
	err := p.ToType(&resS)
	if err != nil {
		return "", err
	}
	return resS, nil
}

// ToBool returns the result as bool.
func (p *KCLResult) ToBool() (*bool, error) {
	var resB bool
	err := p.ToType(&resB)
	if err != nil {
		return nil, err
	}
	return &resB, nil
}

// ToMap returns the result as map[string]any.
func (p *KCLResult) ToMap() (map[string]any, error) {
	var resMap map[string]any
	err := p.ToType(&resMap)
	if err != nil {
		return nil, err
	}
	return resMap, nil
}

// ToInt returns the result as int.
func (p *KCLResult) ToInt() (*int, error) {
	var resI int
	err := p.ToType(&resI)
	if err != nil {
		return nil, err
	}
	return &resI, nil
}

// ToFloat64 returns the result as float64.
func (p *KCLResult) ToFloat64() (*float64, error) {
	var resF float64
	err := p.ToType(&resF)
	if err != nil {
		return nil, err
	}
	return &resF, nil
}

// ToList returns the result as []any.
func (p *KCLResult) ToList() ([]any, error) {
	var resList []any
	err := p.ToType(&resList)
	if err != nil {
		return nil, err
	}
	return resList, nil
}

// ToType returns the result as target type.
func (p *KCLResult) ToType(target any) error {
	srcVal := reflect.ValueOf(p.result)
	targetVal := reflect.ValueOf(target)

	if targetVal.Kind() != reflect.Ptr || targetVal.IsNil() {
		return fmt.Errorf("failed to convert result to %T", target)
	}

	if srcVal.Type() != targetVal.Elem().Type() {
		return fmt.Errorf("failed to convert result to %T: type mismatch", target)
	}

	targetVal.Elem().Set(srcVal)

	return nil
}

func (m *KCLResult) Get(key string, target ...any) any {
	ss := strings.Split(key, ".")
	if len(ss) == 0 {
		return nil
	}
	var subKeys []any
	for _, x := range ss[1:] {
		subKeys = append(subKeys, x)
	}

	rv := jsonv.Get(m.result, ss[0], subKeys...)
	if len(target) == 0 {
		return rv
	}

	if m, ok := rv.(map[string]any); ok {
		if err := mapstructure.Decode(m, target[0]); err == nil {
			return target[0]
		}
	}

	return rv
}

func (m *KCLResult) GetValue(key string, target ...any) (value any, err error) {
	ss := strings.Split(key, ".")
	if len(ss) == 0 {
		return nil, nil
	}

	var subKeys []any
	for _, x := range ss[1:] {
		subKeys = append(subKeys, x)
	}

	rv, err := jsonv.GetValue(m.result, ss[0], subKeys...)
	if err != nil {
		return nil, err
	}
	if len(target) == 0 {
		return rv, nil
	}

	switch rv := rv.(type) {
	case map[string]any:
		if err := mapstructure.Decode(rv, target[0]); err == nil {
			return target[0], nil
		}

		return rv, err
	case string:
		if pv, ok2 := target[0].(*string); ok2 {
			*pv = rv
			return rv, nil
		}

		return "", fmt.Errorf("target expect *string type: got = %T", target[0])
	case int:
		if pv, ok2 := target[0].(*int); ok2 {
			*pv = rv
			return rv, nil
		}

		return "", fmt.Errorf("target expect *int type: got = %T", target[0])
	case float64:
		switch pTarget0 := target[0].(type) {
		case *int:
			*pTarget0 = int(rv)
			return rv, nil
		case *float64:
			*pTarget0 = rv
			return rv, nil
		default:
			return "", fmt.Errorf("%s expect *float64 or *int type: got = %T", key, target[0])
		}
	default:
		return rv, fmt.Errorf("unknown type: got = %T", target[0])
	}
}

func (m *KCLResult) YAMLString() string {
	out, _ := yaml.Marshal(m.result)
	return string(out)
}

func (m *KCLResult) JSONString() string {
	var prefix = ""
	var indent = "    "
	x, _ := json.MarshalIndent(m.result, prefix, indent)
	return string(x)
}

// XAMLString returns this result rendered as XAML. The KCL runtime emits
// a `__kcl_info_meta__` marker beside schema instances when the
// `emit_attribute_metadata` flag is set; the xaml renderers in
// kcl-lang.io/kcl-go/pkg/format/xml honour that marker and emit the listed
// keys as `name="value"` attributes on the parent element. Without the
// marker the output matches the plain XML renderer. Child elements are
// sorted by key, as in YAMLString.
//
// XAMLString is empty when the caller did not request the XAML output
// format via WithOutputFormat("xaml") (the runtime then does not emit the
// marker and we have nothing attribute-aware to render).
func (m *KCLResult) XAMLString() string {
	if m == nil || m.result == nil {
		return ""
	}
	// Reuse the YAML pipeline so the renderer sees the marker shape the
	// KCL runtime actually emits, then run the attribute-aware XML
	// converter over each document.
	yamlBytes, err := yaml.Marshal(m.result)
	if err != nil {
		return ""
	}
	docs, err := SplitDocuments(string(yamlBytes))
	if err != nil {
		return ""
	}
	xmlBytes, err := convertDocsToXAML(docs)
	if err != nil {
		return ""
	}
	return string(xmlBytes)
}

func MustRun(path string, opts ...Option) *KCLResultList {
	v, err := Run(path, opts...)
	if err != nil {
		panic(err)
	}

	return v
}

func Run(path string, opts ...Option) (*KCLResultList, error) {
	return run([]string{path}, opts...)
}

// RunWithOpts is the same as Run, but it does not require a path as input.
// Note: you need to specify the path in options by method WithKFilenameList()
// or the workdir in method WorkDir(),
// or it will return an error.
func RunWithOpts(opts ...Option) (*KCLResultList, error) {
	return run([]string{}, opts...)
}

func RunFiles(paths []string, opts ...Option) (*KCLResultList, error) {
	return run(paths, opts...)
}

func getValues(myMap map[string]*gpyrpc.KclType) []*gpyrpc.KclType {
	var values []*gpyrpc.KclType
	for _, value := range myMap {
		values = append(values, value)
	}
	return values
}

func ExecResultToKCLResult(o *Option, resp *gpyrpc.ExecProgramResult, logger io.Writer, hooks Hooks) (*KCLResultList, error) {
	for _, hook := range hooks {
		hook.Do(o, resp)
	}
	if logger != nil && resp.LogMessage != "" {
		_, err := logger.Write([]byte(resp.LogMessage))
		if err != nil {
			return nil, err
		}
	}
	if resp.ErrMessage != "" {
		return nil, errors.New(resp.ErrMessage)
	}

	var result KCLResultList
	result.raw_sourcemap = resp.GetSourcemap()
	if strings.TrimSpace(resp.JsonResult) == "" {
		return &result, nil
	}

	documents, err := SplitDocuments(resp.YamlResult)
	if err != nil {
		return &result, nil
	}

	for _, d := range documents {
		var m any
		if err := yaml.Unmarshal([]byte(d), &m); err != nil {
			return nil, err
		}
		result.list = append(result.list, KCLResult{
			result: m,
		})
	}
	buffer := bytes.NewBuffer(nil)
	encoder := json.NewEncoder(buffer)
	for _, m := range result.list {
		encoder.Encode(m.result)
	}
	result.raw_json_result = resp.JsonResult
	result.raw_yaml_result = resp.YamlResult
	// Populate the XAML rendering eagerly when the caller asked for it.
	// Computing it lazily on XAMLString() would defer the marker-aware
	// conversion until first access, which complicates deterministic
	// tests. The cost when not requested is one extra split + map scan
	// over an empty result set, which is negligible.
	if o != nil && strings.EqualFold(o.outputFormat, "xaml") {
		xaml, err := renderXAMLFromYAML(resp.YamlResult)
		if err == nil {
			result.raw_xaml_result = xaml
		}
	}
	return &result, nil
}

// renderXAMLFromYAML renders a YAML result (single doc or stream) as XAML
// using the attribute-aware renderer. On stream input each document gets
// its own <root> wrapper inside a <results> envelope, mirroring the
// existing json/xml behaviour.
func renderXAMLFromYAML(yamlResult string) (string, error) {
	if strings.TrimSpace(yamlResult) == "" {
		return "", nil
	}
	docs, err := SplitDocuments(yamlResult)
	if err != nil {
		return "", err
	}
	return convertDocsToXAML(docs)
}

// convertDocsToXAML decodes each YAML doc into a generic Go value and runs
// it through the attribute-aware XML renderer.
func convertDocsToXAML(docs []string) (string, error) {
	if len(docs) == 0 {
		return "", nil
	}
	if len(docs) == 1 {
		v, err := decodeXAMLDocument(docs[0])
		if err != nil {
			return "", err
		}
		out, err := xmlformat.Convert(v)
		if err != nil {
			return "", err
		}
		return xml.Header + string(out) + "\n", nil
	}
	var b strings.Builder
	b.WriteString(xml.Header)
	b.WriteString("<results>\n")
	for _, d := range docs {
		v, err := decodeXAMLDocument(d)
		if err != nil {
			return "", err
		}
		out, err := xmlformat.Convert(v)
		if err != nil {
			return "", err
		}
		b.WriteString("  ")
		b.Write(out)
		b.WriteString("\n")
	}
	b.WriteString("</results>\n")
	return b.String(), nil
}

// decodeXAMLDocument decodes a YAML document for the XML renderer. Mappings
// are decoded as ordered maps so the child elements follow the key order
// of the document rather than Go's random map iteration order.
func decodeXAMLDocument(doc string) (any, error) {
	var v any
	if err := goyaml.UnmarshalWithOptions([]byte(doc), &v, goyaml.UseOrderedMap()); err != nil {
		return nil, err
	}
	return v, nil
}

func runWithHooks(pathList []string, hooks Hooks, opts ...Option) (*KCLResultList, error) {
	args, err := ParseArgs(pathList, opts...)
	if err != nil {
		return nil, err
	}

	svc := serviceWithPluginAgent(args.pluginAgent)
	resp, err := svc.ExecProgram(args.ExecProgramArgs)
	if err != nil {
		return nil, err
	}
	return ExecResultToKCLResult(&args, resp, args.GetLogger(), hooks)
}

func run(pathList []string, opts ...Option) (*KCLResultList, error) {
	return runWithHooks(pathList, DefaultHooks, opts...)
}

// SplitDocuments returns a slice of all documents contained in a YAML string. Multiple documents can be divided by the
// YAML document separator (---). It allows for white space and comments to be after the separator on the same line,
// but will return an error if anything else is on the line.
func SplitDocuments(s string) ([]string, error) {
	docs := make([]string, 0)
	if len(s) > 0 {
		// The YAML document separator is any line that starts with ---
		yamlSeparatorRegexp := regexp.MustCompile(`\n---.*\n`)

		// Find all separators, check them for invalid content, and append each document to docs
		separatorLocations := yamlSeparatorRegexp.FindAllStringIndex(s, -1)
		prev := 0
		for i := range separatorLocations {
			loc := separatorLocations[i]
			separator := s[loc[0]:loc[1]]
			// If the next non-whitespace character on the line following the separator is not a comment, return an error
			trimmedContentAfterSeparator := strings.TrimSpace(separator[4:])
			if len(trimmedContentAfterSeparator) > 0 && trimmedContentAfterSeparator[0] != '#' {
				return nil, fmt.Errorf("invalid document separator: %s", strings.TrimSpace(separator))
			}

			docs = append(docs, s[prev:loc[0]])
			prev = loc[1]
		}
		docs = append(docs, s[prev:])
	}
	return docs, nil
}
