package errcode

// Canonical gRPC status codes as int32, matching google.golang.org/grpc/codes
// without importing that package. Callers that need codes.Code may cast:
//
//	codes.Code(ec.GRPCCode())
//
// Mapping reference: https://github.com/grpc/grpc/blob/master/doc/statuscodes.md
const (
	GRPCOK                 int32 = 0
	GRPCCanceled           int32 = 1
	GRPCUnknown            int32 = 2
	GRPCInvalidArgument    int32 = 3
	GRPCDeadlineExceeded   int32 = 4
	GRPCNotFound           int32 = 5
	GRPCAlreadyExists      int32 = 6
	GRPCPermissionDenied   int32 = 7
	GRPCResourceExhausted  int32 = 8
	GRPCFailedPrecondition int32 = 9
	GRPCAborted            int32 = 10
	GRPCOutOfRange         int32 = 11
	GRPCUnimplemented      int32 = 12
	GRPCInternal           int32 = 13
	GRPCUnavailable        int32 = 14
	GRPCDataLoss           int32 = 15
	GRPCUnauthenticated    int32 = 16
)
