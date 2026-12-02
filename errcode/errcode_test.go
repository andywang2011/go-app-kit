package errcode

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestWebInvalidParam(t *testing.T) {
	if WebInvalidParam == nil || WebInvalidParam.Code != 40100 {
		t.Fatalf("WebInvalidParam: %+v", WebInvalidParam)
	}
}

func TestWebNetworkBusy(t *testing.T) {
	if WebNetworkBusy == nil || WebNetworkBusy.Key == "" {
		t.Fatalf("WebNetworkBusy: %+v", WebNetworkBusy)
	}
}

func TestErrorPrefersDetailThenMsgThenKey(t *testing.T) {
	e := &ErrCode{Code: 1, Key: "k"}
	if e.Error() != "k" {
		t.Fatalf("want key, got %q", e.Error())
	}
	e.Msg = "m"
	if e.Error() != "m" {
		t.Fatalf("want msg, got %q", e.Error())
	}
	e.Detail = "d"
	if e.Error() != "d" {
		t.Fatalf("want detail, got %q", e.Error())
	}
	var nilEC *ErrCode
	if nilEC.Error() != "" {
		t.Fatalf("nil ErrCode should be empty")
	}
}

func TestWithDetailArgsErr(t *testing.T) {
	base := WebTokenExpired
	d := base.WithDetail("expired")
	if d.Detail != "expired" || d.Code != base.Code || d.Key != base.Key {
		t.Fatalf("WithDetail: %+v", d)
	}
	a := base.WithArgs(map[string]interface{}{"n": 1})
	if a.Args["n"] != 1 {
		t.Fatalf("WithArgs: %+v", a)
	}
	if base.WithErr(nil) != base {
		t.Fatal("WithErr(nil) should return receiver")
	}
	w := base.WithErr(fmt.Errorf("boom"))
	if w.Detail != "boom" {
		t.Fatalf("WithErr: %+v", w)
	}
}

func TestIsAndAsErrCode(t *testing.T) {
	err := WebTokenExpired.WithDetail("x")
	if !WebTokenExpired.Is(err) {
		t.Fatal("Is should match same code+key")
	}
	if WebInvalidParam.Is(err) {
		t.Fatal("Is should not match different code")
	}
	got, ok := AsErrCode(fmt.Errorf("wrap: %w", err))
	if !ok || got.Code != WebTokenExpired.Code {
		t.Fatalf("AsErrCode: %+v ok=%v", got, ok)
	}
	if _, ok := AsErrCode(fmt.Errorf("plain")); ok {
		t.Fatal("AsErrCode should fail on plain error")
	}
}

func TestHTTPStatusAndGRPCCodeDefaults(t *testing.T) {
	cases := []struct {
		ec   *ErrCode
		http int
		grpc int32
	}{
		{WebInvalidParam, 400, GRPCInvalidArgument},
		{WebTokenExpired, 401, GRPCUnauthenticated},
		{WebRoleNoPermission, 403, GRPCPermissionDenied},
		{WebNoRecord, 404, GRPCNotFound},
		{LibRateLimit, 429, GRPCResourceExhausted},
		{LibNoRoute, 404, GRPCNotFound},
		{WebNetworkBusy, 400, GRPCFailedPrecondition},
		{nil, 500, GRPCInternal},
	}
	for _, tc := range cases {
		if got := tc.ec.HTTPStatus(); got != tc.http {
			t.Fatalf("%v HTTPStatus=%d want %d", tc.ec, got, tc.http)
		}
		if got := tc.ec.GRPCCode(); got != tc.grpc {
			t.Fatalf("%v GRPCCode=%d want %d", tc.ec, got, tc.grpc)
		}
	}
}

func TestHTTPStatusAndGRPCCodeOverrides(t *testing.T) {
	e := WebInvalidParam.WithHTTPStatus(422).WithGRPCCode(GRPCAborted)
	if e.HTTPStatus() != 422 {
		t.Fatalf("HTTP override: %d", e.HTTPStatus())
	}
	if e.GRPCCode() != GRPCAborted {
		t.Fatalf("gRPC override: %d", e.GRPCCode())
	}
	// WithDetail preserves overrides.
	d := e.WithDetail("x")
	if d.HTTPStatus() != 422 || d.GRPCCode() != GRPCAborted {
		t.Fatalf("override lost after WithDetail: http=%d grpc=%d", d.HTTPStatus(), d.GRPCCode())
	}
	ok := WebInvalidParam.WithGRPCCode(GRPCOK)
	if ok.GRPCCode() != GRPCOK {
		t.Fatalf("explicit OK should stick: %d", ok.GRPCCode())
	}
}

func TestPublicMessageNeverReturnsDetail(t *testing.T) {
	ec := WebInvalidParam.WithErr(errors.New("sql: secret-row"))
	if ec.Error() != "sql: secret-row" {
		t.Fatalf("Error() should keep Detail for logs: %q", ec.Error())
	}
	got := ec.PublicMessage()
	if strings.Contains(got, "secret-row") {
		t.Fatalf("PublicMessage leaked detail: %q", got)
	}
	if got == "" {
		t.Fatal("PublicMessage must fall back to Msg or Key")
	}
}

func TestPublicMessageFallbacks(t *testing.T) {
	if got := (&ErrCode{Msg: "bad", Key: "k", Detail: "d"}).PublicMessage(); got != "bad" {
		t.Fatalf("Msg first: %q", got)
	}
	if got := (&ErrCode{Key: "k", Detail: "d"}).PublicMessage(); got != "k" {
		t.Fatalf("Key second: %q", got)
	}
	if got := (&ErrCode{Detail: "d"}).PublicMessage(); got != "" {
		t.Fatalf("detail-only must be empty: %q", got)
	}
	var nilCode *ErrCode
	if nilCode.PublicMessage() != "" {
		t.Fatal("nil receiver")
	}
}
