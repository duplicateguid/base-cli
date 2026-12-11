package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestOptions_name(t *testing.T) {
	tests := []struct {
		name string
		o    Options
		want string
	}{
		{"empty defaults to config", Options{}, "config"},
		{"explicit name is preserved", Options{Name: "settings"}, "settings"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.o.name(); got != tt.want {
				t.Errorf("name() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOptions_fileType(t *testing.T) {
	tests := []struct {
		name string
		o    Options
		want string
	}{
		{"empty defaults to yaml", Options{}, DefaultType},
		{"explicit type is preserved", Options{Type: "json"}, "json"},
	}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.o.fileType(); got != tt.want {
				t.Errorf("fileType() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestOptions_Path(t *testing.T) {
	o := Options{Dir: "/tmp/foo", Name: "bar", Type: "json"}
	want := filepath.Join("/tmp/foo", "bar.json")
	if got := o.Path(); got != want {
		t.Errorf("Path() = %q, want %q", got, want)
	}
}

type nested struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`
}

type testConfig struct {
	Name   string         `yaml:"name"`
	Server nested         `yaml:"server"`
	Tags   []string       `yaml:"tags"`
	Limits map[string]int `yaml:"limits"`

	Backends map[string]nested `yaml:"backends"`
	Proxy    *nested           `yaml:"proxy"`
}

var errNoName = errors.New("name cannot be empty")

func (c *testConfig) Validate() error {
	if c.Name == "" {
		return errNoName
	}
	return nil
}

// valueConfig implements Validator on the value receiver.
type valueConfig struct {
	Name string `yaml:"name"`
}

func (c valueConfig) Validate() error {
	if c.Name == "" {
		return errNoName
	}
	return nil
}

func testDefaults() testConfig {
	return testConfig{
		Name:     "default",
		Server:   nested{Host: "localhost", Port: 8000},
		Tags:     []string{"a", "b"},
		Limits:   map[string]int{"KeyA": 1},
		Backends: map[string]nested{"main": {Host: "main.local", Port: 1}},
		Proxy:    &nested{Host: "proxy.local"},
	}
}

// writeFixture writes content as the config file of a fresh temp dir.
func writeFixture(t *testing.T, content string) Options {
	t.Helper()
	o := Options{Dir: t.TempDir()}
	if err := os.WriteFile(o.Path(), []byte(content), FileMode); err != nil {
		t.Fatalf("writing fixture config: %v", err)
	}
	return o
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    func(*testConfig)
	}{
		{"empty file keeps the defaults", "", func(*testConfig) {}},
		{"comment-only file keeps the defaults", "# nothing here\n", func(*testConfig) {}},
		{"scalar overrides one field", "name: custom\n", func(c *testConfig) { c.Name = "custom" }},
		{"nested struct is overlaid", "server:\n  port: 9000\n", func(c *testConfig) { c.Server.Port = 9000 }},
		{"sequence is replaced", "tags: [c]\n", func(c *testConfig) { c.Tags = []string{"c"} }},
		{"map keys keep their case and are overlaid", "limits:\n  KeyB: 2\n", func(c *testConfig) { c.Limits["KeyB"] = 2 }},
		{"map entry given a value is replaced", "backends:\n  main:\n    port: 2\n", func(c *testConfig) {
			c.Backends["main"] = nested{Port: 2}
		}},
		{"bare sequence key sets nil", "tags:\n", func(c *testConfig) { c.Tags = nil }},
		{"bare map key sets nil", "limits:\n", func(c *testConfig) { c.Limits = nil }},
		{"bare pointer key sets nil", "proxy:\n", func(c *testConfig) { c.Proxy = nil }},
		{"bare scalar key keeps the default", "name:\n", func(*testConfig) {}},
		{"bare struct key keeps the default", "server:\n", func(*testConfig) {}},
		{"null document keeps the default", "null\n", func(*testConfig) {}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(writeFixture(t, tt.content), testDefaults())
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}
			want := testDefaults()
			tt.want(&want)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("Load() = %+v, want %+v", got, want)
			}
		})
	}
}

func TestLoad_MissingFileReturnsDefaultsUnvalidated(t *testing.T) {
	defaults := testDefaults()
	defaults.Name = ""
	got, err := Load(Options{Dir: t.TempDir()}, defaults)
	if err != nil {
		t.Fatalf("Load() error = %v, want nil for a missing config file", err)
	}
	if !reflect.DeepEqual(got, defaults) {
		t.Errorf("Load() = %+v, want %+v", got, defaults)
	}
}

func TestLoad_Errors(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{"malformed YAML", "name:\n\tvalue: 1\n", "decode config"},
		{"unknown key", "nmae: x\n", "field nmae not found"},
		{"unknown nested key", "server:\n  prot: 1\n", "field prot not found"},
		{"duplicate key", "name: a\nname: b\n", "already defined"},
		{"wrong type", "server:\n  port: many\n", "cannot unmarshal"},
		{"second document", "name: a\n---\nname: b\n", errMultipleDocuments.Error()},
		{"malformed second document", "name: a\n---\n\t:\n", "decode config"},
		{"validation failure", "name: \"\"\n", errNoName.Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(writeFixture(t, tt.content), testDefaults())
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Load() error = %v, want it to contain %q", err, tt.want)
			}
			if !reflect.DeepEqual(got, testConfig{}) {
				t.Errorf("Load() = %+v, want the zero value", got)
			}
		})
	}
}

func TestLoad_NilPointerConfigIsAnError(t *testing.T) {
	tests := []struct {
		name     string
		content  string
		defaults *testConfig
	}{
		{"null document", "null\n", &testConfig{}},
		{"tilde document", "~\n", &testConfig{}},
		{"empty file with nil defaults", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Load(writeFixture(t, tt.content), tt.defaults)
			if !errors.Is(err, errNullConfig) {
				t.Errorf("Load() error = %v, want %v", err, errNullConfig)
			}
			if got != nil {
				t.Errorf("Load() = %+v, want nil", got)
			}
		})
	}
}

func TestWriteThenLoad(t *testing.T) {
	o := Options{Dir: t.TempDir()}
	want := testDefaults()
	want.Name = "written"
	want.Server.Port = 9000
	want.Tags = []string{"x"}
	if err := Write(o, want); err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	got, err := Load(o, testConfig{})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoad_UnreadableFileIsAnError(t *testing.T) {
	o := Options{Dir: t.TempDir()}
	// A directory where the file should be cannot be read, even by root.
	if err := os.Mkdir(o.Path(), DirMode); err != nil {
		t.Fatalf("creating directory: %v", err)
	}
	if _, err := Load(o, testDefaults()); err == nil {
		t.Fatal("Load() error = nil, want a read error")
	}
}

func TestLoad_ValidatorReceivers(t *testing.T) {
	tests := []struct {
		name string
		load func(Options) error
	}{
		{"value receiver", func(o Options) error {
			_, err := Load(o, valueConfig{})
			return err
		}},
		{"pointer type argument", func(o Options) error {
			_, err := Load(o, &testConfig{})
			return err
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.load(writeFixture(t, "name: \"\"\n")); !errors.Is(err, errNoName) {
				t.Errorf("Load() error = %v, want %v", err, errNoName)
			}
		})
	}
}

func TestLoad_TypeWithoutValidator(t *testing.T) {
	got, err := Load(writeFixture(t, "key: value\n"), map[string]string{})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got["key"] != "value" {
		t.Errorf("Load()[key] = %q, want %q", got["key"], "value")
	}
}

func TestWrite_CreatesDirAndFile(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "nested", "config-dir")
	o := Options{Dir: dir, Name: "settings"}

	type payload struct {
		Key string `yaml:"key"`
	}
	if err := Write(o, payload{Key: "value"}); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	data, err := os.ReadFile(o.Path())
	if err != nil {
		t.Fatalf("reading written config: %v", err)
	}
	if got := string(data); got != "key: value\n" {
		t.Errorf("written config = %q, want %q", got, "key: value\n")
	}

	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat config dir: %v", err)
	}
	if info.Mode().Perm() != DirMode {
		t.Errorf("config dir mode = %v, want %v", info.Mode().Perm(), DirMode)
	}
}

func TestWrite_DirCreationFails(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("running as root: permission checks that this test relies on are bypassed")
	}
	// Use a file (not a directory) as the parent of Dir, so MkdirAll fails.
	parent := t.TempDir()
	blocker := filepath.Join(parent, "blocker")
	if err := os.WriteFile(blocker, []byte("x"), 0o600); err != nil {
		t.Fatalf("writing blocker file: %v", err)
	}
	o := Options{Dir: filepath.Join(blocker, "config-dir")}
	if err := Write(o, map[string]string{"key": "value"}); err == nil {
		t.Fatal("Write() error = nil, want a directory-creation error")
	}
}

func TestWrite_EnforcesModes(t *testing.T) {
	const (
		worldReadableFile os.FileMode = 0o644
		worldReadableDir  os.FileMode = 0o755
	)

	tests := []struct {
		name string
		// A zero mode means "do not pre-create this artefact", so Write sees a
		// fresh path rather than an existing one.
		preDirMode  os.FileMode
		preFileMode os.FileMode
	}{
		{name: "created dir and file get the documented modes"},
		{name: "existing world-readable dir is tightened to DirMode", preDirMode: worldReadableDir},
		{name: "existing world-readable file is tightened to FileMode", preDirMode: worldReadableDir, preFileMode: worldReadableFile},
		{name: "existing artefacts already at the documented modes stay there", preDirMode: DirMode, preFileMode: FileMode},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			o := Options{Dir: filepath.Join(t.TempDir(), "config-dir")}
			prepareConfigArtefacts(t, o, tt.preDirMode, tt.preFileMode)

			if err := Write(o, map[string]string{"key": "value"}); err != nil {
				t.Fatalf("Write() error = %v", err)
			}

			assertMode(t, o.Dir, DirMode)
			assertMode(t, o.Path(), FileMode)
		})
	}
}

// prepareConfigArtefacts pre-creates the config dir and/or file at the given
// modes, skipping either when its mode is zero.
func prepareConfigArtefacts(t *testing.T, o Options, dirMode, fileMode os.FileMode) {
	t.Helper()
	if dirMode == 0 {
		return
	}
	if err := os.MkdirAll(o.Dir, dirMode); err != nil {
		t.Fatalf("pre-creating config dir: %v", err)
	}
	if err := os.Chmod(o.Dir, dirMode); err != nil {
		t.Fatalf("pre-setting config dir mode: %v", err)
	}
	if fileMode == 0 {
		return
	}
	if err := os.WriteFile(o.Path(), []byte("key: stale\n"), fileMode); err != nil {
		t.Fatalf("pre-creating config file: %v", err)
	}
	if err := os.Chmod(o.Path(), fileMode); err != nil {
		t.Fatalf("pre-setting config file mode: %v", err)
	}
}

func assertMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", path, err)
	}
	if got := info.Mode().Perm(); got != want {
		t.Errorf("%s mode = %v, want %v", path, got, want)
	}
}
