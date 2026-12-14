package handler

import (
	"errors"

	"github.com/lorsanstand/gontrol/internal/hub/service"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrAgentNotFound = status.Error(codes.NotFound, "agent not found")
	ErrTaskNotFound  = status.Error(codes.NotFound, "task not found")
	ErrUnhandled     = status.Error(codes.Internal, "unhandled error")
)

func returnCode(err error) error {
	switch {
	case errors.Is(err, service.ErrAgentNotFound):
		return ErrAgentNotFound
	case errors.Is(err, service.ErrTaskNotFound):
		return ErrTaskNotFound
	case errors.Is(err, service.ErrValidation):
		errDesc := err.Error()
		if v, ok := errors.AsType[*service.ValidationError](err); ok {
			errDesc = v.Desc
		}

		return status.Error(codes.InvalidArgument, errDesc)
	default:
		return ErrUnhandled
	}
}
