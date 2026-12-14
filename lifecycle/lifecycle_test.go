package lifecycle

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestShutdownLIFO(t *testing.T) {
	app := New()
	var order []string
	app.Register("a", func(context.Context) error {
		order = append(order, "a")
		return nil
	})
	app.Register("b", func(context.Context) error {
		order = append(order, "b")
		return nil
	})
	app.Register("c", func(context.Context) error {
		order = append(order, "c")
		return nil
	})
	if err := app.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	want := "c,b,a"
	got := strings.Join(order, ",")
	if got != want {
		t.Fatalf("order: got %q want %q", got, want)
	}
}

func TestShutdownAggregatesErrors(t *testing.T) {
	app := New()
	app.Register("ok", func(context.Context) error { return nil })
	app.Register("fail1", func(context.Context) error { return errors.New("e1") })
	app.Register("fail2", func(context.Context) error { return errors.New("e2") })
	err := app.Shutdown(context.Background())
	if err == nil {
		t.Fatal("expected aggregated error")
	}
	msg := err.Error()
	if !strings.Contains(msg, "fail2") || !strings.Contains(msg, "fail1") {
		t.Fatalf("aggregated error missing names: %v", err)
	}
}

func TestRegisterNilIgnored(t *testing.T) {
	app := New()
	app.Register("nil", nil)
	app.Register("", func(context.Context) error { return nil })
	if err := app.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
}

func TestNilApplication(t *testing.T) {
	var app *Application
	app.Register("x", func(context.Context) error { return errors.New("no") })
	if err := app.Shutdown(context.Background()); err != nil {
		t.Fatalf("nil Shutdown: %v", err)
	}
}

func TestShutdownKeepsCauses(t *testing.T) {
	app := New()
	app.Register("db", func(context.Context) error { return context.DeadlineExceeded })
	if err := app.Shutdown(context.Background()); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("cause lost: %v", err)
	}
}
