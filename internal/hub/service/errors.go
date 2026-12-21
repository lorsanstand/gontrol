package service

import (
	"errors"
	"fmt"
)

var ErrAgentNotFound error = errors.New("agent not found")
var ErrTaskNotFound error = errors.New("task not found")
var ErrUserNotFound error = errors.New("user not found")
var ErrValidation error = errors.New("failed validation")
var ErrPermissionDenied error = errors.New("permission denied")
var ErrUserIsAlreadyExists error = errors.New("user is already exists")

type ValidationError struct {
	Desc string
}

func (v *ValidationError) Error() string {
	return fmt.Sprintf("validation error: %s", v.Desc)
}

func (v *ValidationError) Unwrap() error {
	return ErrValidation
}
