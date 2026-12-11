package grpcx

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/andywang2011/go-app-kit/internal/panicsafe"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// PanicReporter receives a recovered panic (value and stack) for logging.
type PanicReporter = panicsafe.Reporter

// UnaryRecovery returns a unary server interceptor that recovers from panics
// and returns a fixed codes.Internal "internal error" to the caller. The panic
// value and stack never leave the process through the response; they are
// written to the log after redaction (see UnaryRecoveryWithReporter).
func UnaryRecovery() grpc.UnaryServerInterceptor {
	return UnaryRecoveryWithReporter(nil)
}

// UnaryRecoveryWithReporter is UnaryRecovery with a custom PanicReporter. A nil
// reporter selects the default one, which logs the redacted record through
// go-logging with the request id from the context.
func UnaryRecoveryWithReporter(report PanicReporter) grpc.UnaryServerInterceptor {
	if report == nil {
		report = panicsafe.Log
	}
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				name := ""
				if info != nil {
					name = info.FullMethod
				}
				report(ctx, name, r, debug.Stack())
				resp = nil
				err = status.Error(codes.Internal, panicsafe.PublicMessage)
			}
		}()
		return handler(ctx, req)
	}
}

// PanicMessage formats a recovered panic value for logging/tests.
func PanicMessage(r interface{}) string {
	return fmt.Sprintf("%v", r)
}
