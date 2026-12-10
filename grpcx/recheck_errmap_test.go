package grpcx

import (
	"errors"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// S-048: a plain error carries internal text; the caller only gets a fixed message.
func TestRecheckS048_PlainErrorTextIsNotSentToCaller(t *testing.T) {
	st := status.Convert(MapError(errors.New("sql: access denied for 'root'@'10.0.0.7'")))
	if st.Code() != codes.Unknown || st.Message() != "internal error" {
		t.Fatalf("got code=%v message=%q", st.Code(), st.Message())
	}
}
