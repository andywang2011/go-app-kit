package bootstrap

import (
	"bytes"
	"log"
	"os"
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
// Every reload is validated again with ValidateAppEnv and ValidateSecrets. A
// reload that fails validation is rejected and the previous valid config is
// restored, so a torn or malicious file never stays live.
// Optional secretKeys are forwarded to ValidateSecrets; empty uses DefaultProdSecretKeys.
func SetupViperFromPath(configDir string, secretKeys ...string) error {
	viper.SetConfigName("conf")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(configDir)
	if err := viper.ReadInConfig(); err != nil {
		return err
	}
	ApplyEnvOverrides()
	if err := validateLoaded(secretKeys); err != nil {
		return err
	}
	viper.OnConfigChange(newReloadGuard(viper.ConfigFileUsed(), secretKeys))
	viper.WatchConfig()
	return nil
}

// validateLoaded runs the startup validation against the currently loaded config.
func validateLoaded(secretKeys []string) error {
	env := viper.GetString("app.env")
	if err := ValidateAppEnv(env); err != nil {
		return err
	}
	return ValidateSecrets(env, secretKeys...)
}

// newReloadGuard returns the OnConfigChange callback. viper has already loaded
// the new file when it runs; if validation fails the last valid content is read
// back into viper. The last valid content is the file as it was when the guard
// was created or when the previous reload passed validation.
func newReloadGuard(file string, secretKeys []string) func(fsnotify.Event) {
	var mu sync.Mutex
	lastGood, err := os.ReadFile(file)
	if err != nil {
		log.Printf("config reload guard: read %s: %v", file, err)
	}
	return func(e fsnotify.Event) {
		mu.Lock()
		defer mu.Unlock()
		log.Println("Config file changed:", e.Name)

		current, readErr := os.ReadFile(file)
		var verr error
		if readErr != nil {
			verr = readErr
		} else {
			verr = validateLoaded(secretKeys)
		}
		if verr == nil {
			lastGood = current
			return
		}
		log.Printf("Config reload rejected, keeping previous config: %v", verr)
		if len(lastGood) == 0 {
			return
		}
		viper.SetConfigType("yaml")
		if err := viper.ReadConfig(bytes.NewReader(lastGood)); err != nil {
			log.Printf("Config rollback failed: %v", err)
		}
	}
}
