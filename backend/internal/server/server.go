// Package server merakit router HTTP aplikasi.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"mathsmp/backend/internal/admin"
	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/content"
	"mathsmp/backend/internal/httpx"
	"mathsmp/backend/internal/media"
	"mathsmp/backend/internal/practice"
)

// Pinger adalah dependensi yang bisa dicek kesiapannya (DB pool, object storage).
type Pinger interface {
	Ping(ctx context.Context) error
}

// Deps adalah dependensi yang dibutuhkan router.
type Deps struct {
	Logger         *slog.Logger
	DB             Pinger
	Storage        Pinger
	AllowedOrigins []string
	TrustedProxies []string
	// MaxUploadBytes dipakai untuk menghitung batas DrainBody (upload + 1 MiB overhead).
	MaxUploadBytes int64
	// Auth boleh nil (test health check).
	Auth *auth.Handler
	// Media dan Content boleh nil.
	Media   *media.Handler
	Content *content.Handler
	// Practice boleh nil.
	Practice *practice.Handler
	// Admin boleh nil.
	Admin *admin.Handler
}

// New membuat http.Handler aplikasi.
//
// Route saat ini:
//
//	GET /healthz  — liveness (tanpa cek dependensi)
//	GET /readyz   — readiness (cek database & storage)
//	/api/v1/*     — API aplikasi (diisi pada task berikutnya)
func New(d Deps) (*gin.Engine, error) {
	r, err := httpx.NewEngine(httpx.EngineOptions{
		Logger:         d.Logger,
		AllowedOrigins: d.AllowedOrigins,
		TrustedProxies: d.TrustedProxies,
		DrainLimit:     drainLimit(d.MaxUploadBytes),
	})
	if err != nil {
		return nil, err
	}

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/readyz", readyz(d.Logger, map[string]Pinger{"database": d.DB, "storage": d.Storage}))

	// Grup API v1. Endpoint fitur didaftarkan di sini.
	api := r.Group("/api/v1")
	if d.Auth != nil {
		adminAPI := d.Auth.Register(api)
		if d.Media != nil {
			adminAPI.POST("/media", httpx.H(d.Media.Upload))
		}
		if d.Admin != nil {
			d.Admin.Register(adminAPI)
		}
		if d.Practice != nil {
			d.Practice.Register(api.Group("", auth.RequireAuth))
		}
		if d.Content != nil {
			d.Content.Register(adminAPI)
			d.Content.RegisterCatalog(api.Group("", auth.RequireAuth))
		}
	}
	if d.Media != nil {
		// Di luar grup api: respons publik yang di-cache tidak boleh membawa Set-Cookie dari loadSession.
		r.GET("/api/v1/media/:id", httpx.H(d.Media.Serve))
	}

	return r, nil
}

func drainLimit(maxUpload int64) int64 {
	if maxUpload <= 0 {
		return 0 // pakai default httpx
	}
	return maxUpload + 1<<20
}

// readyz memeriksa semua dependensi secara paralel dengan timeout 2 detik per cek.
// Detail error hanya dicatat di log, respons hanya berisi "ok"/"error".
func readyz(log *slog.Logger, checks map[string]Pinger) gin.HandlerFunc {
	return func(c *gin.Context) {
		results := make(map[string]string, len(checks))
		var mu sync.Mutex
		var wg sync.WaitGroup
		for name, p := range checks {
			wg.Add(1)
			go func(name string, p Pinger) {
				defer wg.Done()
				ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
				defer cancel()
				status := "ok"
				if p == nil {
					status = "error"
				} else if err := p.Ping(ctx); err != nil {
					status = "error"
					log.Warn("readiness_check_failed", slog.String("check", name), slog.Any("error", err))
				}
				mu.Lock()
				results[name] = status
				mu.Unlock()
			}(name, p)
		}
		wg.Wait()

		code, overall := http.StatusOK, "ready"
		for _, s := range results {
			if s != "ok" {
				code, overall = http.StatusServiceUnavailable, "not_ready"
				break
			}
		}
		c.JSON(code, gin.H{"status": overall, "checks": results})
	}
}
