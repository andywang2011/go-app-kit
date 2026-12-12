package lifecycle

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

// Server is the subset of *http.Server (or any listener) that Serve manages.
type Server interface {
	ListenAndServe() error
	Shutdown(ctx context.Context) error
}

// ServeOptions configures Serve.
type ServeOptions struct {
	// DrainTimeout bounds how long in-flight requests may finish after the stop
	// signal. It should exceed the servers' WriteTimeout and be no shorter than
	// the orchestrator's termination grace period for a single request. Zero
	// means 30s.
	DrainTimeout time.Duration
	// DepsTimeout bounds closing dependencies (queues, Redis, SQL, ...). It is
	// a separate budget: a slow drain does not shorten it. Zero means 15s.
	DepsTimeout time.Duration
	// Signals delivers stop signals. Nil means SIGINT and SIGTERM. A second
	// value received while shutting down forces Exit(1).
	Signals <-chan os.Signal
	// Exit is called with 1 on a second signal. Nil means os.Exit.
	Exit func(code int)
	// Logf receives progress lines. Nil discards them.
	Logf func(format string, args ...any)
}

// Result reports how Serve ended. Every field may be nil.
type Result struct {
	// ListenErr is the first listener failure (not http.ErrServerClosed). A
	// failing listener starts the same graceful shutdown as a signal.
	ListenErr error
	// DrainErr is the first error from Server.Shutdown, for example
	// context.DeadlineExceeded when requests outlived DrainTimeout.
	DrainErr error
	// DepsErr is the error from closeDeps.
	DepsErr error
}

const (
	defaultDrainTimeout = 30 * time.Second
	defaultDepsTimeout  = 15 * time.Second
)

// Serve starts every non-nil server, then blocks until a stop signal arrives or
// a listener fails. It then drains the servers with one context (DrainTimeout)
// and closes dependencies with a second, fresh context (DepsTimeout), so a slow
// drain cannot starve the dependency close. A second signal during shutdown
// calls Exit(1) at once. A listener failure never calls os.Exit or log.Fatal:
// it runs the same shutdown path and is reported in Result.ListenErr, leaving
// the caller's deferred cleanup to run.
func Serve(servers []Server, closeDeps func(ctx context.Context) error, opt ServeOptions) Result {
	logf := opt.Logf
	if logf == nil {
		logf = func(string, ...any) {}
	}
	drainTimeout := opt.DrainTimeout
	if drainTimeout <= 0 {
		drainTimeout = defaultDrainTimeout
	}
	depsTimeout := opt.DepsTimeout
	if depsTimeout <= 0 {
		depsTimeout = defaultDepsTimeout
	}
	exit := opt.Exit
	if exit == nil {
		exit = os.Exit
	}
	sigs := opt.Signals
	if sigs == nil {
		ch := make(chan os.Signal, 2)
		signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
		defer signal.Stop(ch)
		sigs = ch
	}

	var live []Server
	for _, s := range servers {
		if s != nil {
			live = append(live, s)
		}
	}

	listenErrs := make(chan error, len(live))
	for _, s := range live {
		go func(s Server) {
			if err := s.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				listenErrs <- err
				return
			}
			listenErrs <- nil
		}(s)
	}

	var res Result
	for waiting := true; waiting; {
		select {
		case <-sigs:
			logf("shutdown: stop signal received")
			waiting = false
		case err := <-listenErrs:
			if err != nil {
				res.ListenErr = err
				logf("shutdown: listener failed: %v", err)
				waiting = false
			}
		}
	}

	// A second signal while we shut down means "stop waiting".
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-sigs:
			logf("shutdown: second signal, forcing exit")
			exit(1)
		case <-done:
		}
	}()

	drainCtx, cancelDrain := context.WithTimeout(context.Background(), drainTimeout)
	var wg sync.WaitGroup
	var mu sync.Mutex
	for _, s := range live {
		wg.Add(1)
		go func(s Server) {
			defer wg.Done()
			if err := s.Shutdown(drainCtx); err != nil {
				mu.Lock()
				if res.DrainErr == nil {
					res.DrainErr = err
				}
				mu.Unlock()
			}
		}(s)
	}
	wg.Wait()
	cancelDrain()

	if closeDeps != nil {
		depsCtx, cancelDeps := context.WithTimeout(context.Background(), depsTimeout)
		res.DepsErr = closeDeps(depsCtx)
		cancelDeps()
	}
	return res
}

// CloseBounded runs fn and returns when fn returns or ctx is done, whichever is
// first. Closers such as sql.DB.Close or a Kafka client take no context and can
// block forever; wrapping them keeps shutdown inside its deadline. fn keeps
// running in its goroutine after a timeout. The error names the resource.
func CloseBounded(ctx context.Context, name string, fn func() error) error { //nolint:contextcheck // fn takes no context by design; ctx only bounds the wait
	if fn == nil {
		return nil
	}
	if ctx == nil {
		ctx = context.Background()
	}
	errc := make(chan error, 1)
	go func() { errc <- fn() }()
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
		return &CloseTimeoutError{Name: name, Err: ctx.Err()}
	}
}

// CloseTimeoutError reports a closer that did not finish before the deadline.
type CloseTimeoutError struct {
	Name string
	Err  error
}

func (e *CloseTimeoutError) Error() string { return "close " + e.Name + ": " + e.Err.Error() }

// Unwrap lets errors.Is(err, context.DeadlineExceeded) work.
func (e *CloseTimeoutError) Unwrap() error { return e.Err }
