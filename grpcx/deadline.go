package grpcx

import (
	"context"
	"errors"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// UnaryDeadline returns a unary interceptor that rejects requests whose
// context is already cancelled or past its deadline before the handler runs.
// It does not impose a new timeout; callers set deadlines on the context.
func UnaryDeadline() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		if err := ctx.Err(); err != nil {
			if errorsIsDeadline(err) {
				return nil, status.Error(codes.DeadlineExceeded, err.Error())
			}
			return nil, status.Error(codes.Canceled, err.Error())
		}
		return handler(ctx, req)
	}
}

func errorsIsDeadline(err error) bool {
	return errors.Is(err, context.DeadlineExceeded)
}
