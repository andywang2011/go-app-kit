package archtest

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOptionsValidate(t *testing.T) {
	if err := (Options{}).Validate(); err == nil {
		t.Fatal("empty Options should fail")
	}
	if err := (Options{ModuleRoot: "/tmp"}).Validate(); err == nil {
		t.Fatal("ModuleRoot alone should fail without rules")
	}
	if err := (Options{ModuleRoot: "/tmp", EntryGlobs: []string{"controller"}}).Validate(); err != nil {
		t.Fatalf("valid Options: %v", err)
	}
	if err := (Options{ModuleRoot: "/tmp", Rules: []Rule{{TopDir: "service"}}}).Validate(); err != nil {
		t.Fatalf("valid Rules-only Options: %v", err)
	}
}

func TestRunFakeTree(t *testing.T) {
	root := filepath.Join("testdata", "fake_module")
	if _, err := os.Stat(root); err != nil {
		t.Fatalf("testdata missing: %v", err)
	}
	opts := Options{
		ModuleRoot: root,
		ModulePath: "example.com/fake",
		EntryGlobs: []string{"controller", "controller/*"},
		Rules:      DefaultServiceRules("example.com/fake"),
	}
	vs, err := Run(opts)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(vs) < 2 {
		t.Fatalf("expected violations for controller→repository and service→gin, got %#v", vs)
	}
	var sawRepo, sawGin bool
	for _, v := range vs {
		if v.Rule == "entry must not import repository" {
			sawRepo = true
		}
		if v.Rule == "service must not import gin" {
			sawGin = true
		}
	}
	if !sawRepo || !sawGin {
		t.Fatalf("missing expected violations: %#v", vs)
	}
}

func TestRunCleanTree(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/clean\n\ngo 1.22\n")
	write("controller/ping.go", "package controller\n\nimport \"example.com/clean/service\"\n")
	write("service/ping.go", "package service\n\nimport \"example.com/clean/repository\"\n")
	write("repository/ping.go", "package repository\n")

	vs, err := Run(Options{
		ModuleRoot: root,
		EntryGlobs: []string{"controller"},
		Rules:      DefaultServiceRules("example.com/clean"),
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if len(vs) != 0 {
		t.Fatalf("clean tree violations: %#v", vs)
	}
}
