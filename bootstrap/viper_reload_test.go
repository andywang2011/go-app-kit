package bootstrap

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
)

const (
	goodProd1 = "app:\n  env: production\n  port: 8001\nmysql:\n  default:\n    password: pw-one-strong\njwt:\n  secret: jwt-one-strong-padded-to-32-characters\nsecurity:\n  blind_index_key: bik-one-strong-padded-to-32-characters\n"
	goodProd2 = "app:\n  env: production\n  port: 8002\nmysql:\n  default:\n    password: pw-two-strong\njwt:\n  secret: jwt-two-strong-padded-to-32-characters\nsecurity:\n  blind_index_key: bik-two-strong-padded-to-32-characters\n"
	badEnv    = "app:\n  env: prod\n  port: 9999\n"
	badSecret = "app:\n  env: production\n  port: 9998\nmysql:\n  default:\n    password: changeme\njwt:\n  secret: jwt-two-strong-padded-to-32-characters\nsecurity:\n  blind_index_key: bik-two-strong-padded-to-32-characters\n"
)

func writeConf(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func setupReload(t *testing.T, initial string, validate Validator) (path string, reload func() error) {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)
	path = filepath.Join(t.TempDir(), "conf.yaml")
	writeConf(t, path, initial)
	viper.SetConfigFile(path)
	if err := viper.ReadInConfig(); err != nil {
		t.Fatal(err)
	}
	return path, func() error { return applyReload(path, validate) }
}

// S-064: a file that fails validation never reaches the live config.
func TestReload_InvalidFileIsNeverApplied(t *testing.T) {
	for name, content := range map[string]string{"app.env": badEnv, "secret": badSecret, "yaml": "app: [", "empty": ""} {
		path, reload := setupReload(t, goodProd1, testValidate)
		writeConf(t, path, content)
		if err := reload(); err == nil {
			t.Fatalf("%s: reload accepted", name)
		}
		if got := viper.GetInt("app.port"); got != 8001 {
			t.Fatalf("%s: app.port = %d, want previous 8001", name, got)
		}
		if got := viper.GetString("mysql.default.password"); got != "pw-one-strong" {
			t.Fatalf("%s: password = %q, want previous", name, got)
		}
	}
}

func TestReload_ValidChangeIsApplied(t *testing.T) {
	path, reload := setupReload(t, goodProd1, testValidate)
	writeConf(t, path, goodProd2)
	if err := reload(); err != nil {
		t.Fatal(err)
	}
	if got := viper.GetInt("app.port"); got != 8002 {
		t.Fatalf("port = %d", got)
	}
}

func TestReload_UnreadableFileKeepsPrevious(t *testing.T) {
	path, reload := setupReload(t, goodProd1, testValidate)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := reload(); err == nil {
		t.Fatal("expected a read error")
	}
	if got := viper.GetInt("app.port"); got != 8001 {
		t.Fatalf("app.port = %d, want previous", got)
	}
}

func TestReload_CustomSecretKeys(t *testing.T) {
	path, reload := setupReload(t, "app:\n  env: production\ncustom:\n  key: good-value\n", Secrets(nil, SecretRule{Key: "custom.key"}))
	writeConf(t, path, "app:\n  env: production\ncustom:\n  key: changeme\n")
	if err := reload(); err == nil {
		t.Fatal("placeholder accepted")
	}
	if got := viper.GetString("custom.key"); got != "good-value" {
		t.Fatalf("custom.key = %q, want previous", got)
	}
}

// The watcher picks up an atomic rename (how go-nacos writes the file).
func TestWatchConfig_AppliesRenamedFile(t *testing.T) {
	path, _ := setupReload(t, goodProd1, testValidate)
	results := make(chan error, 8)
	stop, err := watchConfig(path, testValidate, func(err error) { results <- err })
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	tmp := path + ".tmp"
	writeConf(t, tmp, goodProd2)
	if err := os.Rename(tmp, path); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-results:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("change not noticed")
	}
	stop()
	if got := viper.GetInt("app.port"); got != 8002 {
		t.Fatalf("port = %d", got)
	}
}

// SetupViperFromPath loads a valid production config. The watcher it
// starts is not exercised here: viper is not safe for concurrent use, so a test
// that reads viper while the watcher goroutine reloads would race. The reload
// logic is covered through applyReload and watchConfig above.
func TestSetupViperFromPath_ValidProductionConfig(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	dir := t.TempDir()
	writeConf(t, filepath.Join(dir, "conf.yaml"), goodProd1)
	if err := SetupViperFromPath(dir, testValidate); err != nil {
		t.Fatalf("SetupViperFromPath: %v", err)
	}
	if got := viper.GetInt("app.port"); got != 8001 {
		t.Fatalf("port = %d", got)
	}
}

func TestSetupViperFromPath_PlaceholderSecretRejectedAtStartup(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	dir := t.TempDir()
	writeConf(t, filepath.Join(dir, "conf.yaml"), badSecret)
	if err := SetupViperFromPath(dir, testValidate); err == nil {
		t.Fatal("expected error for placeholder secret")
	}
}

func TestSetupViperFromPath_MissingFile(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	if err := SetupViperFromPath(t.TempDir(), testValidate); err == nil {
		t.Fatal("expected error for missing conf.yaml")
	}
}

func TestSetupViperFromPath_InvalidInitialConfigRejected(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	dir := t.TempDir()
	writeConf(t, filepath.Join(dir, "conf.yaml"), badEnv)
	if err := SetupViperFromPath(dir, testValidate); err == nil {
		t.Fatal("expected error for invalid app.env")
	}
}
