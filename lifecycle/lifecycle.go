package lifecycle

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// CloserFunc releases a named resource during shutdown.
type CloserFunc func(ctx context.Context) error

type namedCloser struct {
	name   string
	closer CloserFunc
}

// Application holds registered closers and shuts them down in LIFO order.
type Application struct {
	mu      sync.Mutex
	closers []namedCloser
}

// New returns an empty Application closer registry.
func New() *Application {
	return &Application{}
}

// Register appends a named closer. Closers run in reverse registration order
// during Shutdown. A nil closer is ignored.
func (a *Application) Register(name string, closer CloserFunc) {
	if a == nil || closer == nil {
		return
	}
	if name == "" {
		name = "unnamed"
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.closers = append(a.closers, namedCloser{name: name, closer: closer})
}

// Shutdown closes registered resources in LIFO order. It continues after
// individual failures and returns an aggregated error when any closer fails.
func (a *Application) Shutdown(ctx context.Context) error {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	closers := make([]namedCloser, len(a.closers))
	copy(closers, a.closers)
	a.closers = nil
	a.mu.Unlock()

	var errs []error
	for i := len(closers) - 1; i >= 0; i-- {
		c := closers[i]
		if err := c.closer(ctx); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", c.name, err))
		}
	}
	if len(errs) == 0 {
		return nil
	}
	// errors.Join keeps every cause reachable through errors.Is / errors.As.
	return fmt.Errorf("lifecycle shutdown: %w", errors.Join(errs...))
}
