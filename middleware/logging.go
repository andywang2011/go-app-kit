package middleware

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/andywang2011/go-app-kit/core"
	"github.com/andywang2011/go-app-kit/def"

	"github.com/andywang2011/go-logging"
	"github.com/andywang2011/go-logging/redact"
	"github.com/gin-gonic/gin"
)

// maxLogRespBodyBytes caps how much of a response body is buffered for logging.
const maxLogRespBodyBytes = 64 << 10

// DefaultMaxLogBodyBytes is the largest request body Logging prints. A larger
// body is replaced by a size note: only a whole JSON document can be redacted,
// and uploads or base64 payloads have no place in a log line.
const DefaultMaxLogBodyBytes = 16 << 10

const ctxKeyLogDisablePrintBody = "disable_print_body" // whether to print body

var defaultLogRedactor redact.Redactor = redact.NewDefaultRedactor()

// LoggingConfig configures NewLogging. The zero value is usable.
type LoggingConfig struct {
	// SkipBodyPaths lists exact request paths whose request body is never
	// printed (for example upload endpoints).
	SkipBodyPaths []string
	// MaxBodyBytes is the largest request body printed; zero means
	// DefaultMaxLogBodyBytes. Request size itself is limited by CacheRawBody.
	MaxBodyBytes int
}

// NewLogging returns a request/response logging handler. Bodies are printed
// only when they are JSON and within MaxBodyBytes, always after redaction;
// multipart, binary and other non-JSON bodies are never printed.
func NewLogging(cfg LoggingConfig) func(c *core.Context) {
	skip := make(map[string]struct{}, len(cfg.SkipBodyPaths))
	for _, p := range cfg.SkipBodyPaths {
		skip[p] = struct{}{}
	}
	limit := cfg.MaxBodyBytes
	if limit <= 0 {
		limit = DefaultMaxLogBodyBytes
	}
	return func(c *core.Context) {
		_, skipBody := skip[c.Request.URL.Path]
		logRequest(c, skipBody, limit)
	}
}

// Logging is NewLogging with the zero LoggingConfig.
var Logging = NewLogging(LoggingConfig{})

// BodyLogWriter captures the response body for logging while still writing it
// to the client. At most limit bytes are buffered; the client always receives
// the full response.
type BodyLogWriter struct {
	gin.ResponseWriter
	body      *bytes.Buffer
	limit     int
	truncated bool
}

func (w *BodyLogWriter) capture(b []byte) {
	if w.limit <= 0 {
		w.limit = maxLogRespBodyBytes
	}
	remain := w.limit - w.body.Len()
	if remain <= 0 {
		w.truncated = w.truncated || len(b) > 0
		return
	}
	if len(b) > remain {
		w.body.Write(b[:remain])
		w.truncated = true
		return
	}
	w.body.Write(b)
}

// Write captures the response body up to the configured limit and forwards it
// unchanged to the wrapped ResponseWriter.
func (w *BodyLogWriter) Write(b []byte) (int, error) {
	w.capture(b)
	return w.ResponseWriter.Write(b)
}

// WriteString captures and forwards string writes (e.g. gin's c.String).
func (w *BodyLogWriter) WriteString(s string) (int, error) {
	w.capture([]byte(s))
	return w.ResponseWriter.WriteString(s)
}

// redactQueryForLog flattens query values and redacts sensitive keys with the
// default redactor.
func redactQueryForLog(q url.Values) map[string]any {
	return defaultLogRedactor.RedactMap(redact.SpreadMaps(q))
}

// responseLogBody returns the redacted response body to log. Truncated bodies
// are never logged because partial JSON cannot be reliably redacted.
func responseLogBody(w *BodyLogWriter) []byte {
	if w.truncated {
		return []byte("[response body truncated for logging]")
	}
	respStr := w.body.String()
	if strings.TrimSpace(respStr) == "" {
		return w.body.Bytes()
	}
	return []byte(defaultLogRedactor.RedactJSONBody(respStr))
}

// LoggerDisablePrintBody disables body printing; combine with Logging.
func LoggerDisablePrintBody(c *core.Context) {
	c.Set(ctxKeyLogDisablePrintBody, true)
}

func logRequest(c *core.Context, skipBody bool, limit int) {
	start := time.Now()
	raw, _ := c.Get(gin.BodyBytesKey)
	rawBytes, _ := raw.([]byte)

	w := &BodyLogWriter{ResponseWriter: c.Writer, body: bytes.NewBuffer(nil), limit: maxLogRespBodyBytes}
	c.Writer = w

	if c.Logger == nil {
		c.Logger = logging.New()
	}
	c.SetRequestID(c.GetString(def.XRequestID))
	c.Setv1(c.GetString(ginKeyPath))

	c.Next()

	disabled := c.GetBool(ctxKeyLogDisablePrintBody)
	bodyStr := requestLogBody(rawBytes, skipBody || disabled, limit)

	request := map[string]any{
		"method": c.Request.Method,
		"path":   c.Request.URL.Path,
		"query":  redactQueryForLog(c.Request.URL.Query()),
		"header": defaultLogRedactor.RedactHeaders(c.Request.Header),
		"body":   bodyStr,
	}

	opts := logging.AttrOption{
		StartTime:        &start,
		DisablePrintBody: disabled,
	}
	c.Info("API request and response", request, responseLogBody(w), opts)
}

// requestLogBody returns the request body text to log: nothing when skipped or
// empty, a size note above limit, otherwise the redacted JSON (non-JSON bodies
// become the redactor's omission marker).
func requestLogBody(raw []byte, skip bool, limit int) string {
	switch {
	case skip || len(raw) == 0:
		return ""
	case len(raw) > limit:
		return fmt.Sprintf("[request body of %d bytes omitted]", len(raw))
	default:
		return defaultLogRedactor.RedactJSONBody(string(raw))
	}
}
