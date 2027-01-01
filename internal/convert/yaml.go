package convert

import (
	"io"

	"gopkg.in/yaml.v3"
)

// YAMLEncoder encodes data as YAML.
type YAMLEncoder struct{}

func (YAMLEncoder) Encode(w io.Writer, data map[string]any) error {
	enc := yaml.NewEncoder(w)
	if err := enc.Encode(data); err != nil {
		return err
	}
	return enc.Close()
}
