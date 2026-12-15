// Package bootstrap loads the application configuration at process startup,
// before Wire.
//
// Configuration is built from layers, a later one overriding an earlier one:
//
//  1. defaults compiled into the binary (Embedded)
//  2. files (File, OptionalFile), e.g. a Kubernetes ConfigMap named by APP_CONFIG_FILE
//  3. remote sources, e.g. Nacos from github.com/andywang2011/go-app-kit/bootstrap/nacos
//  4. environment overrides APP_<KEY> and APP_<KEY>_FILE (secrets mounted as files)
//
// Every layer uses the same YAML schema, so a deployment can move between a
// mounted file and a remote service without code changes. Load validates the
// merged result (All, OneOf, Unless, Secrets) and returns a Config whose
// immutable Snapshot is swapped atomically when a Watcher source changes.
//
// This package intentionally uses viper and reads environment variables: it
// is the documented startup exception. Request-path kit packages (core,
// errcode, middleware) never depend on it. It has no Nacos dependency.
package bootstrap

import (
	"context"
	"errors"
	"path/filepath"
)

const (
	// DefaultConfigDir is the directory containing conf.yaml for Run.
	DefaultConfigDir = "./config"
	// DefaultConfigPath is the local application config file path for Run.
	DefaultConfigPath = "./config/conf.yaml"
	// EnvNacosSkip disables Nacos for Run when set to "Y".
	EnvNacosSkip = "NACOS_SKIP"
)

// Options controls Run.
//
// Deprecated: use Load with LoadOptions. Run only reads <ConfigDir>/conf.yaml;
// Nacos moved to github.com/andywang2011/go-app-kit/bootstrap/nacos.
type Options struct {
	// SkipNacos must be true (or SkipNacosFlag / NACOS_SKIP "Y"): Run no longer syncs Nacos.
	SkipNacos     bool
	SkipNacosFlag string
	ConfigDir     string
	// ConfigPath is ignored: Run reads <ConfigDir>/conf.yaml.
	ConfigPath string
	// MetaPaths is ignored.
	MetaPaths []string
	// OnNacosChange is ignored.
	OnNacosChange func(error)
	// Getenv supplies NACOS_SKIP and the APP_* overrides; nil uses os.Getenv.
	Getenv Getenv
	// Validate checks the loaded config at startup.
	Validate Validator
}

// DefaultOptions returns common bootstrap defaults.
//
// Deprecated: use Load.
func DefaultOptions() Options {
	return Options{
		ConfigDir:  DefaultConfigDir,
		ConfigPath: DefaultConfigPath,
	}
}

// ErrNacosMoved is returned by Run when Nacos was not skipped.
var ErrNacosMoved = errors.New("bootstrap: Nacos support moved to github.com/andywang2011/go-app-kit/bootstrap/nacos: " +
	"call bootstrap.Load with nacos.FromEnv() as a source, or skip Nacos (NACOS_SKIP=Y)")

// Run is RunContext with context.Background.
//
// Deprecated: use Load.
func Run(opts Options) error {
	return RunContext(context.Background(), opts)
}

// RunContext loads <ConfigDir>/conf.yaml with the APP_* overrides into the
// global viper and validates it. The file is not watched. It returns
// ErrNacosMoved unless Nacos is skipped.
//
// Deprecated: use Load.
func RunContext(ctx context.Context, opts Options) error {
	getenv := opts.Getenv.orDefault()
	if !opts.SkipNacos && opts.SkipNacosFlag != "Y" && getenv(EnvNacosSkip) != "Y" {
		return ErrNacosMoved
	}
	dir := opts.ConfigDir
	if dir == "" {
		dir = DefaultConfigDir
	}
	_, err := Load(ctx, LoadOptions{
		Sources:  []Source{File(filepath.Join(dir, "conf.yaml"))},
		Getenv:   getenv,
		Validate: opts.Validate,
	})
	return err
}
