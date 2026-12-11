// Package other declares types whose names clash with the schema tests' own.
package other

// Server shares its name with a type of the importing test.
type Server struct {
	Path string `yaml:"path"`
}
