package bootstrap

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/spf13/viper"
)

const (
	goodProd = "app:\n  env: production\n  port: 8001\nmysql:\n  default:\n    address: db:3306\n    password: pw-one-strong\n    max_open_conns: 20\njwt:\n  secret: jwt-one-strong-padded-to-32-characters\nsecurity:\n  blind_index_key: bik-one-strong-padded-to-32-characters\n"
	defaults = "app:\n  env: development\n  port: 8080\nmysql:\n  default:\n    address: 127.0.0.1:3306\n    password: \"\"\n    max_open_conns: 10\n"
)

func envMap(m map[string]string) Getenv {
	return func(k string) string { return m[k] }
}

func writeFile(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "conf.yaml")
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func load(t *testing.T, opts LoadOptions) (*Config, error) {
	t.Helper()
	opts.SkipGlobalViper = true
	if opts.Getenv == nil {
		opts.Getenv = envMap(nil)
	}
	c, err := Load(context.Background(), opts)
	if c != nil {
		t.Cleanup(c.Close)
	}
	return c, err
}

func TestLoad_LayersOverrideInOrder(t *testing.T) {
	override := writeFile(t, "mysql:\n  default:\n    address: prod-db:3306\n")
	c, err := load(t, LoadOptions{Sources: []Source{
		Embedded("defaults", []byte(defaults)),
		OptionalFile(override),
	}})
	if err != nil {
		t.Fatal(err)
	}
	s := c.Current()
	if got := s.String("mysql.default.address"); got != "prod-db:3306" {
		t.Fatalf("address = %q", got)
	}
	if got := s.Int("mysql.default.max_open_conns"); got != 10 {
		t.Fatalf("untouched key lost: max_open_conns = %d", got)
	}
}

func TestLoad_EnvOverridesAndFileSecrets(t *testing.T) {
	secret := filepath.Join(t.TempDir(), "pw")
	if err := os.WriteFile(secret, []byte("from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	c, err := load(t, LoadOptions{
		Sources: []Source{Embedded("defaults", []byte(defaults))},
		Getenv: envMap(map[string]string{
			"APP_MYSQL_DEFAULT_ADDRESS":        "env-db:3306",
			"APP_MYSQL_DEFAULT_PASSWORD_FILE":  secret,
			"APP_MYSQL_DEFAULT_MAX_OPEN_CONNS": "50",
		}),
	})
	if err != nil {
		t.Fatal(err)
	}
	s := c.Current()
	if s.String("mysql.default.address") != "env-db:3306" || s.Int("mysql.default.max_open_conns") != 50 {
		t.Fatalf("env not applied: %v", s.AllSettings())
	}
	if got := s.String("mysql.default.password"); got != "from-file" {
		t.Fatalf("password = %q, want trimmed file content", got)
	}
}

func TestLoad_CustomEnvPrefix(t *testing.T) {
	c, err := load(t, LoadOptions{
		Sources:   []Source{Embedded("defaults", []byte(defaults))},
		EnvPrefix: "SVC",
		Getenv:    envMap(map[string]string{"SVC_APP_PORT": "9000", "APP_APP_PORT": "1"}),
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Current().Int("app.port"); got != 9000 {
		t.Fatalf("app.port = %d", got)
	}
}

func TestLoad_EnvAndFileBothSetIsRejected(t *testing.T) {
	_, err := load(t, LoadOptions{
		Sources: []Source{Embedded("defaults", []byte(defaults))},
		Getenv: envMap(map[string]string{
			"APP_MYSQL_DEFAULT_PASSWORD":      "a",
			"APP_MYSQL_DEFAULT_PASSWORD_FILE": "/x",
		}),
	})
	if err == nil || !strings.Contains(err.Error(), "both") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoad_MissingSecretFileFailsWithoutLeakingPath(t *testing.T) {
	_, err := load(t, LoadOptions{
		Sources: []Source{Embedded("defaults", []byte(defaults))},
		Getenv:  envMap(map[string]string{"APP_MYSQL_DEFAULT_PASSWORD_FILE": "/no/such/secret-file"}),
	})
	if err == nil {
		t.Fatal("missing secret file must fail closed")
	}
	if strings.Contains(err.Error(), "secret-file") {
		t.Fatalf("error repeats the path: %v", err)
	}
}

func TestLoad_ValidateRejectsPlaceholderSecret(t *testing.T) {
	_, err := load(t, LoadOptions{
		Sources:  []Source{File(writeFile(t, strings.Replace(goodProd, "pw-one-strong", "changeme", 1)))},
		Validate: testValidate,
	})
	if err == nil || !strings.Contains(err.Error(), "mysql.default.password") {
		t.Fatalf("err = %v", err)
	}
	if _, err := load(t, LoadOptions{Sources: []Source{File(writeFile(t, goodProd))}, Validate: testValidate}); err != nil {
		t.Fatal(err)
	}
}

func TestLoad_SourceErrors(t *testing.T) {
	if _, err := load(t, LoadOptions{Sources: []Source{File(filepath.Join(t.TempDir(), "missing.yaml"))}}); err == nil {
		t.Fatal("File: missing file must fail")
	}
	if _, err := load(t, LoadOptions{Sources: []Source{File("")}}); err == nil {
		t.Fatal("File: empty path must fail")
	}
	if _, err := load(t, LoadOptions{Sources: []Source{OptionalFile(""), OptionalFile(filepath.Join(t.TempDir(), "x.yaml")), nil}}); err != nil {
		t.Fatalf("OptionalFile: %v", err)
	}
	if _, err := load(t, LoadOptions{Sources: []Source{Embedded("bad", []byte("a: [unclosed"))}}); err == nil {
		t.Fatal("invalid yaml must fail")
	}
}

func TestLoad_KeysAreCaseInsensitive(t *testing.T) {
	c, err := load(t, LoadOptions{Sources: []Source{
		Embedded("a", []byte("App:\n  Port: 1\n")),
		Embedded("b", []byte("app:\n  port: 2\n")),
	}})
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Current().Int("APP.PORT"); got != 2 {
		t.Fatalf("app.port = %d", got)
	}
}

func TestLoad_PublishesGlobalViperOnce(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	src := &fakeWatcher{layer: map[string]any{"app": map[string]any{"port": 1}}}
	c, err := Load(context.Background(), LoadOptions{Sources: []Source{src}, Getenv: envMap(nil)})
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	if viper.GetInt("app.port") != 1 {
		t.Fatalf("global viper app.port = %d", viper.GetInt("app.port"))
	}
	src.set(map[string]any{"app": map[string]any{"port": 2}})
	if c.Current().Int("app.port") != 2 {
		t.Fatal("snapshot not reloaded")
	}
	if viper.GetInt("app.port") != 1 {
		t.Fatal("reload must not modify the global viper")
	}
}

// fakeWatcher is a remote-like source whose layer changes on set.
type fakeWatcher struct {
	mu       sync.Mutex
	layer    map[string]any
	onChange func()
	watchCtx context.Context
	watchErr error
}

func (f *fakeWatcher) Name() string { return "fake" }

func (f *fakeWatcher) Load(context.Context) (map[string]any, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.layer, nil
}

func (f *fakeWatcher) Watch(ctx context.Context, onChange func()) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.watchCtx, f.onChange = ctx, onChange
	return f.watchErr
}

func (f *fakeWatcher) set(layer map[string]any) {
	f.mu.Lock()
	f.layer = layer
	cb := f.onChange
	f.mu.Unlock()
	cb()
}

func TestReload_InvalidChangeKeepsPrevious(t *testing.T) {
	good, _ := ParseYAML([]byte(goodProd))
	src := &fakeWatcher{layer: good}
	var results []error
	c, err := load(t, LoadOptions{
		Sources:  []Source{src},
		Validate: testValidate,
		OnReload: func(err error) { results = append(results, err) },
	})
	if err != nil {
		t.Fatal(err)
	}
	bad, _ := ParseYAML([]byte("app:\n  env: prod\n"))
	src.set(bad)
	if c.Current().String("app.env") != "production" {
		t.Fatal("invalid reload went live")
	}
	next, _ := ParseYAML([]byte(strings.Replace(goodProd, "8001", "8002", 1)))
	src.set(next)
	if c.Current().Int("app.port") != 8002 {
		t.Fatal("valid reload not applied")
	}
	if len(results) != 2 || results[0] == nil || results[1] != nil {
		t.Fatalf("OnReload results = %v", results)
	}
}

func TestReload_EnvStillAppliesAfterReload(t *testing.T) {
	src := &fakeWatcher{layer: map[string]any{"app": map[string]any{"port": 1, "name": "a"}}}
	c, err := load(t, LoadOptions{Sources: []Source{src}, Getenv: envMap(map[string]string{"APP_APP_PORT": "7"})})
	if err != nil {
		t.Fatal(err)
	}
	src.set(map[string]any{"app": map[string]any{"port": 2, "name": "b"}})
	s := c.Current()
	if s.Int("app.port") != 7 || s.String("app.name") != "b" {
		t.Fatalf("after reload: %v", s.AllSettings())
	}
}

func TestLoad_WatchErrorAndCancel(t *testing.T) {
	src := &fakeWatcher{layer: map[string]any{}, watchErr: errors.New("boom")}
	if _, err := load(t, LoadOptions{Sources: []Source{src}}); err == nil || !strings.Contains(err.Error(), "boom") {
		t.Fatalf("err = %v", err)
	}
	if src.watchCtx.Err() == nil {
		t.Fatal("watch ctx not cancelled after failed Load")
	}
	ok := &fakeWatcher{layer: map[string]any{}}
	c, err := load(t, LoadOptions{Sources: []Source{ok}})
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	if ok.watchCtx.Err() == nil {
		t.Fatal("Close did not cancel the watch")
	}
}

func TestSnapshot_ConcurrentReadsDuringReload(t *testing.T) {
	src := &fakeWatcher{layer: map[string]any{"app": map[string]any{"port": 1}}}
	c, err := load(t, LoadOptions{Sources: []Source{src}})
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 200; j++ {
				_ = c.Current().Int("app.port")
				_ = c.Current().AllSettings()
			}
		}()
	}
	for i := 2; i < 50; i++ {
		src.set(map[string]any{"app": map[string]any{"port": i}})
	}
	wg.Wait()
}

func TestSnapshot_IsolatedFromSourceMaps(t *testing.T) {
	layer := map[string]any{"app": map[string]any{"port": 1}}
	c, err := load(t, LoadOptions{Sources: []Source{&fakeWatcher{layer: layer}}})
	if err != nil {
		t.Fatal(err)
	}
	layer["app"].(map[string]any)["port"] = 99
	all := c.Current().AllSettings()
	all["app"].(map[string]any)["port"] = 98
	if c.Current().Int("app.port") != 1 {
		t.Fatal("snapshot shares maps with its source or callers")
	}
}

func TestSnapshot_Accessors(t *testing.T) {
	c, err := load(t, LoadOptions{Sources: []Source{Embedded("x", []byte(
		"a:\n  s: v\n  i: 3\n  b: true\n  f: 1.5\n  d: 1500ms\n  l: [x, y]\n  sub:\n    k: w\n"))}})
	if err != nil {
		t.Fatal(err)
	}
	s := c.Current()
	var sub struct{ K string }
	if err := s.UnmarshalKey("a.sub", &sub); err != nil {
		t.Fatal(err)
	}
	if s.String("a.s") != "v" || s.Int64("a.i") != 3 || !s.Bool("a.b") || s.Float64("a.f") != 1.5 ||
		s.Duration("a.d").Milliseconds() != 1500 || len(s.StringSlice("a.l")) != 2 || sub.K != "w" ||
		!s.IsSet("a.s") || s.IsSet("a.none") || s.Get("a.s") != "v" {
		t.Fatalf("accessors: %v", s.AllSettings())
	}
}
