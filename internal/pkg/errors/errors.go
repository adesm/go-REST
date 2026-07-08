package errors

import (
	"fmt"
	"net/http"
	"rest-api/internal/pkg/response"
)

// AppError is a custom error type that contains an HTTP status code, a public message, and the original internal error.
type AppError struct {
	Code    int
	Message string
	Err     error
	Errors  []response.ErrorDetail
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap allows standard errors.Is and errors.As to work.
func (e *AppError) Unwrap() error {
	return e.Err
}

// New creates a new AppError.
func New(code int, message string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Err:     err,
	}
}

// Common error constructors

func NewNotFoundError(message string) *AppError {
	return New(http.StatusNotFound, message, nil)
}

func NewBadRequestError(message string, err error) *AppError {
	return New(http.StatusBadRequest, message, err)
}

func NewValidationError(errors []response.ErrorDetail) *AppError {
	appErr := New(http.StatusBadRequest, "Validation failed", nil)
	appErr.Errors = errors
	return appErr
}

func NewInternalError(err error) *AppError {
	return New(http.StatusInternalServerError, "Internal Server Error", err)
}

func NewUnauthorizedError(message string) *AppError {
	return New(http.StatusUnauthorized, message, nil)
}
