package mcpx

import (
	"context"
	"runtime/debug"

	"github.com/andywang2011/go-app-kit/errcode"
	"github.com/andywang2011/go-app-kit/internal/panicsafe"
)

// ToolResult is a minimal MCP tool response envelope (IsError + Text).
// It intentionally does not depend on mcp-go types.
type ToolResult struct {
	IsError bool
	Text    string
}

// ErrMap converts err into a ToolResult. nil yields a non-error empty result.
// *errcode.ErrCode values use PublicMessage() (Msg or Key, never Detail); other
// errors become a fixed "internal error" (log the original yourself).
func ErrMap(err error) ToolResult {
	if err == nil {
		return ToolResult{}
	}
	if ec, ok := errcode.AsErrCode(err); ok {
		return ToolResult{IsError: true, Text: ec.PublicMessage()}
	}
	return ToolResult{IsError: true, Text: panicsafe.PublicMessage}
}

// ToolFunc is a tool handler that returns a ToolResult.
type ToolFunc func() ToolResult

// Wrap recovers from panics inside fn and returns a fixed "internal error"
// ToolResult. The panic value and stack are logged after redaction, never
// returned to the MCP client (see WrapWithReporter).
func Wrap(fn ToolFunc) ToolResult {
	return WrapWithReporter(nil, fn)
}

// WrapWithReporter is Wrap with a custom reporter. A nil reporter selects the
// default one, which logs the redacted record through go-logging.
func WrapWithReporter(report panicsafe.Reporter, fn ToolFunc) ToolResult {
	if report == nil {
		report = panicsafe.Log
	}
	var out ToolResult
	func() {
		defer func() {
			if r := recover(); r != nil {
				report(context.Background(), "", r, debug.Stack())
				out = ToolResult{IsError: true, Text: panicsafe.PublicMessage}
			}
		}()
		out = fn()
	}()
	return out
}
