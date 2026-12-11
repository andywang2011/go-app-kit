package lifecycle

import (
	"context"
	"errors"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// fakeServer blocks in ListenAndServe until Shutdown (like net/http) or until
// failListen returns an error.
type fakeServer struct {
	name       string
	failListen error
	shutdownFn func(ctx context.Context) error // nil: return nil

	started  chan struct{}
	stop     chan struct{}
	once     sync.Once
	mu       sync.Mutex
	shutCtx  context.Context
	shutdown atomic.Int32
}

func newFakeServer(name string) *fakeServer {
	return &fakeServer{name: name, started: make(chan struct{}), stop: make(chan struct{})}
}

func (f *fakeServer) ListenAndServe() error {
	close(f.started)
	if f.failListen != nil {
		return f.failListen
	}
	<-f.stop
	return http.ErrServerClosed
}

func (f *fakeServer) Shutdown(ctx context.Context) error {
	f.shutdown.Add(1)
	f.mu.Lock()
	f.shutCtx = ctx
	f.mu.Unlock()
	f.once.Do(func() { close(f.stop) })
	if f.shutdownFn != nil {
		return f.shutdownFn(ctx)
	}
	return nil
}

func (f *fakeServer) ctx() context.Context {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.shutCtx
}

func sendSignal(ch chan os.Signal) { ch <- syscall.SIGTERM }

func TestServe_SignalDrainsServersThenClosesDeps(t *testing.T) {
	a, b := newFakeServer("a"), newFakeServer("b")
	sigs := make(chan os.Signal, 2)
	var order []string
	var mu sync.Mutex
	a.shutdownFn = func(context.Context) error { mu.Lock(); order = append(order, "a"); mu.Unlock(); return nil }
	b.shutdownFn = func(context.Context) error { mu.Lock(); order = append(order, "b"); mu.Unlock(); return nil }

	go func() { <-a.started; <-b.started; sendSignal(sigs) }()
	res := Serve([]Server{a, nil, b}, func(context.Context) error {
		mu.Lock()
		defer mu.Unlock()
		order = append(order, "deps")
		return nil
	}, ServeOptions{Signals: sigs, DrainTimeout: time.Second, DepsTimeout: time.Second, Exit: func(int) { t.Error("Exit must not be called") }})

	if res.ListenErr != nil || res.DrainErr != nil || res.DepsErr != nil {
		t.Fatalf("result = %+v", res)
	}
	if len(order) != 3 || order[2] != "deps" {
		t.Fatalf("order = %v, want both servers before deps", order)
	}
}

// After the drain times out, dependency closing still gets a fresh, unexpired context.
func TestServe_DepsGetFreshContextAfterDrainTimeout(t *testing.T) {
	a := newFakeServer("a")
	a.shutdownFn = func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }
	sigs := make(chan os.Signal, 2)
	go func() { <-a.started; sendSignal(sigs) }()

	var depsErrAtStart error
	var depsDeadline time.Time
	res := Serve([]Server{a}, func(ctx context.Context) error {
		depsErrAtStart = ctx.Err()
		depsDeadline, _ = ctx.Deadline()
		return nil
	}, ServeOptions{Signals: sigs, DrainTimeout: 30 * time.Millisecond, DepsTimeout: time.Second})

	if !errors.Is(res.DrainErr, context.DeadlineExceeded) {
		t.Fatalf("DrainErr = %v, want deadline exceeded", res.DrainErr)
	}
	if depsErrAtStart != nil {
		t.Fatalf("deps context was already done: %v", depsErrAtStart)
	}
	if time.Until(depsDeadline) < 500*time.Millisecond {
		t.Fatalf("deps context has only %v left, want about DepsTimeout", time.Until(depsDeadline))
	}
	if dl, ok := a.ctx().Deadline(); !ok || dl.Equal(depsDeadline) {
		t.Fatal("drain and deps must use different contexts")
	}
}

func TestServe_DrainContextUsesConfiguredTimeout(t *testing.T) {
	a := newFakeServer("a")
	sigs := make(chan os.Signal, 2)
	go func() { <-a.started; sendSignal(sigs) }()
	start := time.Now()
	Serve([]Server{a}, nil, ServeOptions{Signals: sigs, DrainTimeout: 90 * time.Second})
	dl, ok := a.ctx().Deadline()
	if !ok {
		t.Fatal("drain context has no deadline")
	}
	if d := dl.Sub(start); d < 89*time.Second {
		t.Fatalf("drain budget = %v, want about 90s (the old code used 5s)", d)
	}
}

func TestServe_DefaultTimeouts(t *testing.T) {
	a := newFakeServer("a")
	sigs := make(chan os.Signal, 2)
	go func() { <-a.started; sendSignal(sigs) }()
	var depsDL time.Time
	start := time.Now()
	Serve([]Server{a}, func(ctx context.Context) error { depsDL, _ = ctx.Deadline(); return nil }, ServeOptions{Signals: sigs})
	if dl, _ := a.ctx().Deadline(); dl.Sub(start) < 29*time.Second {
		t.Fatalf("default drain = %v, want 30s", dl.Sub(start))
	}
	if depsDL.Sub(start) < 14*time.Second {
		t.Fatalf("default deps = %v, want 15s", depsDL.Sub(start))
	}
}

// A listen failure takes the same graceful path: other servers drain, dependencies close, no os.Exit.
func TestServe_ListenFailureRunsGracefulShutdown(t *testing.T) {
	bad := newFakeServer("bad")
	bad.failListen = errors.New("address already in use")
	good := newFakeServer("good")
	var depsCalled atomic.Bool
	res := Serve([]Server{bad, good}, func(context.Context) error { depsCalled.Store(true); return nil },
		ServeOptions{Signals: make(chan os.Signal, 2), DrainTimeout: time.Second, DepsTimeout: time.Second,
			Exit: func(int) { t.Error("Exit must not be called on a listen failure") }})
	if res.ListenErr == nil || res.ListenErr.Error() != "address already in use" {
		t.Fatalf("ListenErr = %v", res.ListenErr)
	}
	if good.shutdown.Load() != 1 || bad.shutdown.Load() != 1 {
		t.Fatalf("shutdown calls good=%d bad=%d, want 1 each", good.shutdown.Load(), bad.shutdown.Load())
	}
	if !depsCalled.Load() {
		t.Fatal("dependencies were not closed after a listen failure")
	}
}

func TestServe_SecondSignalForcesExit(t *testing.T) {
	a := newFakeServer("a")
	release := make(chan struct{})
	a.shutdownFn = func(ctx context.Context) error { <-release; return nil } // drain hangs
	sigs := make(chan os.Signal, 2)
	exited := make(chan int, 1)
	go func() { <-a.started; sendSignal(sigs) }()
	go func() {
		for a.shutdown.Load() == 0 {
			time.Sleep(time.Millisecond)
		}
		sendSignal(sigs) // second signal while draining
	}()
	done := make(chan Result, 1)
	go func() {
		done <- Serve([]Server{a}, nil, ServeOptions{Signals: sigs, DrainTimeout: 10 * time.Second,
			Exit: func(code int) { exited <- code; close(release) }})
	}()
	select {
	case code := <-exited:
		if code != 1 {
			t.Fatalf("exit code = %d, want 1", code)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("second signal did not force an exit")
	}
	<-done
}

func TestServe_DepsErrorIsReported(t *testing.T) {
	a := newFakeServer("a")
	sigs := make(chan os.Signal, 2)
	go func() { <-a.started; sendSignal(sigs) }()
	boom := errors.New("boom")
	res := Serve([]Server{a}, func(context.Context) error { return boom }, ServeOptions{Signals: sigs})
	if !errors.Is(res.DepsErr, boom) {
		t.Fatalf("DepsErr = %v", res.DepsErr)
	}
}

func TestServe_NoServersWaitsForSignal(t *testing.T) {
	sigs := make(chan os.Signal, 2)
	sigs <- syscall.SIGINT
	var called bool
	res := Serve(nil, func(context.Context) error { called = true; return nil }, ServeOptions{Signals: sigs})
	if !called || res.ListenErr != nil {
		t.Fatalf("called=%v res=%+v", called, res)
	}
}

func TestCloseBounded(t *testing.T) {
	if err := CloseBounded(context.Background(), "x", nil); err != nil {
		t.Fatalf("nil fn: %v", err)
	}
	boom := errors.New("boom")
	if err := CloseBounded(context.Background(), "x", func() error { return boom }); !errors.Is(err, boom) {
		t.Fatalf("err = %v", err)
	}
	var nilCtx context.Context
	if err := CloseBounded(nilCtx, "x", func() error { return nil }); err != nil {
		t.Fatalf("nil ctx: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	block := make(chan struct{})
	defer close(block)
	start := time.Now()
	err := CloseBounded(ctx, "redis", func() error { <-block; return nil })
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("err = %v, want deadline exceeded", err)
	}
	var te *CloseTimeoutError
	if !errors.As(err, &te) || te.Name != "redis" {
		t.Fatalf("err = %v, want CloseTimeoutError{redis}", err)
	}
	if err.Error() != "close redis: context deadline exceeded" {
		t.Fatalf("message = %q", err.Error())
	}
	if time.Since(start) > time.Second {
		t.Fatal("CloseBounded did not return at the deadline")
	}
}

// The closer still runs when ctx has already expired; it is just not waited for.
func TestCloseBounded_RunsFnEvenWhenContextAlreadyDone(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := make(chan struct{})
	_ = CloseBounded(ctx, "x", func() error { close(called); return nil })
	select {
	case <-called:
	case <-time.After(time.Second):
		t.Fatal("fn was never called")
	}
}
