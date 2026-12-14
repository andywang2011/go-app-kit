package bootstrap

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func TestSetupViperFromPath(t *testing.T) {
	dir := t.TempDir()
	confPath := filepath.Join(dir, "conf.yaml")
	validYaml := "app:\n  env: " + "development" + "\n  port: 8080\n"
	if err := os.WriteFile(confPath, []byte(validYaml), 0644); err != nil {
		t.Fatal(err)
	}
	viper.Reset()
	defer viper.Reset()

	if err := SetupViperFromPath(dir, testValidate); err != nil {
		t.Fatalf("SetupViperFromPath: %v", err)
	}
	if got := viper.GetString("app.env"); got != "development" {
		t.Errorf("app.env = %q", got)
	}
}

func TestDefaultRelationPath(t *testing.T) {
	if DefaultRelationPath != "./config/conf.yaml" {
		t.Errorf("DefaultRelationPath = %q", DefaultRelationPath)
	}
}

func TestDefaultOptions(t *testing.T) {
	opts := DefaultOptions()
	if opts.ConfigDir == "" || len(opts.MetaPaths) == 0 {
		t.Fatalf("opts = %+v", opts)
	}
}
