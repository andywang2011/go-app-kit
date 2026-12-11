package grpcx

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/andywang2011/go-app-kit/errcode"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestMapError(t *testing.T) {
	if MapError(nil) != nil {
		t.Fatal("nil should stay nil")
	}
	err := MapError(errcode.WebInvalidParam)
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.InvalidArgument {
		t.Fatalf("ErrCode map: %+v", err)
	}
	plain := MapError(errors.New("x"))
	if status.Code(plain) != codes.Unknown {
		t.Fatalf("plain: %v", plain)
	}
	already := status.Error(codes.NotFound, "gone")
	if MapError(already) != already && status.Code(MapError(already)) != codes.NotFound {
		t.Fatalf("status passthrough: %v", MapError(already))
	}
}

func TestUnaryRecovery(t *testing.T) {
	interceptor := UnaryRecovery()
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/t"},
		func(context.Context, interface{}) (interface{}, error) {
			panic("boom")
		})
	if status.Code(err) != codes.Internal {
		t.Fatalf("recovery: %v", err)
	}
}

func TestUnaryErrorMapper(t *testing.T) {
	interceptor := UnaryErrorMapper()
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{},
		func(context.Context, interface{}) (interface{}, error) {
			return nil, errcode.WebTokenExpired
		})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("mapper: %v code=%v", err, status.Code(err))
	}
}

func TestUnaryDeadline(t *testing.T) {
	interceptor := UnaryDeadline()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := interceptor(ctx, nil, &grpc.UnaryServerInfo{},
		func(context.Context, interface{}) (interface{}, error) {
			return "ok", nil
		})
	if status.Code(err) != codes.Canceled {
		t.Fatalf("canceled: %v", err)
	}

	ctx2, cancel2 := context.WithTimeout(context.Background(), 0)
	defer cancel2()
	<-ctx2.Done()
	_, err = interceptor(ctx2, nil, &grpc.UnaryServerInfo{},
		func(context.Context, interface{}) (interface{}, error) {
			return "ok", nil
		})
	if status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("deadline: %v", err)
	}

	resp, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{},
		func(context.Context, interface{}) (interface{}, error) {
			return "ok", nil
		})
	if err != nil || resp != "ok" {
		t.Fatalf("live ctx: resp=%v err=%v", resp, err)
	}
}

func TestMapError_DoesNotExposeDetail(t *testing.T) {
	ec := errcode.WebInvalidParam.WithErr(errors.New("sql: secret-row"))
	for name, in := range map[string]error{
		"direct":  ec,
		"wrapped": fmt.Errorf("handler: %w", ec),
	} {
		st, ok := status.FromError(MapError(in))
		if !ok {
			t.Fatalf("%s: not a status error", name)
		}
		if strings.Contains(st.Message(), "secret-row") {
			t.Errorf("%s: gRPC message leaked detail: %q", name, st.Message())
		}
		if st.Code() != codes.InvalidArgument {
			t.Errorf("%s: code = %v", name, st.Code())
		}
	}
}

// S-049: a recovered panic must reach the caller as a fixed Internal error, and
// the stack must only go to the reporter (log).
func TestUnaryRecovery_DoesNotExposeStack(t *testing.T) {
	interceptor := UnaryRecovery()
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/t"},
		func(context.Context, interface{}) (interface{}, error) {
			panic("boom-secret-value")
		})
	st, ok := status.FromError(err)
	if !ok || st.Code() != codes.Internal {
		t.Fatalf("recovery: %v", err)
	}
	if st.Message() != "internal error" {
		t.Fatalf("message must be fixed, got %q", st.Message())
	}
	for _, leaked := range []string{"boom-secret-value", "goroutine", "recovery.go", ".go:"} {
		if strings.Contains(st.Message(), leaked) {
			t.Errorf("message leaked %q: %q", leaked, st.Message())
		}
	}
}

func TestUnaryRecoveryWithReporter_ReceivesPanicAndStack(t *testing.T) {
	var gotName string
	var gotVal any
	var gotStack []byte
	interceptor := UnaryRecoveryWithReporter(func(_ context.Context, name string, v any, stack []byte) {
		gotName, gotVal, gotStack = name, v, stack
	})
	resp, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/svc/Do"},
		func(context.Context, interface{}) (interface{}, error) {
			panic("boom")
		})
	if resp != nil || status.Code(err) != codes.Internal {
		t.Fatalf("resp=%v err=%v", resp, err)
	}
	if gotName != "/svc/Do" || gotVal != "boom" || !strings.Contains(string(gotStack), "goroutine") {
		t.Fatalf("reporter got name=%q val=%v stack=%q", gotName, gotVal, gotStack)
	}
}

func TestUnaryRecovery_PassesThroughWithoutPanic(t *testing.T) {
	interceptor := UnaryRecovery()
	resp, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{},
		func(context.Context, interface{}) (interface{}, error) { return "ok", nil })
	if resp != "ok" || err != nil {
		t.Fatalf("resp=%v err=%v", resp, err)
	}
}

func TestUnaryRecoveryWithReporter_NilReporterUsesDefault(t *testing.T) {
	interceptor := UnaryRecoveryWithReporter(nil)
	_, err := interceptor(context.Background(), nil, &grpc.UnaryServerInfo{FullMethod: "/t"},
		func(context.Context, interface{}) (interface{}, error) { panic("x") })
	if status.Code(err) != codes.Internal {
		t.Fatalf("err = %v", err)
	}
}

func TestUnaryRecovery_NilInfo(t *testing.T) {
	interceptor := UnaryRecovery()
	_, err := interceptor(context.Background(), nil, nil,
		func(context.Context, interface{}) (interface{}, error) { panic("x") })
	if status.Code(err) != codes.Internal {
		t.Fatalf("err = %v", err)
	}
}
