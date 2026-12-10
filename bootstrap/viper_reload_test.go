package bootstrap

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/andywang2011/go-app-kit/def"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

const (
	goodProd1 = "app:\n  env: production\n  port: 8001\nmysql:\n  default:\n    password: pw-one-strong\njwt:\n  secret: jwt-one-strong-padded-to-32-characters\nsecurity:\n  blind_index_key: bik-one-strong-padded-to-32-characters\n"
	goodProd2 = "app:\n  env: production\n  port: 8002\nmysql:\n  default:\n    password: pw-two-strong\njwt:\n  secret: jwt-two-strong-padded-to-32-characters\nsecurity:\n  blind_index_key: bik-two-strong-padded-to-32-characters\n"
	badEnv    = "app:\n  env: prod\n  port: 9999\n"
	badSecret = "app:\n  env: production\n  port: 9998\nmysql:\n  default:\n    password: changeme\njwt:\n  secret: jwt-two-strong-padded-to-32-characters\nsecurity:\n  blind_index_key: bik-two-strong-padded-to-32-characters\n"
)

// loadLikeWatcher mimics what viper's file watcher does before it calls the
// OnConfigChange callback: re-read the file into the global viper.
func loadLikeWatcher(t *testing.T) {
	t.Helper()
	if err := viper.ReadInConfig(); err != nil {
		t.Fatalf("ReadInConfig: %v", err)
	}
}

func writeConf(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func setupGuard(t *testing.T, initial string) (path string, guard func(fsnotify.Event)) {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)
	path = filepath.Join(t.TempDir(), "conf.yaml")
	writeConf(t, path, initial)
	viper.SetConfigFile(path)
	loadLikeWatcher(t)
	return path, newReloadGuard(path, nil)
}

// S-064: a reload that fails app.env validation keeps the previous config.
func TestReloadGuard_InvalidAppEnvKeepsPrevious(t *testing.T) {
	path, guard := setupGuard(t, goodProd1)

	writeConf(t, path, badEnv)
	loadLikeWatcher(t)
	if viper.GetString("app.env") != "prod" {
		t.Fatal("precondition: bad file should have been loaded by the watcher")
	}
	guard(fsnotify.Event{Name: path})

	if got := viper.GetString("app.env"); got != def.EnvProduction {
		t.Fatalf("app.env = %q, want previous %q", got, def.EnvProduction)
	}
	if got := viper.GetInt("app.port"); got != 8001 {
		t.Fatalf("app.port = %d, want previous 8001", got)
	}
}

// A reload that leaves a placeholder secret in a production config is rejected.
func TestReloadGuard_PlaceholderSecretKeepsPrevious(t *testing.T) {
	path, guard := setupGuard(t, goodProd1)

	writeConf(t, path, badSecret)
	loadLikeWatcher(t)
	guard(fsnotify.Event{Name: path})

	if got := viper.GetString("mysql.default.password"); got != "pw-one-strong" {
		t.Fatalf("password = %q, want previous", got)
	}
	if got := viper.GetInt("app.port"); got != 8001 {
		t.Fatalf("app.port = %d, want previous 8001", got)
	}
}

// A valid reload is applied and becomes the new rollback point.
func TestReloadGuard_ValidChangeBecomesNewBaseline(t *testing.T) {
	path, guard := setupGuard(t, goodProd1)

	writeConf(t, path, goodProd2)
	loadLikeWatcher(t)
	guard(fsnotify.Event{Name: path})
	if got := viper.GetInt("app.port"); got != 8002 {
		t.Fatalf("valid change not kept: port = %d", got)
	}

	writeConf(t, path, badEnv)
	loadLikeWatcher(t)
	guard(fsnotify.Event{Name: path})
	if got := viper.GetInt("app.port"); got != 8002 {
		t.Fatalf("rolled back to %d, want the last valid (8002)", got)
	}
	if got := viper.GetString("mysql.default.password"); got != "pw-two-strong" {
		t.Fatalf("password = %q, want last valid", got)
	}
}

func TestReloadGuard_UnreadableFileKeepsPrevious(t *testing.T) {
	path, guard := setupGuard(t, goodProd1)
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	guard(fsnotify.Event{Name: path})
	if got := viper.GetInt("app.port"); got != 8001 {
		t.Fatalf("app.port = %d, want previous", got)
	}
}

func TestReloadGuard_CustomSecretKeys(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	path := filepath.Join(t.TempDir(), "conf.yaml")
	writeConf(t, path, "app:\n  env: production\ncustom:\n  key: good-value\n")
	viper.SetConfigFile(path)
	loadLikeWatcher(t)
	guard := newReloadGuard(path, []string{"custom.key"})

	writeConf(t, path, "app:\n  env: production\ncustom:\n  key: changeme\n")
	loadLikeWatcher(t)
	guard(fsnotify.Event{Name: path})
	if got := viper.GetString("custom.key"); got != "good-value" {
		t.Fatalf("custom.key = %q, want previous", got)
	}
}

// SetupViperFromPath loads a valid production config. The file watcher it
// starts is not exercised here: viper is not safe for concurrent use, so a test
// that reads viper while the watcher goroutine reloads would race. The reload
// logic is covered through newReloadGuard above.
func TestSetupViperFromPath_ValidProductionConfig(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	dir := t.TempDir()
	writeConf(t, filepath.Join(dir, "conf.yaml"), goodProd1)
	if err := SetupViperFromPath(dir); err != nil {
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
	if err := SetupViperFromPath(dir); err == nil {
		t.Fatal("expected error for placeholder secret")
	}
}

func TestSetupViperFromPath_MissingFile(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	if err := SetupViperFromPath(t.TempDir()); err == nil {
		t.Fatal("expected error for missing conf.yaml")
	}
}

func TestSetupViperFromPath_InvalidInitialConfigRejected(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	dir := t.TempDir()
	writeConf(t, filepath.Join(dir, "conf.yaml"), badEnv)
	if err := SetupViperFromPath(dir); err == nil {
		t.Fatal("expected error for invalid app.env")
	}
}
