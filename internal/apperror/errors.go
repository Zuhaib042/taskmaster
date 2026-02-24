package apperror

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError is our application-level error type.
// It carries an HTTP status, a safe user-facing message, and the internal cause.

type AppError struct {
	StatusCode int
	Message string
	Err error
}

// Error satisfies the error interface.
func (e *AppError) Error() string {
  if e.Err != nil {
		return fmt.Sprintf("status %d: %s - internal error: %v", e.StatusCode, e.Message, e.Err)
	}
	return e.Message
}

// Unwrap allows errors.Is() and errors.As() to see through AppError. This is crucial for error handling in middleware and errros.As to work in FromError.
func (e *AppError) Unwrap() error {
	return e.Err
}

// Constructor helpers — these are your "named constructors" for common cases.

func NotFound(msg string) *AppError {
	return &AppError{
		StatusCode: http.StatusNotFound,
		Message: msg,
	}
}

func BadRequest(msg string) *AppError {
	return &AppError{
		StatusCode: http.StatusBadRequest,
		Message: msg,
	}
}

func Internal(msg string, err error) *AppError {
	return &AppError{
		StatusCode: http.StatusInternalServerError,
		Message: msg,
		Err: err,
	}
}

func Unauthorized(msg string) *AppError {
	return &AppError{
		StatusCode: http.StatusUnauthorized,
		Message: msg,
	}
}

func Forbidden(msg string) *AppError {
	return &AppError{
		StatusCode: http.StatusForbidden,
		Message: msg,
	}
}

// Sentinel errors — package-level named errors for common domain cases.
// Use errors.Is(err, ErrNotFound) to check for these.
var (
	ErrNotFound = errors.New("resource not found")
	ErrUnauthorized = errors.New("unauthorized")
	ErrForbidden = errors.New("forbidden")
)

// FromError extracts an *AppError from any error, falling back to 500.
// This is used in middleware to convert any error into an HTTP response.
func FromError(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		fmt.Printf("I am in FromError errors.As")
		return appErr // Found an *AppError in the error chain
	}
	// Didn't find one, so wrap it as a generic 500 error
	return &AppError{
		StatusCode: http.StatusInternalServerError,
		Message: "internal server error",
	}
} 


