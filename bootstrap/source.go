package bootstrap

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"github.com/spf13/viper"
)

// Source supplies one layer of configuration. Load merges the layers of its
// sources in order, a later layer overriding the keys of an earlier one.
//
// Load may be called again on every reload, so a source that fetches remote
// content should cache it and return the cached layer, refreshing it from its
// Watch callback. The returned map is not modified by the caller.
type Source interface {
	// Name identifies the source in error messages; it must not contain secrets.
	Name() string
	// Load returns the layer as a nested map (see ParseYAML). Keys are matched
	// case-insensitively.
	Load(ctx context.Context) (map[string]any, error)
}

// Watcher is implemented by a Source that can report changes, such as a
// remote configuration service. Watch registers the watch and returns; it
// calls onChange, from any goroutine, after the source's next Load result has
// changed, and stops when ctx is done.
type Watcher interface {
	Watch(ctx context.Context, onChange func()) error
}

// ParseYAML parses a YAML document into the nested map a Source returns.
// Keys are lower-cased. Empty input yields an empty map.
func ParseYAML(data []byte) (map[string]any, error) {
	v := viper.New()
	v.SetConfigType("yaml")
	if err := v.ReadConfig(bytes.NewReader(data)); err != nil {
		return nil, fmt.Errorf("bootstrap: parse yaml: %w", err)
	}
	return v.AllSettings(), nil
}

// Embedded returns a Source for YAML compiled into the binary, normally the
// defaults file of the application:
//
//	//go:embed config/config.yaml
//	var defaults []byte
//	bootstrap.Embedded("config.yaml", defaults)
func Embedded(name string, data []byte) Source {
	return embeddedSource{name: "embedded:" + name, data: data}
}

type embeddedSource struct {
	name string
	data []byte
}

func (s embeddedSource) Name() string { return s.name }

func (s embeddedSource) Load(context.Context) (map[string]any, error) {
	return ParseYAML(s.data)
}

// File returns a Source for a YAML file that must exist.
func File(path string) Source {
	return fileSource{path: path}
}

// OptionalFile returns a Source for a YAML file that may be absent: an empty
// path or a missing file yields an empty layer. Use it for a file mounted only
// in some deployments, such as a Kubernetes ConfigMap named by APP_CONFIG_FILE.
func OptionalFile(path string) Source {
	return fileSource{path: path, optional: true}
}

type fileSource struct {
	path     string
	optional bool
}

func (s fileSource) Name() string { return "file:" + s.path }

func (s fileSource) Load(context.Context) (map[string]any, error) {
	if s.path == "" {
		if s.optional {
			return map[string]any{}, nil
		}
		return nil, errors.New("bootstrap: config file path is empty")
	}
	data, err := os.ReadFile(s.path)
	if err != nil {
		if s.optional && errors.Is(err, fs.ErrNotExist) {
			return map[string]any{}, nil
		}
		return nil, fmt.Errorf("bootstrap: read config file: %w", err)
	}
	return ParseYAML(data)
}
