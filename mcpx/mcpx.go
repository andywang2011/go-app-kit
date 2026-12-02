package mcpx

import (
	"fmt"
	"runtime/debug"

	"github.com/andywang2011/go-app-kit/errcode"
)

// ToolResult is a minimal MCP tool response envelope (IsError + Text).
// It intentionally does not depend on mcp-go types.
type ToolResult struct {
	IsError bool
	Text    string
}

// ErrMap converts err into a ToolResult. nil yields a non-error empty result.
// *errcode.ErrCode values use PublicMessage() (Msg or Key, never Detail); other
// errors use Error().
func ErrMap(err error) ToolResult {
	if err == nil {
		return ToolResult{}
	}
	if ec, ok := errcode.AsErrCode(err); ok {
		return ToolResult{IsError: true, Text: ec.PublicMessage()}
	}
	return ToolResult{IsError: true, Text: err.Error()}
}

// ToolFunc is a tool handler that returns a ToolResult.
type ToolFunc func() ToolResult

// Wrap recovers from panics inside fn and returns an error ToolResult.
func Wrap(fn ToolFunc) ToolResult {
	var out ToolResult
	func() {
		defer func() {
			if r := recover(); r != nil {
				out = ToolResult{
					IsError: true,
					Text:    fmt.Sprintf("panic: %v\n%s", r, debug.Stack()),
				}
			}
		}()
		out = fn()
	}()
	return out
}
