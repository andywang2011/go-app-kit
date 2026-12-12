package bootstrap

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/andywang2011/go-app-kit/def"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// DefaultRelationPath is the local application config file updated from Nacos.
const DefaultRelationPath = "./config/conf.yaml"

// ValidateAppEnv checks app.env against allowed values.
func ValidateAppEnv(env string) error {
	switch env {
	case def.EnvDevelopment, def.EnvTesting, def.EnvStaging, def.EnvProduction:
		return nil
	default:
		return &envError{env: env}
	}
}

type envError struct{ env string }

func (e *envError) Error() string { return "app.env is not correct: " + e.env }

// SetupViperFromPath loads conf.yaml, validates app.env and secrets, then
// watches the file for changes. APP_* overrides are applied and rejects
// placeholder secrets for testing/staging/production (which expect
// Nacos-provided config).
//
// A changed file is parsed and validated on the side with ValidateAppEnv and
// ValidateSecrets, and loaded into viper only when it passes, so a torn or
// malicious file is never live. Hooks registered with viper.OnConfigChange are
// not called.
// Optional secretKeys are forwarded to ValidateSecrets; empty uses DefaultProdSecretKeys.
func SetupViperFromPath(configDir string, secretKeys ...string) error {
	viper.SetConfigName("conf")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configDir)
	if err := viper.ReadInConfig(); err != nil {
		return err
	}
	ApplyEnvOverrides()
	if err := validateLoaded(viper.GetString, secretKeys); err != nil {
		return err
	}
	_, err := watchConfig(viper.ConfigFileUsed(), secretKeys, nil)
	return err
}

// validateLoaded runs the startup validation against a loaded config.
func validateLoaded(get func(string) string, secretKeys []string) error {
	env := get("app.env")
	if err := ValidateAppEnv(env); err != nil {
		return err
	}
	return validateSecrets(get, env, secretKeys)
}

// applyReload validates file in a separate viper and only then loads it.
func applyReload(file string, secretKeys []string) error {
	content, err := os.ReadFile(file) //nolint:gosec // G304: file is the config path chosen by the caller
	if err != nil {
		return err
	}
	candidate := viper.New()
	candidate.SetConfigType("yaml")
	candidate.SetEnvPrefix("APP")
	candidate.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	candidate.AutomaticEnv()
	if err := candidate.ReadConfig(bytes.NewReader(content)); err != nil {
		return err
	}
	if err := validateLoaded(candidate.GetString, secretKeys); err != nil {
		return err
	}
	viper.SetConfigType("yaml")
	return viper.ReadConfig(bytes.NewReader(content))
}

// watchConfig reloads file when it is written, replaced, or (mounted config
// maps) its symlink target changes. onReload, if set, gets each result.
func watchConfig(file string, secretKeys []string, onReload func(error)) (stop func(), err error) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("bootstrap: config watcher: %w", err)
	}
	file = filepath.Clean(file)
	if err := watcher.Add(filepath.Dir(file)); err != nil {
		_ = watcher.Close()
		return nil, fmt.Errorf("bootstrap: watch config: %w", err)
	}
	target, _ := filepath.EvalSymlinks(file)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			select {
			case e, ok := <-watcher.Events:
				if !ok {
					return
				}
				current, _ := filepath.EvalSymlinks(file)
				written := filepath.Clean(e.Name) == file && (e.Has(fsnotify.Write) || e.Has(fsnotify.Create))
				if !written && (current == "" || current == target) {
					continue
				}
				target = current
				err := applyReload(file, secretKeys)
				if err != nil {
					log.Printf("Config reload rejected, keeping previous config: %v", err)
				} else {
					log.Println("Config reloaded:", file)
				}
				if onReload != nil {
					onReload(err)
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Printf("config watcher: %v", err)
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			_ = watcher.Close()
			<-done
		})
	}, nil
}
