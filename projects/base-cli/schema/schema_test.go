package schema

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/duplicateguid/base-cli/projects/base-cli/config"
	"github.com/duplicateguid/base-cli/projects/base-cli/schema/testdata/other"
	"github.com/invopop/jsonschema"
)

type server struct {
	Host string `yaml:"host" jsonschema:"required"`
	Port int    `yaml:"port,omitempty"`
}

type sample struct {
	Server server `yaml:"server_block"`
	KeyB   string `yaml:"KeyB" jsonschema:"enum=a,enum=b"`
	Hidden string `yaml:"-"`
}

// Server clashes by name with other.Server.
type Server struct {
	Address string `yaml:"address"`
}

type clashing struct {
	Local    Server       `yaml:"local"`
	Imported other.Server `yaml:"imported"`
}

type Common struct {
	Timeout time.Duration `yaml:"timeout"`
}

type inlined struct {
	Common  `yaml:",inline"`
	Retries []time.Duration `yaml:"retries"`
}

type named struct {
	*Common `yaml:"common"`
}

type untagged struct {
	Common
}

type nestedUntagged struct {
	untagged `yaml:",inline"`
}

// definition returns the named definition of the schema generated for sample.
func definition(t *testing.T, s *jsonschema.Schema, name string) *jsonschema.Schema {
	t.Helper()
	def, ok := s.Definitions[definitionName(reflect.TypeFor[sample]())]
	if name != "sample" {
		def, ok = s.Definitions[definitionName(reflect.TypeFor[server]())]
	}
	if !ok {
		t.Fatalf("definition %q missing", name)
	}
	return def
}

func propertyNames(s *jsonschema.Schema) []string {
	var names []string
	for pair := s.Properties.Oldest(); pair != nil; pair = pair.Next() {
		names = append(names, pair.Key)
	}
	return names
}

func TestFor(t *testing.T) {
	generated := For[sample]()
	tests := []struct {
		definition string
		properties []string
		required   []string
	}{
		{"sample", []string{"server_block", "KeyB"}, nil},
		{"server", []string{"host", "port"}, []string{"host"}},
	}
	for _, tt := range tests {
		t.Run(tt.definition, func(t *testing.T) {
			def := definition(t, generated, tt.definition)
			if got := propertyNames(def); !slices.Equal(got, tt.properties) {
				t.Errorf("properties = %v, want %v", got, tt.properties)
			}
			if !slices.Equal(def.Required, tt.required) {
				t.Errorf("required = %v, want %v", def.Required, tt.required)
			}
			if def.AdditionalProperties != jsonschema.FalseSchema {
				t.Error("additional properties are allowed, want them rejected")
			}
		})
	}
}

func TestFor_Enum(t *testing.T) {
	property, ok := definition(t, For[sample](), "sample").Properties.Get("KeyB")
	if !ok {
		t.Fatal("property KeyB missing")
	}
	if want := []any{"a", "b"}; !slices.Equal(property.Enum, want) {
		t.Errorf("enum = %v, want %v", property.Enum, want)
	}
}

// encode returns the generated schema of T as JSON.
func encode[T any](t *testing.T) string {
	t.Helper()
	data, err := json.Marshal(For[T]())
	if err != nil {
		t.Fatalf("encoding schema: %v", err)
	}
	return string(data)
}

func TestFor_SameNamedTypesKeepTheirOwnDefinitions(t *testing.T) {
	generated := For[clashing]()
	tests := []struct {
		typ      reflect.Type
		property string
	}{
		{reflect.TypeFor[Server](), "address"},
		{reflect.TypeFor[other.Server](), "path"},
	}
	for _, tt := range tests {
		name := definitionName(tt.typ)
		t.Run(name, func(t *testing.T) {
			if strings.Contains(name, "/") {
				t.Errorf("definition name %q contains a slash", name)
			}
			def, ok := generated.Definitions[name]
			if !ok {
				t.Fatalf("definition %q missing", name)
			}
			if got := propertyNames(def); !slices.Equal(got, []string{tt.property}) {
				t.Errorf("properties = %v, want [%s]", got, tt.property)
			}
		})
	}
}

// loads reports whether the loader accepts content for a T.
func loads[T any](t *testing.T, content string) error {
	t.Helper()
	o := config.Options{Dir: t.TempDir()}
	if err := os.WriteFile(o.Path(), []byte(content), config.FileMode); err != nil {
		t.Fatalf("writing fixture config: %v", err)
	}
	var defaults T
	_, err := config.Load(o, defaults)
	return err
}

func TestFor_AgreesWithTheLoader(t *testing.T) {
	tests := []struct {
		name    string
		schema  string
		load    error
		wantAll []string
	}{
		{
			name:    "inline struct is flattened and durations are strings",
			schema:  encode[inlined](t),
			load:    loads[inlined](t, "timeout: 5s\nretries: [1m]\n"),
			wantAll: []string{`"timeout":{"type":"string"}`, `"items":{"type":"string"}`},
		},
		{
			name:    "named embedded struct is nested",
			schema:  encode[named](t),
			load:    loads[named](t, "common:\n  timeout: 5s\n"),
			wantAll: []string{`"common":{"$ref"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.load != nil {
				t.Errorf("Load() error = %v", tt.load)
			}
			for _, want := range tt.wantAll {
				if !strings.Contains(tt.schema, want) {
					t.Errorf("schema = %s, want it to contain %s", tt.schema, want)
				}
			}
		})
	}
	if err := loads[inlined](t, "timeout: 5\n"); err == nil {
		t.Error("Load() accepted an integer duration, which the schema rejects")
	}
}

func TestFor_PanicsOnUntaggedEmbeddedStruct(t *testing.T) {
	tests := []struct {
		name     string
		generate func()
	}{
		{"embedded directly", func() { For[untagged]() }},
		{"inside an inline struct", func() { For[nestedUntagged]() }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("For() did not panic")
				}
			}()
			tt.generate()
		})
	}
}

func TestFor_PointerTypeMatchesValueType(t *testing.T) {
	value, err := json.Marshal(For[sample]())
	if err != nil {
		t.Fatalf("encoding schema: %v", err)
	}
	pointer, err := json.Marshal(For[*sample]())
	if err != nil {
		t.Fatalf("encoding schema: %v", err)
	}
	if !reflect.DeepEqual(value, pointer) {
		t.Errorf("For[*sample]() = %s, want %s", pointer, value)
	}
}
