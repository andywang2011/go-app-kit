package bootstrap

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestRunContext_LoadsConfDirIntoViper(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "conf.yaml"), []byte("app:\n  env: development\n  port: 8080\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	viper.Reset()
	t.Cleanup(viper.Reset)
	opts := DefaultOptions()
	opts.ConfigDir = dir
	opts.SkipNacosFlag = "Y"
	opts.Validate = testValidate
	opts.Getenv = envMap(map[string]string{"APP_APP_PORT": "9"})
	if err := RunContext(context.Background(), opts); err != nil {
		t.Fatal(err)
	}
	if viper.GetString("app.env") != "development" || viper.GetInt("app.port") != 9 {
		t.Fatalf("viper = %v", viper.AllSettings())
	}
}

func TestRunContext_NacosNotSkippedFails(t *testing.T) {
	opts := DefaultOptions()
	opts.Getenv = envMap(nil)
	if err := Run(opts); !errors.Is(err, ErrNacosMoved) {
		t.Fatalf("err = %v, want ErrNacosMoved", err)
	}
	opts.Getenv = envMap(map[string]string{EnvNacosSkip: "Y"})
	opts.ConfigDir = t.TempDir() // no conf.yaml
	if err := Run(opts); err == nil || errors.Is(err, ErrNacosMoved) {
		t.Fatalf("NACOS_SKIP=Y should reach the file load, got %v", err)
	}
}
