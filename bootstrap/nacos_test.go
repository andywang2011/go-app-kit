package bootstrap

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"testing"

	libNacos "github.com/andywang2011/go-nacos"
)

type fakeNacos struct {
	content     string
	downloadErr error
	watchErr    error

	mu       sync.Mutex
	dlCtx    context.Context
	watchCtx context.Context
	onChange func([]byte) error
}

func (f *fakeNacos) Download(ctx context.Context) (string, error) {
	f.mu.Lock()
	f.dlCtx = ctx
	f.mu.Unlock()
	return f.content, f.downloadErr
}

func (f *fakeNacos) Watch(ctx context.Context, onChange func([]byte) error) error {
	f.mu.Lock()
	f.watchCtx = ctx
	f.onChange = onChange
	f.mu.Unlock()
	return f.watchErr
}

type ctxKey struct{}

func nacosEnv(t *testing.T) (metaPath, confPath string) {
	t.Helper()
	dir := t.TempDir()
	metaPath = filepath.Join(dir, "nacos.yaml")
	if err := os.WriteFile(metaPath, []byte("ns1:\n  data_id: app.yaml\n  group: g\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	confPath = filepath.Join(dir, "conf.yaml")
	t.Setenv(EnvNacosNamespace, "ns1")
	t.Setenv(EnvNacosServer, "127.0.0.1")
	t.Setenv(EnvNacosPort, "8848")
	t.Setenv(EnvNacosUsername, "u")
	t.Setenv(EnvNacosPassword, "p")
	t.Setenv(EnvNacosSkip, "")
	return metaPath, confPath
}

func TestSyncFromNacosContext_PassesContextToWatch(t *testing.T) {
	meta, conf := nacosEnv(t)
	fake := &fakeNacos{content: "app:\n  env: development\n"}
	ctx, cancel := context.WithCancel(context.WithValue(context.Background(), ctxKey{}, "v"))
	defer cancel()

	var changeErr error
	changed := false
	err := SyncFromNacosContext(ctx, NacosOptions{
		ConfigPath:    conf,
		MetaPaths:     []string{meta},
		ClientFactory: func(libNacos.Config) (NacosClient, error) { return fake, nil },
		OnNacosChange: func(err error) { changed = true; changeErr = err },
	})
	if err != nil {
		t.Fatal(err)
	}
	if fake.dlCtx.Value(ctxKey{}) != "v" || fake.watchCtx.Value(ctxKey{}) != "v" {
		t.Fatal("ctx not propagated to Download/Watch")
	}
	cancel()
	if fake.watchCtx.Err() == nil {
		t.Fatal("watch ctx must be cancellable")
	}
	got, err := os.ReadFile(conf)
	if err != nil || string(got) != fake.content {
		t.Fatalf("conf = %q err=%v", got, err)
	}

	if err := fake.onChange([]byte("new: 1\n")); err != nil {
		t.Fatal(err)
	}
	if !changed || changeErr != nil {
		t.Fatalf("changed=%v err=%v", changed, changeErr)
	}
	got, _ = os.ReadFile(conf)
	if string(got) != "new: 1\n" {
		t.Fatalf("conf after change = %q", got)
	}
}

func TestSyncFromNacos_BackgroundContext(t *testing.T) {
	meta, conf := nacosEnv(t)
	fake := &fakeNacos{content: "a: 1\n"}
	err := SyncFromNacos(NacosOptions{
		ConfigPath:    conf,
		MetaPaths:     []string{meta},
		ClientFactory: func(libNacos.Config) (NacosClient, error) { return fake, nil },
	})
	if err != nil || fake.watchCtx == nil {
		t.Fatalf("err=%v watchCtx=%v", err, fake.watchCtx)
	}
}

func TestSyncFromNacosContext_NilContextDefaults(t *testing.T) {
	meta, conf := nacosEnv(t)
	fake := &fakeNacos{content: "a: 1\n"}
	//lint:ignore SA1012 intentional nil context in test
	err := SyncFromNacosContext(nil, NacosOptions{ //nolint:staticcheck // SA1012: intentional nil context in test
		ConfigPath:    conf,
		MetaPaths:     []string{meta},
		ClientFactory: func(libNacos.Config) (NacosClient, error) { return fake, nil },
	})
	if err != nil || fake.watchCtx == nil {
		t.Fatalf("err=%v", err)
	}
}

func TestSyncFromNacosContext_Errors(t *testing.T) {
	ctx := context.Background()
	t.Run("skip", func(t *testing.T) {
		t.Setenv(EnvNacosSkip, "Y")
		if err := SyncFromNacosContext(ctx, NacosOptions{}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("missing namespace", func(t *testing.T) {
		t.Setenv(EnvNacosSkip, "")
		t.Setenv(EnvNacosNamespace, "")
		if err := SyncFromNacosContext(ctx, NacosOptions{}); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("missing meta", func(t *testing.T) {
		nacosEnv(t)
		if err := SyncFromNacosContext(ctx, NacosOptions{MetaPaths: []string{"/nonexistent/x.yaml"}}); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("bad env config", func(t *testing.T) {
		meta, _ := nacosEnv(t)
		t.Setenv(EnvNacosPort, "")
		if err := SyncFromNacosContext(ctx, NacosOptions{MetaPaths: []string{meta}}); err == nil {
			t.Fatal("expected error")
		}
	})
	t.Run("factory error", func(t *testing.T) {
		meta, conf := nacosEnv(t)
		boom := errors.New("factory boom")
		err := SyncFromNacosContext(ctx, NacosOptions{
			ConfigPath: conf, MetaPaths: []string{meta},
			ClientFactory: func(libNacos.Config) (NacosClient, error) { return nil, boom },
		})
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("download error", func(t *testing.T) {
		meta, conf := nacosEnv(t)
		boom := errors.New("dl boom")
		err := SyncFromNacosContext(ctx, NacosOptions{
			ConfigPath: conf, MetaPaths: []string{meta},
			ClientFactory: func(libNacos.Config) (NacosClient, error) { return &fakeNacos{downloadErr: boom}, nil },
		})
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("write error", func(t *testing.T) {
		meta, _ := nacosEnv(t)
		err := SyncFromNacosContext(ctx, NacosOptions{
			ConfigPath: "/nonexistent-dir/conf.yaml", MetaPaths: []string{meta},
			ClientFactory: func(libNacos.Config) (NacosClient, error) { return &fakeNacos{content: "a: 1"}, nil },
		})
		if err == nil {
			t.Fatal("expected write error")
		}
	})
	t.Run("watch error", func(t *testing.T) {
		meta, conf := nacosEnv(t)
		boom := errors.New("watch boom")
		err := SyncFromNacosContext(ctx, NacosOptions{
			ConfigPath: conf, MetaPaths: []string{meta},
			ClientFactory: func(libNacos.Config) (NacosClient, error) {
				return &fakeNacos{content: "a: 1", watchErr: boom}, nil
			},
		})
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v", err)
		}
	})
}

func TestRunContext_SkipNacosLoadsViper(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "conf.yaml"), []byte("app:\n  env: development\n  port: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RunContext(context.Background(), Options{SkipNacos: true, ConfigDir: dir}); err != nil {
		t.Fatal(err)
	}
	if err := Run(Options{SkipNacos: true, ConfigDir: dir}); err != nil {
		t.Fatal(err)
	}
}

func TestRunContext_PropagatesFactoryAndContext(t *testing.T) {
	meta, conf := nacosEnv(t)
	dir := filepath.Dir(conf)
	fake := &fakeNacos{content: "app:\n  env: development\n  port: 1\n"}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := RunContext(ctx, Options{
		ConfigDir:     dir,
		ConfigPath:    conf,
		MetaPaths:     []string{meta},
		ClientFactory: func(libNacos.Config) (NacosClient, error) { return fake, nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if fake.watchCtx == nil || fake.watchCtx.Err() == nil {
		t.Fatal("RunContext must pass its ctx to Watch")
	}
}

func TestRunContext_NacosErrorStopsRun(t *testing.T) {
	nacosEnv(t)
	err := RunContext(context.Background(), Options{MetaPaths: []string{"/nonexistent/nacos.yaml"}})
	if err == nil {
		t.Fatal("expected nacos sync error")
	}
}

func TestSyncFromNacosContext_InjectedGetenv(t *testing.T) {
	dir := t.TempDir()
	meta := filepath.Join(dir, "nacos.yaml")
	if err := os.WriteFile(meta, []byte("ns1:\n  data_id: app.yaml\n  group: g\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{
		EnvNacosNamespace: "ns1", EnvNacosServer: "nacos.example", EnvNacosPort: "8848",
		EnvNacosUsername: "u", EnvNacosPassword: "p",
	}
	getenv := func(k string) string { return env[k] }
	// The process environment must not matter: poison it.
	t.Setenv(EnvNacosNamespace, "from-process-env")
	t.Setenv(EnvNacosSkip, "Y")

	fake := &fakeNacos{content: "app:\n  env: development\n"}
	var got libNacos.Config
	err := SyncFromNacosContext(context.Background(), NacosOptions{
		Getenv:     getenv,
		ConfigPath: filepath.Join(dir, "conf.yaml"),
		MetaPaths:  []string{meta},
		ClientFactory: func(c libNacos.Config) (NacosClient, error) {
			got = c
			return fake, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Address != "nacos.example" || got.NamespaceID != "ns1" || got.DataID != "app.yaml" || got.Password != "p" {
		t.Fatalf("cfg = %+v", got)
	}
	if NacosSkipped(getenv, "") {
		t.Fatal("injected env must win over the process env")
	}
	if !NacosSkipped(getenv, "Y") {
		t.Fatal("flag Y must skip")
	}
}
