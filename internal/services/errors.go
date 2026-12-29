package services

import "errors"

var (
	// ErrNotFound identifies a missing repository row.
	ErrNotFound = errors.New("not found")
	// ErrConflict identifies a repository uniqueness or state conflict.
	ErrConflict = errors.New("conflict")
	// ErrInvalidReference identifies a missing or inactive referenced row.
	ErrInvalidReference = errors.New("invalid reference")
	// ErrPreconditionFailed identifies an atomic write comparison mismatch.
	ErrPreconditionFailed = errors.New("precondition failed")
)

// ErrorCode identifies app-layer use-case failures.
type ErrorCode string

const (
	// ErrorCodeInternal identifies a server failure with a caller-safe diagnostic.
	ErrorCodeInternal ErrorCode = "internal_error"
	// ErrorCodeInvalidRequest identifies semantically invalid input.
	ErrorCodeInvalidRequest ErrorCode = "invalid_request"
	// ErrorCodeNotFound identifies a missing domain resource.
	ErrorCodeNotFound ErrorCode = "not_found"
	// ErrorCodeConflict identifies a request that conflicts with existing state.
	ErrorCodeConflict ErrorCode = "conflict"
	// ErrorCodePreconditionFailed identifies a stale conditional write.
	ErrorCodePreconditionFailed ErrorCode = "precondition_failed"
)

// Error is an app-layer use-case error.
type Error struct {
	Code    ErrorCode
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

// Internal reports a server failure whose message is safe to return to the caller.
func Internal(message string) *Error {
	return &Error{Code: ErrorCodeInternal, Message: message}
}

// InvalidRequest returns a domain validation error.
func InvalidRequest(message string) *Error {
	return &Error{Code: ErrorCodeInvalidRequest, Message: message}
}

// NotFound returns a missing-resource error.
func NotFound(message string) *Error {
	return &Error{Code: ErrorCodeNotFound, Message: message}
}

// Conflict returns a state-conflict error.
func Conflict(message string) *Error {
	return &Error{Code: ErrorCodeConflict, Message: message}
}

// PreconditionFailed returns a stale conditional-write error.
func PreconditionFailed(message string) *Error {
	return &Error{Code: ErrorCodePreconditionFailed, Message: message}
}
