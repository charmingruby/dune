package customerr

import (
	"errors"
)

type ErrorType string

const (
	TypeUpstream   = "UPSTREAM"
	TypeNotFound   = "NOT_FOUND"
	TypeInternal   = "INTERNAL"
	TypeValidation = "VALIDATION"
	TypeConflict   = "CONFLICT"
)

type Error struct {
	Err     error
	Type    ErrorType
	Message string
}

func New(t ErrorType, message string, err error) *Error {
	return &Error{
		Type:    t,
		Message: message,
		Err:     err,
	}
}

func (e *Error) Error() string {
	return e.Message
}

func (e *Error) Unwrap() error {
	return e.Err
}

func NotFound(message string) *Error {
	return New(TypeNotFound, message, nil)
}

func Conflict(message string) *Error {
	return New(TypeConflict, message, nil)
}

func Validation(message string) *Error {
	return New(TypeValidation, message, nil)
}

func Internal(message string, err error) *Error {
	return New(TypeInternal, message, err)
}

func IsType(err error, t ErrorType) bool {
	var e *Error
	return errors.As(err, &e) && e.Type == t
}
