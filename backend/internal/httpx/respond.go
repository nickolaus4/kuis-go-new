package httpx

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

// PageMeta adalah metadata paginasi.
type PageMeta struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

type dataEnvelope struct {
	Data any `json:"data"`
}

type pageEnvelope struct {
	Data any      `json:"data"`
	Meta PageMeta `json:"meta"`
}

type errorBody struct {
	Code    string       `json:"code"`
	Message string       `json:"message"`
	Details []FieldError `json:"details,omitempty"`
}

type errorEnvelope struct {
	Error     errorBody `json:"error"`
	RequestID string    `json:"request_id"`
}

// OK menulis {"data": data} dengan status yang diberikan.
func OK(c *gin.Context, status int, data any) {
	c.JSON(status, dataEnvelope{Data: data})
}

// Page menulis {"data": items, "meta": meta} dengan status 200.
func Page(c *gin.Context, items any, meta PageMeta) {
	c.JSON(http.StatusOK, pageEnvelope{Data: items, Meta: meta})
}

// NoContent menulis status 204 tanpa body.
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// Fail mendaftarkan err ke konteks dan menghentikan rantai handler.
// Middleware ErrorHandler yang akan menulis respons JSON-nya.
func Fail(c *gin.Context, err error) {
	_ = c.Error(err)
	c.Abort()
}

// H mengadaptasi handler yang mengembalikan error menjadi gin.HandlerFunc.
func H(fn func(c *gin.Context) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := fn(c); err != nil {
			Fail(c, err)
		}
	}
}

// writeError menulis envelope error. Dipakai oleh ErrorHandler dan Recovery.
func writeError(c *gin.Context, appErr *AppError) {
	c.AbortWithStatusJSON(appErr.Status, errorEnvelope{
		Error: errorBody{
			Code:    appErr.Code,
			Message: appErr.Message,
			Details: appErr.Details,
		},
		RequestID: RequestID(c),
	})
}

// AsAppError mengubah error apa pun menjadi *AppError (error asing → INTERNAL_ERROR).
func AsAppError(err error) *AppError {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}
	return Internal(err)
}
