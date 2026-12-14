package bootstrap

import (
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/viper"
)

// Validator checks a loaded configuration before it goes live, at startup and
// on every reload. get reads one key (viper dotted path).
type Validator func(get func(key string) string) error

// All runs every non-nil validator and returns the first error.
func All(vs ...Validator) Validator {
	return func(get func(string) string) error {
		for _, v := range vs {
			if v == nil {
				continue
			}
			if err := v(get); err != nil {
				return err
			}
		}
		return nil
	}
}

// OneOf requires key to hold one of allowed (for example the environment
// names your deployment uses).
func OneOf(key string, allowed ...string) Validator {
	return func(get func(string) string) error {
		if v := get(key); !slices.Contains(allowed, v) {
			return fmt.Errorf("bootstrap: %s=%q is not one of %v", key, v, allowed)
		}
		return nil
	}
}

// Unless skips v when key holds one of values, for example secret checks on a
// local development profile.
func Unless(key string, values []string, v Validator) Validator {
	return func(get func(string) string) error {
		if slices.Contains(values, get(key)) || v == nil {
			return nil
		}
		return v(get)
	}
}

// SecretRule names a secret key and its shortest acceptable length.
type SecretRule struct {
	Key    string
	MinLen int
}

// Secrets rejects empty, placeholder (IsPlaceholderSecret or one of
// placeholders, compared case-insensitively) or too-short values. Pass the
// sample values of your config template as placeholders so a copied template
// never reaches a shared environment.
func Secrets(placeholders []string, rules ...SecretRule) Validator {
	extra := make(map[string]struct{}, len(placeholders))
	for _, p := range placeholders {
		extra[strings.ToLower(strings.TrimSpace(p))] = struct{}{}
	}
	return func(get func(string) string) error {
		var bad []string
		for _, r := range rules {
			v := strings.TrimSpace(get(r.Key))
			_, listed := extra[strings.ToLower(v)]
			if listed || IsPlaceholderSecret(v) || len(v) < r.MinLen {
				bad = append(bad, r.Key)
			}
		}
		if len(bad) > 0 {
			return fmt.Errorf("bootstrap: secrets missing, placeholder or too short: %s", strings.Join(bad, ", "))
		}
		return nil
	}
}

var placeholderSecrets = map[string]struct{}{
	"": {}, "x": {}, "xx": {}, "xxx": {}, "xxxx": {}, "xxxxx": {}, "xxxxxx": {},
	"123456": {}, "12345678": {}, "changeme": {}, "change-me": {}, "password": {},
	"secret": {}, "test": {}, "example": {}, "local": {}, "guest": {}, "todo": {},
	"0123456789abcdef": {},
	"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef": {},
	"fedcba9876543210fedcba9876543210fedcba9876543210fedcba9876543210": {},
}

// IsPlaceholderSecret reports whether v is empty, a well-known unsafe value,
// or a template marker in angle brackets ("<run openssl rand -hex 32>").
func IsPlaceholderSecret(v string) bool {
	v = strings.TrimSpace(v)
	if _, ok := placeholderSecrets[strings.ToLower(v)]; ok {
		return true
	}
	return len(v) >= 2 && strings.HasPrefix(v, "<") && strings.HasSuffix(v, ">")
}

// ApplyEnvOverrides enables APP_* environment overrides for nested keys
// (e.g. APP_MYSQL_DEFAULT_PASSWORD → mysql.default.password).
func ApplyEnvOverrides() {
	viper.SetEnvPrefix("APP")
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	viper.AutomaticEnv()
}
