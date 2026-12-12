package output

import (
	"reflect"
	"sort"
	"strings"
)

// jsonTagKey is the struct tag encoding/json reads field names from.
const jsonTagKey = "json"

// knownFieldNames is every field --fields may name for a result, keyed by its
// lower-cased name (--fields is case-insensitive) and mapped to the spelling
// to show for it. The sources are, in precedence order: the declared columns,
// the renderer's KnownFields, the names value's Go type would encode, and the
// keys present in its records. The first spelling seen wins, so a name that
// appears in several sources is shown once, in the spelling of the earliest.
//
// The type matters because the records alone under-report — an empty
// collection has no records at all, and an omitempty field absent from every
// row leaves no key — so a valid field would otherwise be rejected only when
// the data happened to lack it.
func knownFieldNames(columns []Column, extra []string, value any, records []map[string]any) map[string]string {
	known := make(map[string]string)
	for _, col := range columns {
		addKnownField(known, col.Field)
	}
	for _, name := range extra {
		addKnownField(known, name)
	}
	if value != nil {
		for _, name := range typeFields(elementType(reflect.TypeOf(value))) {
			addKnownField(known, name)
		}
	}
	for _, name := range recordKeys(records) {
		addKnownField(known, name)
	}
	return known
}

// addKnownField records name under its lower-cased key unless that key is
// already known, so the earliest spelling is kept.
func addKnownField(known map[string]string, name string) {
	key := strings.ToLower(name)
	if _, seen := known[key]; !seen {
		known[key] = name
	}
}

// recordKeys lists every key the records carry, sorted, so that when two keys
// differ only in case the spelling chosen does not depend on map iteration.
func recordKeys(records []map[string]any) []string {
	var keys []string
	for _, record := range records {
		for name := range record {
			keys = append(keys, name)
		}
	}
	sort.Strings(keys)
	return keys
}

// elementType unwraps pointers and one level of slice or array to the type a
// single record is encoded from, so both a []T and a *T resolve to T.
func elementType(t reflect.Type) reflect.Type {
	t = derefType(t)
	if t.Kind() == reflect.Slice || t.Kind() == reflect.Array {
		t = derefType(t.Elem())
	}
	return t
}

// derefType strips any number of pointer levels.
func derefType(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

// typeFields lists the JSON object keys encoding/json would emit for a value
// of type t, following the same rules it does: exported fields only, the json
// tag's name when set, "-" skipped, and untagged embedded structs flattened
// into their parent. A non-struct type — a map, an interface — has no static
// schema and yields nothing.
func typeFields(t reflect.Type) []string {
	if t.Kind() != reflect.Struct {
		return nil
	}
	names := make([]string, 0, t.NumField())
	for i := range t.NumField() {
		names = append(names, structFieldNames(t.Field(i))...)
	}
	return names
}

// structFieldNames is the key, or for an untagged embedded struct the keys,
// that one struct field contributes to its parent's JSON object.
func structFieldNames(field reflect.StructField) []string {
	tag := field.Tag.Get(jsonTagKey)
	if tag == "-" {
		return nil
	}
	name, _, _ := strings.Cut(tag, ",")
	if field.Anonymous && name == "" {
		if embedded := derefType(field.Type); embedded.Kind() == reflect.Struct {
			return typeFields(embedded)
		}
	}
	if !field.IsExported() {
		return nil
	}
	if name == "" {
		name = field.Name
	}
	return []string{name}
}
