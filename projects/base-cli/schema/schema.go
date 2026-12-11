// Package schema derives JSON Schemas from Go config types, so that a CLI can
// publish a schema for its config file without writing one by hand.
package schema

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/invopop/jsonschema"
)

// fieldNameTag is the struct tag config.Load takes key names from.
const fieldNameTag = "yaml"

// durationType is the one integer type the loader reads from a string.
var durationType = reflect.TypeFor[time.Duration]()

// customSchema is implemented by types that describe themselves.
type customSchema interface{ JSONSchema() *jsonschema.Schema }

// For returns the JSON Schema of the YAML config file that config.Load decodes
// into a T.
//
// Property names come from yaml tags, so tag every field: an untagged one is
// listed under its Go name, whereas the decoder expects it lowercased. As in the
// loader, unknown keys are rejected. No property is required unless tagged
// `jsonschema:"required"`, because a config file only has to name what it
// changes. Other jsonschema tags and the JSONSchema and JSONSchemaExtend methods
// are honoured. A time.Duration is a string such as "5s", and definitions are
// named after the package-qualified type.
//
// An embedded struct must be tagged `yaml:",inline"` or be given a name. For
// panics on an untagged one, which the decoder would nest but the schema would
// flatten.
func For[T any]() *jsonschema.Schema {
	reflector := &jsonschema.Reflector{
		// No $id: the default one is derived from the Go package path, which is
		// not where a consumer publishes its schema.
		Anonymous:                  true,
		FieldNameTag:               fieldNameTag,
		RequiredFromJSONSchemaTags: true,
		Namer:                      definitionName,
		Mapper:                     mapType,
	}
	var zero *T
	return reflector.Reflect(zero)
}

// definitionName qualifies a type name with its package, so that same-named
// types do not share a definition. "/" would split the $ref pointer.
func definitionName(t reflect.Type) string {
	if t.Name() == "" || t.PkgPath() == "" {
		return t.Name()
	}
	return strings.ReplaceAll(t.PkgPath()+"."+t.Name(), "/", ".")
}

// mapType overrides the reflected schema of t, returning nil to keep it.
func mapType(t reflect.Type) *jsonschema.Schema {
	if t == durationType {
		return &jsonschema.Schema{Type: "string"}
	}
	if t.Kind() == reflect.Struct && !t.Implements(reflect.TypeFor[customSchema]()) {
		requireTaggedEmbeds(t)
	}
	return nil
}

// requireTaggedEmbeds panics when struct t embeds a struct without saying
// whether it is inline or nested. Inlined structs are checked too, since the
// reflector does not pass them to mapType.
func requireTaggedEmbeds(t reflect.Type) {
	for i := range t.NumField() {
		field := t.Field(i)
		embedded := field.Type
		if embedded.Kind() == reflect.Pointer {
			embedded = embedded.Elem()
		}
		if !field.Anonymous || embedded.Kind() != reflect.Struct {
			continue
		}
		name, options, _ := strings.Cut(field.Tag.Get(fieldNameTag), ",")
		switch {
		case name != "":
		case strings.Contains(options, "inline"):
			requireTaggedEmbeds(embedded)
		default:
			panic(fmt.Sprintf("schema: embedded field %s of %s needs a yaml name or `yaml:\",inline\"`", field.Name, t))
		}
	}
}
