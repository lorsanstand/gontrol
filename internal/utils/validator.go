package utils

import (
	"errors"
	"strings"

	"github.com/go-playground/validator/v10"
)

func FormatValidationErrors(err error) string {
	var validationErrors validator.ValidationErrors
	ok := errors.As(err, &validationErrors)
	if !ok {
		return "Validation failed"
	}

	var messages []string

	for _, e := range validationErrors {
		switch e.Tag() {
		case "required":
			messages = append(messages, e.Field()+" is required")
		case "min":
			messages = append(messages, e.Field()+" is too short")
		case "max":
			messages = append(messages, e.Field()+" is too long")
		default:
			messages = append(messages, e.Field()+" is invalid")
		}
	}

	return strings.Join(messages, "; ")
}
