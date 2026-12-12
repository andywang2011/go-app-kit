package middleware

import (
	"time"

	"github.com/andywang2011/go-app-kit/core"
	"github.com/andywang2011/go-app-kit/errcode"
)

const (
	// DefaultTimeZone is UTC for storage/display consistency across regions.
	DefaultTimeZone = "UTC"
)

// SetTimeZoneNamed returns middleware that pins the request zone to name
// (empty → UTC). The zone is resolved once when the middleware is built; an
// unknown name makes every request fail instead of silently using UTC.
func SetTimeZoneNamed(name string) func(c *core.Context) {
	if name == "" {
		name = DefaultTimeZone
	}
	loc, err := time.LoadLocation(name)
	return func(c *core.Context) {
		if err != nil {
			c.FailWithErrCode(errcode.WebNetworkBusy, err.Error())
			return
		}
		c.TimeLocal = loc
		c.Next()
	}
}
