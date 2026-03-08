package service

import "net/http"

// AppError is the domain-level error type returned by services.
type AppError struct {
	Code       string `json:"code"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

func NewAppError(code, message string, status int) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: status}
}

func NotFound(code, message string) *AppError {
	return NewAppError(code, message, http.StatusNotFound)
}

func Forbidden(code, message string) *AppError {
	return NewAppError(code, message, http.StatusForbidden)
}

func BadRequest(code, message string) *AppError {
	return NewAppError(code, message, http.StatusBadRequest)
}

func Unauthorized(code, message string) *AppError {
	return NewAppError(code, message, http.StatusUnauthorized)
}

func Internal(code, message string) *AppError {
	return NewAppError(code, message, http.StatusInternalServerError)
}
