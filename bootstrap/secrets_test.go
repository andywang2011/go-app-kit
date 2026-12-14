package bootstrap

import (
	"testing"

	"github.com/spf13/viper"
)

// testValidate mirrors what an application passes as Options.Validate.
var testValidate = All(
	OneOf("app.env", "development", "testing", "production"),
	Unless("app.env", []string{"development"}, Secrets([]string{"local-dev-jwt-secret-not-for-prod"},
		SecretRule{Key: "mysql.default.password"},
		SecretRule{Key: "jwt.secret", MinLen: 32},
		SecretRule{Key: "security.blind_index_key", MinLen: 32},
	)),
)

func getter(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func TestIsPlaceholderSecret(t *testing.T) {
	for _, v := range []string{"", "xxx", "123456", "local", "CHANGEME", "Password", "<run openssl rand -hex 32>", "  <generate me>  ", "<x>"} {
		if !IsPlaceholderSecret(v) {
			t.Errorf("IsPlaceholderSecret(%q) = false", v)
		}
	}
	for _, v := range []string{"real-secret-value-here", "a<b>", "<open"} {
		if IsPlaceholderSecret(v) {
			t.Errorf("IsPlaceholderSecret(%q) = true", v)
		}
	}
}

func TestOneOf(t *testing.T) {
	v := OneOf("app.env", "dev", "prod")
	if err := v(getter(map[string]string{"app.env": "prod"})); err != nil {
		t.Fatal(err)
	}
	for _, env := range []string{"", "Prod", "staging"} {
		if err := v(getter(map[string]string{"app.env": env})); err == nil {
			t.Errorf("env %q accepted", env)
		}
	}
}

func TestSecrets(t *testing.T) {
	ok := map[string]string{
		"app.env": "production", "mysql.default.password": "short-but-fine",
		"jwt.secret": "9f8c1d2e3b4a59687766554433221100", "security.blind_index_key": "ok-blind-index-key-32bytes-long!!",
	}
	if err := testValidate(getter(ok)); err != nil {
		t.Fatal(err)
	}
	for key, bad := range map[string]string{
		"jwt.secret":               "only-twenty-bytes!!!",
		"mysql.default.password":   "CHANGEME",
		"security.blind_index_key": "<run openssl rand -hex 32>",
	} {
		m := map[string]string{}
		for k, v := range ok {
			m[k] = v
		}
		m[key] = bad
		if err := testValidate(getter(m)); err == nil {
			t.Errorf("%s=%q accepted", key, bad)
		}
	}
	m := map[string]string{}
	for k, v := range ok {
		m[k] = v
	}
	m["jwt.secret"] = "LOCAL-DEV-JWT-SECRET-NOT-FOR-PROD"
	if err := testValidate(getter(m)); err == nil {
		t.Error("listed template placeholder accepted")
	}
}

func TestUnlessSkipsListedValues(t *testing.T) {
	if err := testValidate(getter(map[string]string{"app.env": "development"})); err != nil {
		t.Fatalf("development: %v", err)
	}
	if err := testValidate(getter(map[string]string{"app.env": "testing", "mysql.default.password": "local"})); err == nil {
		t.Fatal("testing with placeholder secrets accepted")
	}
}

func TestAllSkipsNil(t *testing.T) {
	if err := All(nil, nil)(getter(nil)); err != nil {
		t.Fatal(err)
	}
}

func TestApplyEnvOverrides(t *testing.T) {
	viper.Reset()
	defer viper.Reset()
	t.Setenv("APP_JWT_SECRET", "from-env")
	ApplyEnvOverrides()
	if got := viper.GetString("jwt.secret"); got != "from-env" {
		t.Fatalf("jwt.secret = %q, want from-env", got)
	}
}
