// Package errcode defines the ErrCode value type carried across the HTTP kit
// and the framework/web error codes shared by every service built on the kit.
//
// ErrCode carries a numeric Code and an i18n Key but never the localized text
// itself; translation happens at the response boundary (see core.Context
// FailWithErrCode). Business/auth error codes live in the caller's own errcode
// package, which may embed or alias this type.
//
// # Transport status helpers (v2 additive)
//
// HTTPStatus and GRPCCode derive defaults from Code ranges; optional overrides
// may be set via WithHTTPStatus / WithGRPCCode without breaking existing
// constructors. GRPC codes are int32 values matching google.golang.org/grpc/codes
// (documented in grpc_codes.go) so this package does not import grpc.
package errcode

import "errors"

// ErrCode is a transport-level error descriptor: a stable numeric code plus an
// i18n message key. It implements the error interface so it can flow through
// errors.Is / errors.As.
//
// Optional httpStatus / grpcCode overrides (zero = derive from Code) are
// additive v2 fields; existing named composite literals remain valid.
type ErrCode struct {
	Code   int                    `json:"code"`
	Msg    string                 `json:"msg"`
	Key    string                 `json:"-"` // i18n message key
	Detail string                 `json:"-"` // debug-only detail
	Args   map[string]interface{} `json:"-"` // i18n template args

	httpStatus int   // optional HTTP status override; 0 = derive
	grpcCode   int32 // optional gRPC code override; 0 with unset flag = derive
	grpcSet    bool  // distinguishes explicit GRPC OK (0) from unset
}

// Error returns the most descriptive non-empty text: Detail, then Msg, then Key.
// The result may contain internal detail: log it, but do not return it to
// callers (use PublicMessage).
func (e *ErrCode) Error() string {
	if e == nil {
		return ""
	}
	if e.Detail != "" {
		return e.Detail
	}
	if e.Msg != "" {
		return e.Msg
	}
	return e.Key
}

// PublicMessage returns the text that is safe to hand to a remote caller: Msg,
// then Key. It never returns Detail, which may carry database errors, file
// paths or upstream URLs. Use it at transport boundaries (gRPC, MCP, HTTP);
// Error keeps Detail for logs.
func (e *ErrCode) PublicMessage() string {
	if e == nil {
		return ""
	}
	if e.Msg != "" {
		return e.Msg
	}
	return e.Key
}

// String implements fmt.Stringer and mirrors Error.
func (e *ErrCode) String() string {
	return e.Error()
}

// Is enables errors.Is(err, errcode.Xxx) by matching Code+Key.
func (e *ErrCode) Is(target error) bool {
	t, ok := target.(*ErrCode)
	if !ok || e == nil || t == nil {
		return false
	}
	return e.Code == t.Code && e.Key == t.Key
}

// AsErrCode extracts an *ErrCode from err (including wrapped errors).
func AsErrCode(err error) (*ErrCode, bool) {
	var ec *ErrCode
	if errors.As(err, &ec) {
		return ec, true
	}
	return nil, false
}

// clone returns a shallow copy preserving transport overrides.
func (e *ErrCode) clone() *ErrCode {
	if e == nil {
		return nil
	}
	return &ErrCode{
		Code:       e.Code,
		Key:        e.Key,
		Msg:        e.Msg,
		Detail:     e.Detail,
		Args:       e.Args,
		httpStatus: e.httpStatus,
		grpcCode:   e.grpcCode,
		grpcSet:    e.grpcSet,
	}
}

// WithDetail returns a copy with an added debug detail (i18n key is preserved).
func (e *ErrCode) WithDetail(detail string) *ErrCode {
	c := e.clone()
	c.Detail = detail
	return c
}

// WithArgs returns a copy carrying i18n template arguments.
func (e *ErrCode) WithArgs(args map[string]interface{}) *ErrCode {
	c := e.clone()
	c.Args = args
	return c
}

// WithErr returns a copy whose Detail is set from err. It returns the receiver
// unchanged when err is nil.
func (e *ErrCode) WithErr(err error) *ErrCode {
	if err == nil {
		return e
	}
	c := e.clone()
	c.Detail = err.Error()
	return c
}

// WithHTTPStatus returns a copy that reports the given HTTP status from
// HTTPStatus instead of the Code-range default.
func (e *ErrCode) WithHTTPStatus(status int) *ErrCode {
	c := e.clone()
	c.httpStatus = status
	return c
}

// WithGRPCCode returns a copy that reports the given gRPC status code
// (google.golang.org/grpc/codes as int32) from GRPCCode.
func (e *ErrCode) WithGRPCCode(code int32) *ErrCode {
	c := e.clone()
	c.grpcCode = code
	c.grpcSet = true
	return c
}

// HTTPStatus returns the HTTP status associated with this error.
// Override via WithHTTPStatus; otherwise defaults by Code range:
//
//	200          → 200
//	1002         → 429 (rate limit)
//	1001         → 404
//	40001–40003  → 401 (auth / token)
//	40107–40108  → 403 (permission / forbidden)
//	40111        → 404
//	40100–40199  → 400 (validation / client)
//	40000–49999  → 400
//	else         → 500
func (e *ErrCode) HTTPStatus() int {
	if e == nil {
		return 500
	}
	if e.httpStatus != 0 {
		return e.httpStatus
	}
	return defaultHTTPStatus(e.Code)
}

// GRPCCode returns the gRPC status code (int32, see grpc_codes.go) for this
// error. Override via WithGRPCCode; otherwise defaults by Code range:
//
//	200          → GRPC OK (0)
//	1002         → ResourceExhausted (8)
//	1001         → NotFound (5)
//	40001–40003  → Unauthenticated (16)
//	40107–40108  → PermissionDenied (7)
//	40111        → NotFound (5)
//	40100–40199  → InvalidArgument (3)
//	40000–49999  → FailedPrecondition (9)
//	else         → Internal (13)
func (e *ErrCode) GRPCCode() int32 {
	if e == nil {
		return GRPCInternal
	}
	if e.grpcSet {
		return e.grpcCode
	}
	return defaultGRPCCode(e.Code)
}

func defaultHTTPStatus(code int) int {
	switch {
	case code == 200:
		return 200
	case code == 1002:
		return 429
	case code == 1001:
		return 404
	case code >= 40001 && code <= 40003:
		return 401
	case code == 40107 || code == 40108:
		return 403
	case code == 40111:
		return 404
	case code >= 40100 && code <= 40199:
		return 400
	case code >= 40000 && code <= 49999:
		return 400
	default:
		return 500
	}
}

func defaultGRPCCode(code int) int32 {
	switch {
	case code == 200:
		return GRPCOK
	case code == 1002:
		return GRPCResourceExhausted
	case code == 1001:
		return GRPCNotFound
	case code >= 40001 && code <= 40003:
		return GRPCUnauthenticated
	case code == 40107 || code == 40108:
		return GRPCPermissionDenied
	case code == 40111:
		return GRPCNotFound
	case code >= 40100 && code <= 40199:
		return GRPCInvalidArgument
	case code >= 40000 && code <= 49999:
		return GRPCFailedPrecondition
	default:
		return GRPCInternal
	}
}
