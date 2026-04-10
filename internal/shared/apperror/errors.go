package apperror

import "net/http"

type AppError struct {
	Code       string
	Message    string
	StatusCode int
}

func (e *AppError) Error() string {
	return e.Message
}

func New(code, message string, statusCode int) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		StatusCode: statusCode,
	}
}

var (
	ErrInvalidCredentials = New("invalid_credentials", "invalid credentials", http.StatusUnauthorized)
	ErrUnauthorized       = New("unauthorized", "unauthorized", http.StatusUnauthorized)
	ErrForbidden          = New("forbidden", "forbidden", http.StatusForbidden)
	ErrNotFound           = New("not_found", "resource not found", http.StatusNotFound)
	ErrConflict           = New("conflict", "resource conflict", http.StatusConflict)
	ErrValidation         = New("validation_error", "validation error", http.StatusBadRequest)
	ErrInternal           = New("internal_error", "internal server error", http.StatusInternalServerError)
)
