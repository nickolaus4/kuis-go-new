package httpx

import (
	"log/slog"

	"github.com/gin-gonic/gin"
)

// EngineOptions mengatur pembuatan engine Gin bersama.
type EngineOptions struct {
	Logger         *slog.Logger
	AllowedOrigins []string
	TrustedProxies []string
	// DrainLimit adalah batas byte sisa body yang dibuang setelah handler (lihat DrainBody).
	// 0 → default 6 MiB (cukup untuk upload 5 MiB + overhead multipart).
	DrainLimit int64
}

// DefaultDrainLimit dipakai jika EngineOptions.DrainLimit = 0.
const DefaultDrainLimit int64 = 6 << 20

// NewEngine membuat *gin.Engine dengan rantai middleware standar:
//
//	RequestID → AccessLog → DrainBody → Recovery → ErrorHandler → SecurityHeaders → OriginCheck → handler
//
// Urutan ini memastikan: setiap respons (termasuk panic dan 404) memiliki X-Request-ID,
// tercatat di access log dengan status akhirnya, dan error selalu berbentuk JSON.
func NewEngine(opts EngineOptions) (*gin.Engine, error) {
	setupValidator()

	r := gin.New()
	r.HandleMethodNotAllowed = true
	r.ContextWithFallback = true
	if err := r.SetTrustedProxies(opts.TrustedProxies); err != nil {
		return nil, err
	}

	drain := opts.DrainLimit
	if drain == 0 {
		drain = DefaultDrainLimit
	}

	r.Use(
		RequestIDMiddleware(),
		AccessLog(opts.Logger),
		DrainBody(drain),
		Recovery(opts.Logger),
		ErrorHandler(opts.Logger),
		SecurityHeaders(),
		OriginCheck(opts.AllowedOrigins),
	)
	r.NoRoute(NotFoundHandler)
	r.NoMethod(MethodNotAllowedHandler)
	return r, nil
}
