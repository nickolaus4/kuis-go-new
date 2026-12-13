package httpx

import (
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	headerRequestID = "X-Request-ID"
	ctxRequestID    = "request_id"
	// CtxUserID adalah kunci gin.Context untuk ID pengguna yang login (diisi middleware auth nanti).
	CtxUserID = "user_id"
)

var validRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{8,64}$`)

// RequestID mengembalikan request ID dari konteks.
func RequestID(c *gin.Context) string {
	return c.GetString(ctxRequestID)
}

// RequestIDMiddleware menerima X-Request-ID masuk jika formatnya aman, jika tidak membuat UUID baru.
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(headerRequestID)
		if !validRequestID.MatchString(id) {
			id = uuid.NewString()
		}
		c.Set(ctxRequestID, id)
		c.Header(headerRequestID, id)
		c.Next()
	}
}

// AccessLog mencatat satu baris per request. Tidak mencatat body, query string, Cookie, atau Authorization.
func AccessLog(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		status := c.Writer.Status()
		attrs := []any{
			slog.String("method", c.Request.Method),
			slog.String("path", c.Request.URL.Path),
			slog.Int("status", status),
			slog.Int64("latency_ms", time.Since(start).Milliseconds()),
			slog.String("request_id", RequestID(c)),
			slog.String("client_ip", c.ClientIP()),
			slog.Int("bytes", c.Writer.Size()),
		}
		if uid := c.GetString(CtxUserID); uid != "" {
			attrs = append(attrs, slog.String("user_id", uid))
		}

		level := slog.LevelInfo
		switch {
		case status >= 500:
			level = slog.LevelError
		case status >= 400:
			level = slog.LevelWarn
		}
		log.Log(c.Request.Context(), level, "http_request", attrs...)
	}
}

// Recovery menangkap panic, mencatat stack trace, dan membalas 500 INTERNAL_ERROR.
func Recovery(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Error("panic_recovered",
					slog.Any("panic", rec),
					slog.String("request_id", RequestID(c)),
					slog.String("stack", string(debug.Stack())),
				)
				if !c.Writer.Written() {
					writeError(c, Internal(nil))
				} else {
					c.Abort()
				}
			}
		}()
		c.Next()
	}
}

// ErrorHandler menulis respons JSON untuk error yang didaftarkan handler lewat Fail/H.
// Error non-AppError dicatat lengkap di log tetapi klien hanya menerima pesan generik.
func ErrorHandler(log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}
		appErr := AsAppError(c.Errors.Last().Err)
		if appErr.Status >= 500 || appErr.Err != nil {
			log.Error("request_error",
				slog.String("request_id", RequestID(c)),
				slog.String("code", appErr.Code),
				slog.Any("error", appErr),
			)
		}
		if c.Writer.Written() {
			return
		}
		writeError(c, appErr)
	}
}

// SecurityHeaders menambahkan header keamanan dasar untuk respons API.
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "strict-origin-when-cross-origin")
		h.Set("X-Frame-Options", "DENY")
		c.Next()
	}
}

// OriginCheck menolak request yang mengubah state (POST/PUT/PATCH/DELETE) jika header Origin
// ada tetapi tidak termasuk daftar yang diizinkan. Request tanpa Origin (non-browser) diloloskan.
func OriginCheck(allowed []string) gin.HandlerFunc {
	set := make(map[string]struct{}, len(allowed))
	for _, o := range allowed {
		set[o] = struct{}{}
	}
	return func(c *gin.Context) {
		switch c.Request.Method {
		case http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete:
			if origin := c.GetHeader("Origin"); origin != "" {
				if _, ok := set[origin]; !ok {
					Fail(c, NewError(http.StatusForbidden, CodeForbiddenOrigin, "Origin permintaan tidak diizinkan."))
					return
				}
			}
		}
		c.Next()
	}
}

// DrainBody membuang sisa body request (maksimal limit byte) setelah handler selesai.
//
// Tanpa ini, jika handler menolak request lebih awal (404/401/403/413) tanpa membaca body
// besar, server Go menutup koneksi sementara reverse proxy (Next.js rewrites) masih mengirim
// body. Proxy lalu gagal (EPIPE) dan klien menerima 500 alih-alih status yang benar.
func DrainBody(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		body := c.Request.Body
		c.Next()
		if body != nil && body != http.NoBody && limit > 0 {
			_, _ = io.CopyN(io.Discard, body, limit)
		}
	}
}

// NotFoundHandler dipakai untuk engine.NoRoute.
func NotFoundHandler(c *gin.Context) {
	Fail(c, NewError(http.StatusNotFound, CodeNotFound, "Endpoint tidak ditemukan."))
}

// MethodNotAllowedHandler dipakai untuk engine.NoMethod.
func MethodNotAllowedHandler(c *gin.Context) {
	Fail(c, NewError(http.StatusMethodNotAllowed, CodeMethodNotAllowed, "Metode HTTP tidak diizinkan untuk endpoint ini."))
}
