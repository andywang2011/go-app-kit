package nacos

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/andywang2011/go-app-kit/bootstrap"
	libNacos "github.com/andywang2011/go-nacos"
)

type fakeClient struct {
	content     string
	downloadErr error
	watchErr    error

	mu        sync.Mutex
	downloads int
	onChange  func([]byte) error
	closed    chan struct{}
}

func newFake(content string) *fakeClient {
	return &fakeClient{content: content, closed: make(chan struct{})}
}

func (f *fakeClient) Download(context.Context) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.downloads++
	return f.content, f.downloadErr
}

func (f *fakeClient) Watch(_ context.Context, onChange func([]byte) error) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.onChange = onChange
	return f.watchErr
}

func (f *fakeClient) Close() error {
	select {
	case <-f.closed:
	default:
		close(f.closed)
	}
	return nil
}

func (f *fakeClient) push(t *testing.T, content string) error {
	t.Helper()
	f.mu.Lock()
	cb := f.onChange
	f.mu.Unlock()
	if cb == nil {
		t.Fatal("no watch registered")
	}
	return cb([]byte(content))
}

func env(extra map[string]string) bootstrap.Getenv {
	m := map[string]string{
		EnvServer: "127.0.0.1", EnvPort: "8848", EnvNamespace: "ns1", EnvDataID: "app.yaml",
	}
	for k, v := range extra {
		m[k] = v
	}
	return func(k string) string { return m[k] }
}

func newSource(fake *fakeClient, getenv bootstrap.Getenv, got *libNacos.Config) *Source {
	return New(Options{
		Getenv: getenv,
		ClientFactory: func(cfg libNacos.Config) (Client, error) {
			if got != nil {
				*got = cfg
			}
			return fake, nil
		},
	})
}

func loadWith(ctx context.Context, t *testing.T, src *Source, onReload func(error)) (*bootstrap.Config, error) {
	t.Helper()
	return bootstrap.Load(ctx, bootstrap.LoadOptions{
		Sources: []bootstrap.Source{
			bootstrap.Embedded("defaults", []byte("app:\n  env: development\n  port: 8080\n  name: svc\n")),
			src,
		},
		Getenv:          func(string) string { return "" },
		SkipGlobalViper: true,
		OnReload:        onReload,
		Validate:        bootstrap.OneOf("app.env", "development", "production"),
	})
}

func TestSource_LoadOverridesDefaultsAndWatches(t *testing.T) {
	fake := newFake("app:\n  env: production\n  port: 9000\n")
	var gotCfg libNacos.Config
	src := newSource(fake, env(map[string]string{EnvGroup: "g1", EnvUsername: "u", EnvPassword: "p"}), &gotCfg)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	var reloads []error
	c, err := loadWith(ctx, t, src, func(err error) { reloads = append(reloads, err) })
	if err != nil {
		t.Fatal(err)
	}
	s := c.Current()
	if s.Int("app.port") != 9000 || s.String("app.name") != "svc" {
		t.Fatalf("merged = %v", s.AllSettings())
	}
	if gotCfg.DataID != "app.yaml" || gotCfg.Group != "g1" || gotCfg.NamespaceID != "ns1" || gotCfg.Password != "p" {
		t.Fatalf("client config = %+v", gotCfg)
	}

	if err := fake.push(t, "app:\n  env: production\n  port: 9001\n"); err != nil {
		t.Fatal(err)
	}
	if c.Current().Int("app.port") != 9001 {
		t.Fatal("change not applied")
	}
	// Invalid YAML is ignored; an invalid config is rejected by Validate.
	if err := fake.push(t, "app: [broken"); err == nil {
		t.Fatal("invalid yaml should be reported to the SDK callback")
	}
	_ = fake.push(t, "app:\n  env: prod\n")
	if c.Current().String("app.env") != "production" || c.Current().Int("app.port") != 9001 {
		t.Fatalf("rejected change went live: %v", c.Current().AllSettings())
	}
	if len(reloads) != 2 || reloads[0] != nil || reloads[1] == nil {
		t.Fatalf("reloads = %v", reloads)
	}
	if fake.downloads != 1 {
		t.Fatalf("downloads = %d, want 1 (reloads use the cache)", fake.downloads)
	}

	cancel()
	select {
	case <-fake.closed:
	case <-time.After(2 * time.Second):
		t.Fatal("client not closed when ctx is done")
	}
}

func TestSource_ErrorsFailClosed(t *testing.T) {
	ctx := context.Background()
	cases := map[string]*fakeClient{
		"download": {downloadErr: errors.New("down"), closed: make(chan struct{})},
		"yaml":     newFake("a: [x"),
		"watch":    {content: "app:\n  env: development\n", watchErr: errors.New("nope"), closed: make(chan struct{})},
	}
	for name, fake := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := loadWith(ctx, t, newSource(fake, env(nil), nil), nil); err == nil {
				t.Fatal("Load should fail")
			}
		})
	}
	factoryErr := New(Options{Getenv: env(nil), ClientFactory: func(libNacos.Config) (Client, error) { return nil, errors.New("x") }})
	if _, err := loadWith(ctx, t, factoryErr, nil); err == nil {
		t.Fatal("factory error should fail Load")
	}
	if err := New(Options{}).Watch(ctx, func() {}); err == nil {
		t.Fatal("Watch before Load should fail")
	}
}

func TestConfigFromEnv(t *testing.T) {
	if _, err := ConfigFromEnv(func(string) string { return "" }); err == nil ||
		!strings.Contains(err.Error(), EnvDataID) || !strings.Contains(err.Error(), EnvServer) {
		t.Fatalf("missing vars: err = %v", err)
	}
	if _, err := ConfigFromEnv(env(map[string]string{EnvPort: "x"})); err == nil {
		t.Fatal("bad port accepted")
	}
	if _, err := ConfigFromEnv(env(map[string]string{EnvGrpcPort: "x"})); err == nil {
		t.Fatal("bad grpc port accepted")
	}
	cfg, err := ConfigFromEnv(env(map[string]string{EnvGrpcPort: "9999"}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Group != DefaultGroup || cfg.GrpcPort != 9999 || cfg.Port != 8848 {
		t.Fatalf("cfg = %+v", cfg)
	}

	pw := filepath.Join(t.TempDir(), "pw")
	if err := os.WriteFile(pw, []byte("secret\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err = ConfigFromEnv(env(map[string]string{EnvUsername: "u", EnvPasswordFile: pw}))
	if err != nil || cfg.Password != "secret" {
		t.Fatalf("password file: %q %v", cfg.Password, err)
	}
	if _, err := ConfigFromEnv(env(map[string]string{EnvPasswordFile: pw, EnvPassword: "x"})); err == nil {
		t.Fatal("password and password file both set accepted")
	}
	if _, err := ConfigFromEnv(env(map[string]string{EnvPasswordFile: pw + ".missing"})); err == nil {
		t.Fatal("missing password file accepted")
	}
}

func TestSource_ExplicitConfig(t *testing.T) {
	cfg := libNacos.Config{Address: "127.0.0.1", Port: 8848, NamespaceID: "n", DataID: "d", Group: "g"}
	fake := newFake("app:\n  env: development\n")
	var got libNacos.Config
	src := New(Options{Config: &cfg, ClientFactory: func(c libNacos.Config) (Client, error) { got = c; return fake, nil }})
	if _, err := loadWith(context.Background(), t, src, nil); err != nil {
		t.Fatal(err)
	}
	if got.DataID != "d" {
		t.Fatalf("got = %+v", got)
	}
}
