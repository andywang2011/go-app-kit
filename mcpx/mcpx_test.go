package mcpx

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/andywang2011/go-app-kit/errcode"
)

func TestErrMap(t *testing.T) {
	if r := ErrMap(nil); r.IsError || r.Text != "" {
		t.Fatalf("nil: %+v", r)
	}
	r := ErrMap(errcode.WebInvalidParam.WithDetail("bad"))
	if !r.IsError || r.Text != errcode.WebInvalidParam.PublicMessage() {
		t.Fatalf("ErrCode: %+v", r)
	}
	r = ErrMap(errors.New("dial tcp 10.0.0.7:3306: password=hunter2"))
	if !r.IsError || r.Text != "internal error" {
		t.Fatalf("plain: %+v", r)
	}
}

func TestWrap(t *testing.T) {
	ok := Wrap(func() ToolResult { return ToolResult{Text: "hi"} })
	if ok.IsError || ok.Text != "hi" {
		t.Fatalf("ok: %+v", ok)
	}
	boom := Wrap(func() ToolResult { panic("boom") })
	if !boom.IsError || boom.Text != "internal error" {
		t.Fatalf("panic must map to a fixed message: %+v", boom)
	}
}

func TestErrMap_DoesNotExposeDetail(t *testing.T) {
	ec := errcode.WebInvalidParam.WithErr(errors.New("sql: secret-row"))
	for name, in := range map[string]error{
		"direct":  ec,
		"wrapped": fmt.Errorf("tool: %w", ec),
	} {
		r := ErrMap(in)
		if !r.IsError {
			t.Fatalf("%s: not an error result", name)
		}
		if strings.Contains(r.Text, "secret-row") {
			t.Errorf("%s: tool text leaked detail: %q", name, r.Text)
		}
		if r.Text == "" {
			t.Errorf("%s: empty text", name)
		}
	}
}

// S-049: the stack and panic value must not be returned to the MCP client.
func TestWrap_DoesNotExposeStack(t *testing.T) {
	r := Wrap(func() ToolResult { panic("boom-secret-value") })
	for _, leaked := range []string{"boom-secret-value", "goroutine", "mcpx.go", ".go:", "panic:"} {
		if strings.Contains(r.Text, leaked) {
			t.Errorf("tool text leaked %q: %q", leaked, r.Text)
		}
	}
}

func TestWrapWithReporter_ReceivesPanicAndStack(t *testing.T) {
	var gotVal any
	var gotStack []byte
	r := WrapWithReporter(func(_ context.Context, _ string, v any, stack []byte) {
		gotVal, gotStack = v, stack
	}, func() ToolResult { panic("boom") })
	if !r.IsError || r.Text != "internal error" {
		t.Fatalf("result: %+v", r)
	}
	if gotVal != "boom" || !strings.Contains(string(gotStack), "goroutine") {
		t.Fatalf("reporter got val=%v stack=%q", gotVal, gotStack)
	}
}

func TestWrapWithReporter_NilReporterAndNoPanic(t *testing.T) {
	if r := WrapWithReporter(nil, func() ToolResult { panic("x") }); r.Text != "internal error" {
		t.Fatalf("nil reporter: %+v", r)
	}
	if r := WrapWithReporter(nil, func() ToolResult { return ToolResult{Text: "hi"} }); r.Text != "hi" || r.IsError {
		t.Fatalf("no panic: %+v", r)
	}
}
