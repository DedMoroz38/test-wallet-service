package apperr

import "net/http"

type AppError struct {
	Code       string
	Message    string
	HTTPStatus int
}

func (e *AppError) Error() string { return e.Message }

func InsufficientFunds(msg string) *AppError {
	return &AppError{Code: "INSUFFICIENT_FUNDS", Message: msg, HTTPStatus: http.StatusUnprocessableEntity}
}

func ValidationError(msg string) *AppError {
	return &AppError{Code: "VALIDATION_ERROR", Message: msg, HTTPStatus: http.StatusBadRequest}
}

func TransactionFailed(msg string) *AppError {
	return &AppError{Code: "TRANSACTION_FAILED", Message: msg, HTTPStatus: http.StatusConflict}
}

func Unauthorized() *AppError {
	return &AppError{Code: "UNAUTHORIZED", Message: "missing or invalid token", HTTPStatus: http.StatusUnauthorized}
}
