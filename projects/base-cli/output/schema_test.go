package output

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
)

type schemaBase struct {
	Created string `json:"created"`
}

type schemaHidden struct {
	Secret string `json:"secret"`
}

type schemaTagged struct {
	Inner string `json:"inner"`
}

type schemaRecord struct {
	schemaBase
	*schemaHidden
	Nested     schemaTagged `json:"nested"`
	ID         string       `json:"id"`
	Opt        string       `json:"opt,omitempty"`
	Skipped    string       `json:"-"`
	Dash       string       `json:"-,"`
	Untagged   string
	unexported string
}

// unexported is set here only so the field counts as used; encoding/json
// never emits it, which is what TestTypeFields checks.
var _ = schemaRecord{unexported: "never encoded"}

func TestTypeFields(t *testing.T) {
	tests := []struct {
		name string
		typ  reflect.Type
		want []string
	}{
		{name: "struct follows encoding/json", typ: reflect.TypeOf(schemaRecord{}),
			want: []string{"created", "secret", "nested", "id", "opt", "-", "Untagged"}},
		{name: "map has no schema", typ: reflect.TypeOf(map[string]any{}), want: nil},
		{name: "scalar has no schema", typ: reflect.TypeOf(0), want: nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := typeFields(tt.typ)
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("typeFields(%v) = %v, want %v", tt.typ, got, tt.want)
			}
		})
	}
}

func TestElementType(t *testing.T) {
	want := reflect.TypeOf(widget{})
	tests := []struct {
		name  string
		value any
	}{
		{name: "struct", value: widget{}},
		{name: "pointer", value: &widget{}},
		{name: "slice", value: []widget{}},
		{name: "slice of pointers", value: []*widget{}},
		{name: "pointer to slice", value: &[]widget{}},
		{name: "array", value: [1]widget{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := elementType(reflect.TypeOf(tt.value)); got != want {
				t.Errorf("elementType(%T) = %v, want %v", tt.value, got, want)
			}
		})
	}
}

func TestKnownFieldNames(t *testing.T) {
	tests := []struct {
		name    string
		columns []Column
		extra   []string
		value   any
		records []map[string]any
		want    map[string]string
	}{
		{name: "nothing known", want: map[string]string{}},
		{name: "records only", records: []map[string]any{{"Dynamic": 1}},
			want: map[string]string{"dynamic": "Dynamic"}},
		{name: "struct slice has its type fields", value: []widget{},
			want: map[string]string{"id": "id", "name": "name", "updated": "updated", "tags": "tags",
				"active": "active", "count": "count", "extra": "extra"}},
		{name: "columns and extras come first", columns: []Column{{Field: "displayName"}},
			extra: []string{"Owner"}, records: []map[string]any{{"displayname": "a"}},
			want: map[string]string{"displayname": "displayName", "owner": "Owner"}},
		{name: "column spelling beats a later clash", columns: []Column{{Field: "ID"}},
			extra: []string{"id"}, value: []widget{}, want: map[string]string{"id": "ID", "name": "name",
				"updated": "updated", "tags": "tags", "active": "active", "count": "count", "extra": "extra"}},
		{name: "record clash keeps a stable spelling", records: []map[string]any{{"Key": 1}, {"key": 2}},
			want: map[string]string{"key": "Key"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := knownFieldNames(tt.columns, tt.extra, tt.value, tt.records)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("knownFieldNames() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestKnownFieldsText proves the error's list is sorted, names each field
// once, and says so when there is nothing to list.
func TestKnownFieldsText(t *testing.T) {
	tests := []struct {
		name  string
		known map[string]string
		want  string
	}{
		{name: "empty says there are none", known: map[string]string{}, want: noFieldsAvailable},
		{name: "sorted by spelling", known: map[string]string{"b": "b", "a": "Alpha", "c": "c"},
			want: knownFieldsLead + "Alpha, b, c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := knownFieldsText(tt.known); got != tt.want {
				t.Errorf("knownFieldsText() = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestRender_FieldsOnEmptyResult proves a --fields selection valid for the
// element type renders an empty result instead of failing, for every shape
// the result can take.
func TestRender_FieldsOnEmptyResult(t *testing.T) {
	tests := []struct {
		name     string
		value    any
		json     bool
		item     bool
		wantOut  string
		wantHead string
	}{
		{name: "empty slice json", value: []widget{}, json: true, wantOut: "[]\n"},
		{name: "nil slice json", value: []widget(nil), json: true, wantOut: "[]\n"},
		{name: "empty pointer slice json", value: []*widget{}, json: true, wantOut: "[]\n"},
		{name: "empty slice table", value: []widget{}, wantHead: "COUNT"},
		{name: "empty slice item", value: []widget{}, item: true, wantOut: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			r := &Renderer{Out: &buf, JSON: tt.json, Fields: []string{"Count", "id"}}
			var err error
			if tt.item {
				err = r.RenderItem(tt.value, widgetColumns)
			} else {
				err = r.Render(tt.value, widgetColumns)
			}
			if err != nil {
				t.Fatalf("render: %v", err)
			}
			if tt.wantHead != "" {
				if !strings.Contains(strings.ToUpper(buf.String()), tt.wantHead) {
					t.Errorf("output = %q, want a %s heading", buf.String(), tt.wantHead)
				}
				return
			}
			if buf.String() != tt.wantOut {
				t.Errorf("output = %q, want %q", buf.String(), tt.wantOut)
			}
		})
	}
}

// TestRender_FieldsOmittedFromEveryRow proves an omitempty field absent from
// every record is still selectable, rendering as null.
func TestRender_FieldsOmittedFromEveryRow(t *testing.T) {
	var buf bytes.Buffer
	r := &Renderer{Out: &buf, JSON: true, Fields: []string{"id", "extra"}}
	if err := r.Render([]widget{{ID: "w1"}}, widgetColumns); err != nil {
		t.Fatalf("Render: %v", err)
	}
	if got, want := buf.String(), `[{"id":"w1","extra":null}]`+"\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

// TestRender_UnknownFieldOnEmptyResult proves an empty result still rejects
// a field its element type does not have.
func TestRender_UnknownFieldOnEmptyResult(t *testing.T) {
	r := &Renderer{Out: &bytes.Buffer{}, JSON: true, Fields: []string{"bogus"}}
	err := r.Render([]widget{}, widgetColumns)
	if err == nil || !strings.Contains(err.Error(), `unknown field "bogus"`) {
		t.Fatalf("err = %v, want an unknown field error", err)
	}
}
