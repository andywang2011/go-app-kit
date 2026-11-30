package mcpx

import (
	"errors"
	"strings"
	"testing"

	"github.com/andywang2011/go-app-kit/errcode"
)

func TestErrMap(t *testing.T) {
	if r := ErrMap(nil); r.IsError || r.Text != "" {
		t.Fatalf("nil: %+v", r)
	}
	r := ErrMap(errcode.WebInvalidParam.WithDetail("bad"))
	if !r.IsError || r.Text != "bad" {
		t.Fatalf("ErrCode: %+v", r)
	}
	r = ErrMap(errors.New("x"))
	if !r.IsError || r.Text != "x" {
		t.Fatalf("plain: %+v", r)
	}
}

func TestWrap(t *testing.T) {
	ok := Wrap(func() ToolResult { return ToolResult{Text: "hi"} })
	if ok.IsError || ok.Text != "hi" {
		t.Fatalf("ok: %+v", ok)
	}
	boom := Wrap(func() ToolResult { panic("boom") })
	if !boom.IsError || !strings.Contains(boom.Text, "panic: boom") {
		t.Fatalf("panic: %+v", boom)
	}
}
