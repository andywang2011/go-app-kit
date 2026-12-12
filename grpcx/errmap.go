package grpcx

import (
	"context"
	"errors"

	"github.com/andywang2011/go-app-kit/errcode"
	"github.com/andywang2011/go-app-kit/internal/panicsafe"
	logging "github.com/andywang2011/go-logging"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// MapError converts err to a gRPC status error. *errcode.ErrCode values use
// GRPCCode() and PublicMessage() (never Detail). Existing gRPC status errors pass through. Other
// errors become codes.Unknown with a fixed "internal error" message: their text
// may carry SQL, addresses or credentials. Return an ErrCode or a status error
// to tell the caller something specific.
func MapError(err error) error {
	if err == nil {
		return nil
	}
	if st, ok := status.FromError(err); ok && isStatusError(err) {
		return st.Err()
	}
	if ec, ok := errcode.AsErrCode(err); ok {
		code := ec.GRPCCode()
		if code < 0 {
			code = int32(codes.Unknown)
		}
		return status.Error(codes.Code(code), ec.PublicMessage()) //nolint:gosec // G115: negative values are mapped to Unknown above
	}
	return status.Error(codes.Unknown, panicsafe.PublicMessage)
}

// isStatusError reports whether err was produced by the grpc status package
// (or implements GRPCStatus), as opposed to a plain error that FromError wraps
// as Unknown.
func isStatusError(err error) bool {
	var se interface{ GRPCStatus() *status.Status }
	return errors.As(err, &se)
}

// UnaryErrorMapper returns a unary interceptor that maps handler errors via
// MapError. Errors whose text is withheld from the caller are logged here.
// Successful responses are unchanged.
func UnaryErrorMapper() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		resp, err := handler(ctx, req)
		mapped := MapError(err)
		if err != nil && status.Code(mapped) == codes.Unknown {
			logging.NewV("grpc", "error_mapper", info.FullMethod).ErrorL("rpc handler error", nil, err.Error())
		}
		return resp, mapped
	}
}
