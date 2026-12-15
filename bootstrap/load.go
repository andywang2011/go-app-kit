package bootstrap

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/spf13/viper"
)

// DefaultEnvPrefix is the environment override prefix when LoadOptions.EnvPrefix is empty.
const DefaultEnvPrefix = "APP"

// LoadOptions configures Load.
type LoadOptions struct {
	// Sources are merged in order; a later source overrides the keys of an
	// earlier one. Nil entries are skipped.
	Sources []Source
	// EnvPrefix selects the environment overrides, applied after every source:
	// key mysql.default.password is read from APP_MYSQL_DEFAULT_PASSWORD, or
	// from the file named by APP_MYSQL_DEFAULT_PASSWORD_FILE (trailing newlines
	// trimmed). Only keys present in some source are overridden, so declare
	// every key in the defaults file. Dots and dashes become underscores.
	// Empty means DefaultEnvPrefix.
	EnvPrefix string
	// Getenv reads the environment; nil uses os.Getenv.
	Getenv Getenv
	// Validate checks the merged configuration at startup and before each
	// reload goes live (see All, OneOf, Unless, Secrets). Nil checks nothing.
	Validate Validator
	// OnReload, when set, gets the result of each reload triggered by a
	// Watcher source: nil when the new snapshot went live, otherwise the reason
	// it was rejected (the previous snapshot stays live).
	OnReload func(error)
	// SkipGlobalViper leaves the global viper instance untouched. By default
	// Load copies the first snapshot into it once, for code that reads
	// viper.GetString; reloads never modify it.
	SkipGlobalViper bool
}

// Getenv looks up an environment variable. Production code passes os.Getenv
// (the default when nil); tests pass a map lookup instead of calling t.Setenv.
type Getenv func(key string) string

func (g Getenv) orDefault() Getenv {
	if g == nil {
		return os.Getenv
	}
	return g
}

// Config holds the live configuration snapshot. It is safe for concurrent use.
type Config struct {
	opts   LoadOptions
	cur    atomic.Pointer[Snapshot]
	mu     sync.Mutex // serializes reloads
	cancel context.CancelFunc
}

// Load merges opts.Sources, applies the environment overrides, validates the
// result and returns it as the first snapshot. Sources that implement Watcher
// are then watched until ctx is done or Close is called; each change rebuilds
// and revalidates the whole configuration and swaps the snapshot only when it
// passes.
//
// Typical application wiring:
//
//	cfg, err := bootstrap.Load(ctx, bootstrap.LoadOptions{
//		Sources: []bootstrap.Source{
//			bootstrap.Embedded("config.yaml", defaults),
//			bootstrap.OptionalFile(os.Getenv("APP_CONFIG_FILE")),
//		},
//		Validate: validator,
//	})
func Load(ctx context.Context, opts LoadOptions) (*Config, error) {
	if opts.EnvPrefix == "" {
		opts.EnvPrefix = DefaultEnvPrefix
	}
	opts.Getenv = opts.Getenv.orDefault()

	snap, err := build(ctx, opts)
	if err != nil {
		return nil, err
	}
	c := &Config{opts: opts}
	c.cur.Store(snap)
	if !opts.SkipGlobalViper {
		publishGlobal(snap, opts.EnvPrefix)
	}

	watchCtx, cancel := context.WithCancel(ctx)
	c.cancel = cancel
	for _, s := range opts.Sources {
		w, ok := s.(Watcher)
		if !ok {
			continue
		}
		if err := w.Watch(watchCtx, func() { c.reload(watchCtx) }); err != nil {
			cancel()
			return nil, fmt.Errorf("bootstrap: watch %s: %w", s.Name(), err)
		}
	}
	return c, nil
}

// Current returns the live snapshot. Hold on to it only for the duration of
// one operation; call Current again to see later reloads.
func (c *Config) Current() *Snapshot {
	return c.cur.Load()
}

// Close stops watching the sources. The last snapshot stays readable.
func (c *Config) Close() {
	if c.cancel != nil {
		c.cancel()
	}
}

func (c *Config) reload(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	snap, err := build(ctx, c.opts)
	if err == nil {
		c.cur.Store(snap)
		log.Println("bootstrap: config reloaded")
	} else {
		log.Printf("bootstrap: config reload rejected, keeping previous config: %v", err)
	}
	if c.opts.OnReload != nil {
		c.opts.OnReload(err)
	}
}

func build(ctx context.Context, opts LoadOptions) (*Snapshot, error) {
	merged := map[string]any{}
	for _, s := range opts.Sources {
		if s == nil {
			continue
		}
		layer, err := s.Load(ctx)
		if err != nil {
			return nil, fmt.Errorf("bootstrap: source %s: %w", s.Name(), err)
		}
		mergeInto(merged, layer)
	}
	if err := applyEnv(merged, "", opts.EnvPrefix, opts.Getenv); err != nil {
		return nil, err
	}
	v := viper.New()
	if err := v.MergeConfigMap(merged); err != nil {
		return nil, fmt.Errorf("bootstrap: merge config: %w", err)
	}
	snap := &Snapshot{v: v}
	if opts.Validate != nil {
		if err := opts.Validate(snap.String); err != nil {
			return nil, err
		}
	}
	return snap, nil
}

// mergeInto deep-copies src into dst; nested maps are merged, any other value
// replaces the previous one.
func mergeInto(dst, src map[string]any) {
	for k, val := range src {
		k = strings.ToLower(k)
		if sm, ok := val.(map[string]any); ok {
			dm, ok := dst[k].(map[string]any)
			if !ok {
				dm = map[string]any{}
				dst[k] = dm
			}
			mergeInto(dm, sm)
			continue
		}
		dst[k] = copyValue(val)
	}
}

func copyValue(v any) any {
	switch x := v.(type) {
	case map[string]any:
		m := make(map[string]any, len(x))
		mergeInto(m, x)
		return m
	case []any:
		out := make([]any, len(x))
		for i := range x {
			out[i] = copyValue(x[i])
		}
		return out
	}
	return v
}

var envKeyReplacer = strings.NewReplacer(".", "_", "-", "_")

// applyEnv overrides every leaf of m from <prefix>_<KEY> or <prefix>_<KEY>_FILE.
func applyEnv(m map[string]any, path, prefix string, getenv Getenv) error {
	for k, val := range m {
		key := k
		if path != "" {
			key = path + "." + k
		}
		if sub, ok := val.(map[string]any); ok {
			if err := applyEnv(sub, key, prefix, getenv); err != nil {
				return err
			}
			continue
		}
		name := prefix + "_" + strings.ToUpper(envKeyReplacer.Replace(key))
		direct, file := getenv(name), getenv(name+"_FILE")
		switch {
		case direct != "" && file != "":
			return fmt.Errorf("bootstrap: both %s and %s_FILE are set", name, name)
		case file != "":
			data, err := os.ReadFile(file) //nolint:gosec // G304: the deployment names the secret file
			if err != nil {
				var pe *fs.PathError
				if errors.As(err, &pe) {
					err = pe.Err // the path is the caller's; keep the message short
				}
				return fmt.Errorf("bootstrap: %s_FILE: %w", name, err)
			}
			m[k] = strings.TrimRight(string(data), "\r\n")
		case direct != "":
			m[k] = direct
		}
	}
	return nil
}

// publishGlobal copies snap into the global viper once, with APP_* lookups
// for keys that only exist in the environment.
func publishGlobal(snap *Snapshot, prefix string) {
	_ = viper.MergeConfigMap(snap.v.AllSettings())
	viper.SetEnvPrefix(prefix)
	viper.SetEnvKeyReplacer(envKeyReplacer)
	viper.AutomaticEnv()
}
