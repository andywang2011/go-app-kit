// Package panicsafe turns a recovered panic into (a) a fixed public message for
// remote callers and (b) a redacted log record. It is shared by grpcx and mcpx.
package panicsafe

import (
	"context"
	"fmt"

	"github.com/andywang2011/go-logging"
	"github.com/andywang2011/go-logging/redact"
)

// PublicMessage is the only text a remote caller receives for a recovered panic.
const PublicMessage = "internal error"

// Reporter receives the details of a recovered panic. name identifies the
// operation (gRPC full method or tool name) and may be empty. Implementations
// must not return the stack or the panic value to the caller.
type Reporter func(ctx context.Context, name string, recovered any, stack []byte)

var redactor = redact.NewDefaultRedactor()

// Fields builds the log record for a recovered panic.
//
// The panic value may be built from request content, so it is logged only when
// it is a JSON document, and then only after redaction; any other text is
// replaced by its Go type name. The stack holds code locations, not payloads,
// and is kept so the failure can be diagnosed from the log.
func Fields(name string, recovered any, stack []byte) (request, response map[string]any) {
	req := map[string]any{
		"name":       name,
		"panic_type": fmt.Sprintf("%T", recovered),
	}
	if text := panicText(recovered); text != "" {
		if redacted := redactor.RedactJSONBody(text); redacted != "[non-json body omitted]" {
			req["panic"] = redacted
		}
	}
	return redactor.RedactMap(req), map[string]any{"stack": string(stack)}
}

func panicText(recovered any) string {
	switch v := recovered.(type) {
	case nil:
		return ""
	case string:
		return v
	case error:
		return v.Error()
	case fmt.Stringer:
		return v.String()
	default:
		return ""
	}
}

// Log is the default Reporter: it writes the redacted record at fatal level
// (matching middleware.Recovery) with the request id carried by ctx.
func Log(ctx context.Context, name string, recovered any, stack []byte) {
	req, resp := Fields(name, recovered, stack)
	logging.FromContext(ctx).Fatal("panic recovered", req, resp)
}
