// Package apperror ini rumahnya satu tipe error yang dipakai bareng-bareng
// di semua layer (domain, application, infrastructure, HTTP). Jadi tiap
// error punya kode yang gampang dibaca mesin + HTTP status bawaan,
// tanpa bikin domain layer harus tau soal HTTP segala.
package apperror

import (
	"errors"
	"fmt"
	"net/http"
)

type Code string

const (
	CodeValidation   Code = "VALIDATION_ERROR"
	CodeNotFound     Code = "NOT_FOUND"
	CodeConflict     Code = "CONFLICT"
	CodeUnauthorized Code = "UNAUTHORIZED"
	CodeForbidden    Code = "FORBIDDEN"
	CodeInternal     Code = "INTERNAL_ERROR"
	CodeBadRequest   Code = "BAD_REQUEST"
	CodeTooManyReqs  Code = "TOO_MANY_REQUESTS"
)

// AppError adalah tipe error resmi yang dibalikin sama domain/application layer.
type AppError struct {
	Code    Code
	Message string
	Status  int
	Err     error // error asli yang "dibungkus" di sini, kalau ada — ini gak pernah dikirim ke response JSON
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code Code, status int, message string) *AppError {
	return &AppError{Code: code, Status: status, Message: message}
}

func Wrap(code Code, status int, message string, err error) *AppError {
	return &AppError{Code: code, Status: status, Message: message, Err: err}
}

func NotFound(message string) *AppError {
	return New(CodeNotFound, http.StatusNotFound, message)
}

func Validation(message string) *AppError {
	return New(CodeValidation, http.StatusUnprocessableEntity, message)
}

func Conflict(message string) *AppError {
	return New(CodeConflict, http.StatusConflict, message)
}

func Unauthorized(message string) *AppError {
	return New(CodeUnauthorized, http.StatusUnauthorized, message)
}

func Forbidden(message string) *AppError {
	return New(CodeForbidden, http.StatusForbidden, message)
}

func BadRequest(message string) *AppError {
	return New(CodeBadRequest, http.StatusBadRequest, message)
}

func Internal(message string, err error) *AppError {
	return Wrap(CodeInternal, http.StatusInternalServerError, message, err)
}

// As bakal narik *AppError dari err. Kalau err ternyata bukan AppError
// (misal error random dari library luar), fallback-nya jadi internal error
// generik. Handler pakai fungsi ini sebagai satu-satunya pintu buat ubah
// error apapun jadi response HTTP yang aman dikirim ke client.
func As(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return Internal("an unexpected error occurred", err)
}
