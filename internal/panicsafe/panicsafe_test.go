package panicsafe

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestFields_RedactsJSONPanicValue(t *testing.T) {
	req, resp := Fields("/svc/Method", `{"password":"hunter2","note":"ok"}`, []byte("goroutine 1 [running]:\nmain.f()"))
	flat := fmt.Sprint(req, resp)
	if strings.Contains(flat, "hunter2") {
		t.Fatalf("secret leaked into log fields: %s", flat)
	}
	if req["name"] != "/svc/Method" {
		t.Fatalf("name = %v", req["name"])
	}
	if !strings.Contains(fmt.Sprint(resp["stack"]), "goroutine 1") {
		t.Fatalf("stack must be kept for the log: %v", resp)
	}
}

func TestFields_NonJSONPanicValueIsOmittedButTyped(t *testing.T) {
	req, _ := Fields("", "token=abc123 boom", nil)
	flat := fmt.Sprint(req)
	if strings.Contains(flat, "abc123") {
		t.Fatalf("free-text panic value must not be logged verbatim: %s", flat)
	}
	if req["panic_type"] != "string" {
		t.Fatalf("panic_type = %v", req["panic_type"])
	}
}

func TestFields_ErrorPanicValue(t *testing.T) {
	req, _ := Fields("", fmt.Errorf("db: %s", "secret-row"), nil)
	if strings.Contains(fmt.Sprint(req), "secret-row") {
		t.Fatalf("error text leaked: %v", req)
	}
	if pt, _ := req["panic_type"].(string); pt == "" {
		t.Fatalf("panic_type missing: %v", req)
	}
}

func TestLog_DoesNotPanic(t *testing.T) {
	Log(context.Background(), "x", "boom", []byte("stack"))
	Log(nil, "", nil, nil) //nolint:staticcheck // nil ctx is tolerated by logging.FromContext
}

type stringerPanic struct{}

func (stringerPanic) String() string { return `{"token":"t0k3n"}` }

func TestFields_StringerAndOtherPanicValues(t *testing.T) {
	req, _ := Fields("", stringerPanic{}, nil)
	if strings.Contains(fmt.Sprint(req), "t0k3n") {
		t.Fatalf("stringer panic leaked: %v", req)
	}
	if _, ok := req["panic"]; !ok {
		t.Fatalf("redacted JSON from Stringer should be kept: %v", req)
	}
	req, _ = Fields("", 42, nil)
	if _, ok := req["panic"]; ok {
		t.Fatalf("non-text panic value must not be logged: %v", req)
	}
	req, _ = Fields("", nil, nil)
	if req["panic_type"] != "<nil>" {
		t.Fatalf("panic_type = %v", req["panic_type"])
	}
}
