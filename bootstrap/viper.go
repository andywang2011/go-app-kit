package bootstrap

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

// DefaultRelationPath is the local application config file updated from Nacos.
const DefaultRelationPath = "./config/conf.yaml"

// SetupViperFromPath loads conf.yaml from configDir, applies APP_* overrides,
// runs validate (nil skips it), then watches the file for changes.
//
// A changed file is parsed and validated on the side and loaded into viper only
// when validate passes, so a torn or malicious file is never live. Hooks
// registered with viper.OnConfigChange are not called.
func SetupViperFromPath(configDir string, validate Validator) error {
	viper.SetConfigName("conf")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configDir)
	if err := viper.ReadInConfig(); err != nil {
		return err
	}
	ApplyEnvOverrides()
	if err := runValidate(validate, viper.GetString); err != nil {
		return err
	}
	_, err := watchConfig(viper.ConfigFileUsed(), validate, nil)
	return err
}

func runValidate(validate Validator, get func(string) string) error {
	if validate == nil {
		return nil
	}
	return validate(get)
}

// applyReload validates file in a separate viper and only then loads it.
func applyReload(file string, validate Validator) error {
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
	if err := runValidate(validate, candidate.GetString); err != nil {
		return err
	}
	viper.SetConfigType("yaml")
	return viper.ReadConfig(bytes.NewReader(content))
}

// watchConfig reloads file when it is written, replaced, or (mounted config
// maps) its symlink target changes. onReload, if set, gets each result.
func watchConfig(file string, validate Validator, onReload func(error)) (stop func(), err error) {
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
				err := applyReload(file, validate)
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
