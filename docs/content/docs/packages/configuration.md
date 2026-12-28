---
title: "Configuration"
description: "Strict typed YAML config files and their JSON Schema."
icon: "settings"
weight: 10
---

`config.Load` decodes a YAML file over the CLI's own typed defaults:

```go
type Config struct {
    Listen string `yaml:"listen"`
    Port   int    `yaml:"port"`
}

// Validate is optional (config.Validator).
func (c *Config) Validate() error { /* cross-field rules */ }

opts := config.Options{Dir: dir} // <dir>/config.yaml
cfg, err := config.Load(opts, Config{Listen: "127.0.0.1", Port: 8000})
```

- **Strict**: an unknown or duplicate key, a value of the wrong type or a second
  YAML document is an error. Keys are case-sensitive. A type with its own
  `UnmarshalYAML` must enforce this itself for what it decodes with
  `yaml.Node.Decode`, which does not reject unknown keys.
- **Overlay**: absent keys keep their default. Nested structs are overlaid field
  by field. A map keeps the default entries the file does not name, but an entry
  the file gives a value is replaced, not overlaid. A sequence replaces the
  default one. Decoding writes into maps and pointers held by the defaults, so
  pass a fresh value.
- **Null**: a bare key (`tags:`) sets a sequence, map or pointer to nil and
  leaves a scalar or struct at its default. With a pointer config type, a file
  that leaves it nil is an error.
- **Missing file**: the defaults are returned, without validation, and no error;
  stat `opts.Path()` if the file is mandatory.
- **Validation**: when a file was read and the type implements
  `Validate() error`, it is called on the result.

There is no environment-variable binding; read overrides explicitly after
loading. `config.Write(opts, value)` writes a config file (for an `init`
command) with owner-only permissions.

`schema.For[Config]()` returns the matching `*jsonschema.Schema`
([invopop/jsonschema](https://github.com/invopop/jsonschema)) for a CLI to
marshal and publish. It takes names from `yaml` tags (tag every field), rejects
unknown keys and requires only fields tagged `jsonschema:"required"`. A
`time.Duration` is a string such as `5s`, and `$defs` entries are named after
the package-qualified type. Tag an embedded struct `yaml:",inline"` (or give it
a name): `schema.For` panics on an untagged one.
