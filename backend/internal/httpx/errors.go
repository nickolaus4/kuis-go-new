// Package httpx berisi konvensi HTTP bersama: format respons, AppError, binding JSON,
// validasi, dan middleware umum. Lihat docs/api.md untuk kontraknya.
package httpx

import (
	"fmt"
	"net/http"
)

// Kode error standar (lihat docs/api.md §Kode Error).
const (
	CodeBadRequest           = "BAD_REQUEST"
	CodeValidation           = "VALIDATION_ERROR"
	CodeUnauthenticated      = "UNAUTHENTICATED"
	CodeForbidden            = "FORBIDDEN"
	CodeForbiddenOrigin      = "FORBIDDEN_ORIGIN"
	CodeNotFound             = "NOT_FOUND"
	CodeMethodNotAllowed     = "METHOD_NOT_ALLOWED"
	CodeConflict             = "CONFLICT"
	CodePublishRequirements  = "PUBLISH_REQUIREMENTS_NOT_MET"
	CodePayloadTooLarge      = "PAYLOAD_TOO_LARGE"
	CodeUnsupportedMediaType = "UNSUPPORTED_MEDIA_TYPE"
	CodeRateLimited          = "RATE_LIMITED"
	CodeInternal             = "INTERNAL_ERROR"
	CodeServiceUnavailable   = "SERVICE_UNAVAILABLE"
)

// FieldError menjelaskan kesalahan pada satu field input.
type FieldError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// AppError adalah error yang aman ditampilkan ke klien.
// Err (opsional) adalah penyebab internal: dicatat di log, tidak pernah dikirim ke klien.
type AppError struct {
	Status  int
	Code    string
	Message string
	Details []FieldError
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *AppError) Unwrap() error { return e.Err }

// WithCause menyalin AppError dengan penyebab internal (untuk log).
func (e *AppError) WithCause(err error) *AppError {
	cp := *e
	cp.Err = err
	return &cp
}

// NewError membuat AppError dengan status, kode, dan pesan bebas.
func NewError(status int, code, message string) *AppError {
	return &AppError{Status: status, Code: code, Message: message}
}

// BadRequest: body/parameter tidak bisa dibaca.
func BadRequest(message string) *AppError {
	if message == "" {
		message = "Permintaan tidak dapat dibaca."
	}
	return NewError(http.StatusBadRequest, CodeBadRequest, message)
}

// Validation: satu atau lebih field tidak valid (HTTP 422).
func Validation(details ...FieldError) *AppError {
	return &AppError{
		Status:  http.StatusUnprocessableEntity,
		Code:    CodeValidation,
		Message: "Data yang dikirim tidak valid.",
		Details: details,
	}
}

// Unauthenticated: belum login atau sesi tidak valid.
func Unauthenticated() *AppError {
	return NewError(http.StatusUnauthorized, CodeUnauthenticated, "Silakan masuk terlebih dahulu.")
}

// Forbidden: tidak berhak mengakses resource.
func Forbidden() *AppError {
	return NewError(http.StatusForbidden, CodeForbidden, "Anda tidak memiliki akses ke resource ini.")
}

// NotFound: resource tidak ditemukan (juga dipakai untuk resource milik pengguna lain).
func NotFound() *AppError {
	return NewError(http.StatusNotFound, CodeNotFound, "Data tidak ditemukan.")
}

// Conflict: state tidak mengizinkan operasi. code spesifik, mis. EMAIL_TAKEN.
func Conflict(code, message string) *AppError {
	return NewError(http.StatusConflict, code, message)
}

// Internal: error tak terduga. Pesan generik; penyebab hanya di log.
func Internal(cause error) *AppError {
	return &AppError{
		Status:  http.StatusInternalServerError,
		Code:    CodeInternal,
		Message: "Terjadi kesalahan pada server. Silakan coba lagi.",
		Err:     cause,
	}
}
