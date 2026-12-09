package gen

import (
	"io"
	"math"
	"sort"
	"time"

	"kcl-lang.io/kcl-go/pkg/3rdparty/toml"
	"kcl-lang.io/kcl-go/pkg/source"
)

func (k *kclGenerator) genKclFromToml(w io.Writer, filename string, src any) error {
	code, err := source.ReadSource(filename, src)
	if err != nil {
		return err
	}
	var mapping map[string]any
	meta, err := toml.Decode(string(code), &mapping)
	if err != nil {
		return err
	}
	// convert to kcl
	result := newTomlConverter(meta.Keys()).convertTable(nil, mapping)

	// generate kcl code
	return k.genKcl(w, kclFile{Config: []config{
		{Data: result},
	}})
}

// tomlConverter converts the values decoded from a TOML document to KCL
// data, keeping the keys of every table in the order of the document.
type tomlConverter struct {
	// order maps the key of every value and table of the document to the
	// position where it first appears. Keys are written with toml.Key.String,
	// which quotes the parts that contain dots, so `a."b.c"` and `a.b.c` are
	// different keys. The tables of an array of tables share the key of the
	// array, e.g. `products.name` for the `name` of every `[[products]]`.
	order map[string]int
}

func newTomlConverter(keys []toml.Key) *tomlConverter {
	order := make(map[string]int)
	for _, key := range keys {
		// Record every prefix too: a table that is only defined by a longer
		// key, like `a` and `a.b` in `[a.b.c]`, has no key of its own.
		for i := 1; i <= len(key); i++ {
			s := key[:i].String()
			if _, ok := order[s]; !ok {
				order[s] = len(order)
			}
		}
	}
	return &tomlConverter{order: order}
}

// convertTable converts the TOML table whose key is key. The decoder returns
// tables as Go maps, so the entries are sorted by their position in the
// document. The tables of an array share their keys, so their entries are in
// the order in which each key first appears in the array.
func (c *tomlConverter) convertTable(key toml.Key, table map[string]any) []data {
	type entry struct {
		name string
		key  toml.Key
		pos  int
	}
	entries := make([]entry, 0, len(table))
	for name := range table {
		// The full slice expression makes append copy key, so that the
		// entries don't share one backing array.
		childKey := append(key[:len(key):len(key)], name)
		pos, ok := c.order[childKey.String()]
		if !ok {
			// The decoder records every key it sets, so this is not
			// expected; sorting such keys by name keeps the output stable.
			pos = math.MaxInt
		}
		entries = append(entries, entry{name: name, key: childKey, pos: pos})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].pos != entries[j].pos {
			return entries[i].pos < entries[j].pos
		}
		return entries[i].name < entries[j].name
	})
	result := make([]data, 0, len(entries))
	for _, e := range entries {
		result = append(result, data{
			Key:   e.name,
			Value: c.convertValue(e.key, table[e.name]),
		})
	}
	return result
}

// convertValue converts the TOML value whose key is key.
func (c *tomlConverter) convertValue(key toml.Key, value any) any {
	switch v := value.(type) {
	case map[string]any:
		return c.convertTable(key, v)
	case []map[string]any:
		// An array of tables: `[[key]]`.
		values := make([]any, 0, len(v))
		for _, table := range v {
			values = append(values, c.convertTable(key, table))
		}
		return values
	case []any:
		// An array, which can hold inline tables and other arrays. Their
		// keys don't include the index, e.g. `a.b` for `a = [{b = 1}]`.
		values := make([]any, 0, len(v))
		for _, item := range v {
			values = append(values, c.convertValue(key, item))
		}
		return values
	case time.Time:
		return formatTomlDatetime(v)
	default:
		return value
	}
}

// formatTomlDatetime formats a TOML offset datetime, local datetime, local
// date or local time the way TOML writes it, e.g. `1979-05-27T07:32:00Z` or
// `07:32:00`. KCL has no date or time type, so they are imported as strings.
//
// The decoder parses the local types in the fixed time zones named below,
// see pkg/3rdparty/toml/internal/tz.go. They are formatted in that zone, which
// keeps the wall clock as written whatever the time zone of the machine is.
func formatTomlDatetime(t time.Time) string {
	switch t.Location().String() {
	case "datetime-local":
		return t.Format("2006-01-02T15:04:05.999999999")
	case "date-local":
		return t.Format(time.DateOnly)
	case "time-local":
		return t.Format("15:04:05.999999999")
	default:
		return t.Format(time.RFC3339Nano)
	}
}
