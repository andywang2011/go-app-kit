package tz

import (
	"context"
	"time"
)

type ctxKey struct{}

// WithLocation returns a child context carrying loc. A nil loc stores UTC.
func WithLocation(ctx context.Context, loc *time.Location) context.Context {
	if loc == nil {
		loc = time.UTC
	}
	return context.WithValue(ctx, ctxKey{}, loc)
}

// FromContext returns the location stored by WithLocation, or UTC.
func FromContext(ctx context.Context) *time.Location {
	if ctx == nil {
		return time.UTC
	}
	if v, ok := ctx.Value(ctxKey{}).(*time.Location); ok && v != nil {
		return v
	}
	return time.UTC
}
