package errormap

import (
	"context"
	"fmt"
	"testing"

	"github.com/liaradb/liaradb/encoder/baseerror"
	"google.golang.org/grpc/codes"
)

func TestGetStatusCodeGRPC(t *testing.T) {
	t.Parallel()

	for message, c := range map[string]struct {
		skip   bool
		err    error
		result codes.Code
	}{
		"should map unknown": {
			err:    fmt.Errorf("unknown"),
			result: codes.Unknown,
		},
		"should map canceled": {
			err:    context.Canceled,
			result: codes.Canceled,
		},
		"should map deadline exceeded": {
			err:    context.DeadlineExceeded,
			result: codes.DeadlineExceeded,
		},
		"should map already exists": {
			err:    baseerror.ErrAlreadyExists,
			result: codes.AlreadyExists,
		},
		"should map failed precondition": {
			err:    baseerror.ErrFailedPrecondition,
			result: codes.FailedPrecondition,
		},
		"should map invalid argument": {
			err:    baseerror.ErrInvalidArgument,
			result: codes.InvalidArgument,
		},
		"should map not found": {
			err:    baseerror.ErrNotFound,
			result: codes.NotFound,
		},
		"should map out of range": {
			err:    baseerror.ErrOutOfRange,
			result: codes.OutOfRange,
		},
		"should map permission denied": {
			err:    baseerror.ErrPermissionDenied,
			result: codes.PermissionDenied,
		},
		"should map unauthenticated": {
			err:    baseerror.ErrUnauthenticated,
			result: codes.Unauthenticated,
		},
	} {
		t.Run(message, func(t *testing.T) {
			t.Parallel()
			if c.skip {
				t.Skip()
			}

			if r := GetStatusCodeGRPC(c.err); r != c.result {
				t.Errorf("incorrect result: %v, expected: %v", r, c.result)
			}
		})
	}
}
