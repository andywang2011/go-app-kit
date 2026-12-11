package bootstrap

import (
	"fmt"
	"strings"

	"github.com/andywang2011/go-app-kit/def"

	"github.com/spf13/viper"
)

// DefaultProdSecretKeys are the keys that must be non-placeholder outside
// development (values should come from Nacos or APP_* env).
var DefaultProdSecretKeys = []string{
	"mysql.default.password",
	"jwt.secret",
	"security.blind_index_key",
}

var placeholderSecrets = map[string]struct{}{
	"":                                  {},
	"xxx":                               {},
	"xxxx":                              {},
	"xxxxx":                             {},
	"xxxxxx":                            {},
	"123456":                            {},
	"0123456789abcdef":                  {},
	"changeme":                          {},
	"password":                          {},
	"secret":                            {},
	"token_test111":                     {},
	"sk-xxxx":                           {},
	"local":                             {},
	"guest":                             {},
	"ftppass":                           {},
	"local-dev-aes-16":                  {},
	"local-dev-jwt-secret-not-for-prod": {},
	"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef": {},
	"fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210": {},
}

// minSecretLength holds the shortest acceptable value of signing and index keys.
var minSecretLength = map[string]int{
	"jwt.secret":               32,
	"security.blind_index_key": 32,
}

// ApplyEnvOverrides enables APP_* environment overrides for nested keys
// (e.g. APP_MYSQL_DEFAULT_PASSWORD → mysql.default.password).
func ApplyEnvOverrides() {
	viper.SetEnvPrefix("APP")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()
}

// IsPlaceholderSecret reports whether v is empty or a known unsafe placeholder.
//
// A value wrapped in angle brackets ("<运行 openssl rand -hex 32 生成>") is the
// repository template's "fill me in" marker and counts as a placeholder.
func IsPlaceholderSecret(v string) bool {
	v = strings.TrimSpace(v)
	if _, ok := placeholderSecrets[strings.ToLower(v)]; ok {
		return true
	}
	return len(v) >= 2 && strings.HasPrefix(v, "<") && strings.HasSuffix(v, ">")
}

// requiresSecretValidation validates secrets for testing/staging/production
// (expect Nacos); development is skipped for local -skip_nacos work.
func requiresSecretValidation(env string) bool {
	switch env {
	case def.EnvTesting, def.EnvStaging, def.EnvProduction:
		return true
	default:
		return false
	}
}

// ValidateSecrets rejects empty/placeholder secrets for non-development
// environments. Logging AES masking was removed in go-logging v0.2; app.aes.key
// is no longer required (mobile encrypt uses aes.backend.key / aes.frontend.key).
func ValidateSecrets(env string, keys ...string) error {
	return validateSecrets(viper.GetString, env, keys)
}

func validateSecrets(get func(string) string, env string, keys []string) error {
	if !requiresSecretValidation(env) {
		return nil
	}
	if len(keys) == 0 {
		keys = DefaultProdSecretKeys
	}
	var missing []string
	for _, key := range keys {
		if key == "app.aes.key" {
			continue
		}
		v := get(key)
		if IsPlaceholderSecret(v) || len(strings.TrimSpace(v)) < minSecretLength[key] {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("%s secrets missing, placeholder or too short: %s (set via Nacos or APP_* env)", env, strings.Join(missing, ", "))
	}
	return nil
}
