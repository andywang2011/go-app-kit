package middleware

import (
	"os"
	"time"

	"github.com/andywang2011/go-app-kit/core"
	"github.com/andywang2011/go-app-kit/errcode"
)

const (
	// DefaultTimeZone is UTC for storage/display consistency across regions.
	DefaultTimeZone = "UTC"
	envTimeZone     = "APP_TIMEZONE"
)

// SetTimeZone sets the request-scoped time zone used by handlers for localized
// time formatting. Default is UTC; override with APP_TIMEZONE (IANA name).
func SetTimeZone(c *core.Context) {
	name := os.Getenv(envTimeZone)
	if name == "" {
		name = DefaultTimeZone
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		c.FailWithErrCode(errcode.WebNetworkBusy, err.Error())
		return
	}

	c.TimeLocal = loc
	c.Next()
}

// SetTimeZoneNamed returns middleware that pins the request zone to name
// (empty → UTC). Prefer this over SetTimeZone when the zone comes from config.
func SetTimeZoneNamed(name string) func(c *core.Context) {
	if name == "" {
		name = DefaultTimeZone
	}
	return func(c *core.Context) {
		loc, err := time.LoadLocation(name)
		if err != nil {
			c.FailWithErrCode(errcode.WebNetworkBusy, err.Error())
			return
		}
		c.TimeLocal = loc
		c.Next()
	}
}
