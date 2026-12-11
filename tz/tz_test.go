package tz

import (
	"context"
	"testing"
	"time"
)

func TestWithFromContext(t *testing.T) {
	var nilCtx context.Context
	if got := FromContext(nilCtx); got != time.UTC {
		t.Fatalf("nil context: %v", got)
	}
	if got := FromContext(context.Background()); got != time.UTC {
		t.Fatalf("empty context: %v", got)
	}
	loc := time.FixedZone("CST", 8*3600)
	ctx := WithLocation(context.Background(), loc)
	if got := FromContext(ctx); got != loc {
		t.Fatalf("FromContext: got %v want %v", got, loc)
	}
	if got := FromContext(WithLocation(context.Background(), nil)); got != time.UTC {
		t.Fatalf("nil loc: %v", got)
	}
}
