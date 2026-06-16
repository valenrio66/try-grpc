package errors

import "errors"

var (
	ErrNotFound       = errors.New("record not found")
	ErrDuplicateEmail = errors.New("email already registered")
	ErrDuplicate      = errors.New("record already exists")
	ErrUnauthorized   = errors.New("unauthorized access")
	ErrInvalidPayload = errors.New("invalid request payload")
)
