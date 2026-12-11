// Package config is the optional configuration loader behind base-cli's Setup
// hook. A CLI with no configuration ignores it entirely; one that has a YAML
// config file gets strict, typed decoding over its own defaults and first-run
// file creation.
package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"

	"go.yaml.in/yaml/v3"
)

// FileMode and DirMode are the permissions written config artefacts get. The
// config directory may hold credentials, so neither is group- or world-readable.
const (
	FileMode os.FileMode = 0o600
	DirMode  os.FileMode = 0o700
)

// DefaultType is the config file format base-cli-based CLIs use.
const DefaultType = "yaml"

var (
	errMultipleDocuments = errors.New("more than one YAML document")
	errNullConfig        = errors.New("config is null")
)

// Options describes where a CLI's configuration lives.
type Options struct {
	// Name is the config file's base name, without extension. Defaults to "config".
	Name string
	// Type is the file extension. Defaults to DefaultType. The contents are
	// always read and written as YAML.
	Type string
	// Dir is the directory holding the config file. Required.
	Dir string
}

// Validator is implemented by config types with rules that decoding alone cannot
// enforce. Load calls Validate after decoding a config file.
type Validator interface {
	Validate() error
}

func (o Options) name() string {
	if o.Name == "" {
		return "config"
	}
	return o.Name
}

func (o Options) fileType() string {
	if o.Type == "" {
		return DefaultType
	}
	return o.Type
}

// Path is the full path of the config file described by o.
func (o Options) Path() string {
	return filepath.Join(o.Dir, o.name()+"."+o.fileType())
}

// Load decodes the config file described by o over defaults and returns the
// result.
//
// Decoding is strict: a key that matches no field of T, a duplicate key, a value
// of the wrong type or a second YAML document is an error. Keys absent from the
// file keep their default: nested structs are overlaid field by field. A map
// keeps the default entries the file does not name, but an entry the file gives
// a value is replaced, not overlaid. A sequence replaces the default one. A key
// with no value (null) sets a sequence, map or pointer to nil and leaves a
// scalar or struct at its default. Decoding writes into the maps and pointers
// that defaults refers to, so pass a freshly built value.
//
// A missing config file is not an error: defaults is returned unchanged and is
// not validated, so a CLI can decide for itself whether the absent file is
// fatal. Otherwise, when T or *T implements Validator, Validate is called on the
// decoded value. When T is a pointer type, a file that leaves it nil is an
// error. On error the returned value is the zero T.
func Load[T any](o Options, defaults T) (T, error) {
	var zero T
	path := o.Path()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return defaults, nil
	}
	if err != nil {
		return zero, fmt.Errorf("read config: %w", err)
	}
	if err := decodeStrict(data, &defaults); err != nil {
		return zero, fmt.Errorf("decode config %s: %w", path, err)
	}
	if isNilPointer(defaults) {
		return zero, fmt.Errorf("decode config %s: %w", path, errNullConfig)
	}
	if err := validate(&defaults); err != nil {
		return zero, fmt.Errorf("validate config %s: %w", path, err)
	}
	return defaults, nil
}

// decodeStrict decodes the single YAML document in data into target. Empty input
// leaves target untouched.
func decodeStrict(data []byte, target any) error {
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(target); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return err
	}
	var extra yaml.Node
	switch err := decoder.Decode(&extra); {
	case errors.Is(err, io.EOF):
		return nil
	case err != nil:
		return err
	default:
		return errMultipleDocuments
	}
}

// isNilPointer reports whether value is a nil pointer, which a null document
// makes of a pointer type.
func isNilPointer(value any) bool {
	v := reflect.ValueOf(value)
	return v.Kind() == reflect.Pointer && v.IsNil()
}

// validate runs the Validator implemented by *T, or by T itself when T is a
// pointer type.
func validate[T any](value *T) error {
	if v, ok := any(value).(Validator); ok {
		return v.Validate()
	}
	if v, ok := any(*value).(Validator); ok {
		return v.Validate()
	}
	return nil
}

// Write serialises value as YAML to o.Path(), creating the directory when
// needed. It is the counterpart of Load for an "init" command.
func Write(o Options, value any) error {
	if err := os.MkdirAll(o.Dir, DirMode); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	// MkdirAll is a no-op on an existing directory and its mode is masked by
	// the umask on create, so chmod unconditionally to hold the documented
	// DirMode invariant for a pre-existing config dir too.
	if err := os.Chmod(o.Dir, DirMode); err != nil {
		return fmt.Errorf("set config dir permissions: %w", err)
	}
	data, err := yaml.Marshal(value)
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	path := o.Path()
	if err := os.WriteFile(path, data, FileMode); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	// WriteFile only applies the mode when it creates the file, and even then
	// the process umask can clear bits from it. Chmod unconditionally so the
	// documented FileMode invariant holds for an overwritten file too.
	if err := os.Chmod(path, FileMode); err != nil {
		return fmt.Errorf("set config permissions: %w", err)
	}
	return nil
}
