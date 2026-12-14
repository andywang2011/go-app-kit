package middleware

import (
	"fmt"
	"time"

	"github.com/andywang2011/go-app-kit/core"
)

const (
	// DefaultTimeZone is UTC for storage/display consistency across regions.
	DefaultTimeZone = "UTC"
)

// NewTimeZone returns middleware that pins the request zone to name (empty →
// UTC). An unknown name is a startup error, not a failure of every request.
func NewTimeZone(name string) (func(c *core.Context), error) {
	if name == "" {
		name = DefaultTimeZone
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("middleware: time zone %q: %w", name, err)
	}
	return func(c *core.Context) {
		c.TimeLocal = loc
		c.Next()
	}, nil
}
