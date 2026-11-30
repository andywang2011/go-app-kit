package grpcx

import (
	"context"
	"fmt"
	"runtime/debug"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UnaryRecovery returns a unary server interceptor that recovers from panics
// and converts them to codes.Internal errors.
func UnaryRecovery() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				stack := debug.Stack()
				err = status.Errorf(codes.Internal, "panic: %v\n%s", r, stack)
			}
		}()
		return handler(ctx, req)
	}
}

// PanicMessage formats a recovered panic value for logging/tests.
func PanicMessage(r interface{}) string {
	return fmt.Sprintf("%v", r)
}
