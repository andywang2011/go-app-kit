package grpcx

import (
	"context"
	"errors"

	"github.com/andywang2011/go-app-kit/errcode"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MapError converts err to a gRPC status error. *errcode.ErrCode values use
// GRPCCode() and PublicMessage() (never Detail). Existing gRPC status errors pass through. Other
// errors become codes.Unknown.
func MapError(err error) error {
	if err == nil {
		return nil
	}
	if st, ok := status.FromError(err); ok && isStatusError(err) {
		return st.Err()
	}
	if ec, ok := errcode.AsErrCode(err); ok {
		return status.Error(codes.Code(ec.GRPCCode()), ec.PublicMessage())
	}
	return status.Error(codes.Unknown, err.Error())
}

// isStatusError reports whether err was produced by the grpc status package
// (or implements GRPCStatus), as opposed to a plain error that FromError wraps
// as Unknown.
func isStatusError(err error) bool {
	var se interface{ GRPCStatus() *status.Status }
	return errors.As(err, &se)
}

// UnaryErrorMapper returns a unary interceptor that maps handler errors via
// MapError. Successful responses are unchanged.
func UnaryErrorMapper() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		resp, err := handler(ctx, req)
		return resp, MapError(err)
	}
}
