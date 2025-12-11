package errors

import "fmt"

// Error codes
const (
	ErrCodeNotFound      = "URL_NOT_FOUND"
	ErrCodeExpired       = "URL_EXPIRED"
	ErrCodeValidation    = "INVALID_URL"
	ErrCodeDatabase      = "DATABASE_ERROR"
	ErrCodeInternal      = "INTERNAL_ERROR"
	ErrCodeInvalidInput  = "INVALID_INPUT"
	ErrCodeConflict      = "CONFLICT"
)

// NotFoundError represents a resource not found error
type NotFoundError struct {
	Code    string
	Message string
}

func (e *NotFoundError) Error() string {
	return e.Message
}

func NewNotFoundError(message string) *NotFoundError {
	return &NotFoundError{
		Code:    ErrCodeNotFound,
		Message: message,
	}
}

// ExpiredError represents an expired resource error
type ExpiredError struct {
	Code    string
	Message string
}

func (e *ExpiredError) Error() string {
	return e.Message
}

func NewExpiredError(message string) *ExpiredError {
	return &ExpiredError{
		Code:    ErrCodeExpired,
		Message: message,
	}
}

// ValidationError represents a validation error
type ValidationError struct {
	Code    string
	Message string
	Field   string
}

func (e *ValidationError) Error() string {
	if e.Field != "" {
		return fmt.Sprintf("%s: %s", e.Field, e.Message)
	}
	return e.Message
}

func NewValidationError(field, message string) *ValidationError {
	return &ValidationError{
		Code:    ErrCodeValidation,
		Message: message,
		Field:   field,
	}
}

// DatabaseError represents a database operation error
type DatabaseError struct {
	Code    string
	Message string
	Err     error
}

func (e *DatabaseError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *DatabaseError) Unwrap() error {
	return e.Err
}

func NewDatabaseError(message string, err error) *DatabaseError {
	return &DatabaseError{
		Code:    ErrCodeDatabase,
		Message: message,
		Err:     err,
	}
}

// InternalError represents an internal server error
type InternalError struct {
	Code    string
	Message string
	Err     error
}

func (e *InternalError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *InternalError) Unwrap() error {
	return e.Err
}

func NewInternalError(message string, err error) *InternalError {
	return &InternalError{
		Code:    ErrCodeInternal,
		Message: message,
		Err:     err,
	}
}

// ConflictError represents a resource conflict error (e.g., duplicate short code)
type ConflictError struct {
	Code    string
	Message string
}

func (e *ConflictError) Error() string {
	return e.Message
}

func NewConflictError(message string) *ConflictError {
	return &ConflictError{
		Code:    ErrCodeConflict,
		Message: message,
	}
}
