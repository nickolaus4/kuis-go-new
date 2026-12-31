// Command api menjalankan HTTP API MathSMP.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"mathsmp/backend/internal/admin"
	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/config"
	"mathsmp/backend/internal/content"
	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/logx"
	"mathsmp/backend/internal/media"
	"mathsmp/backend/internal/practice"
	"mathsmp/backend/internal/server"
	"mathsmp/backend/internal/storage"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fatal:", err)
		os.Exit(1)
	}
}

// cleanupSessions menghapus sesi kedaluwarsa saat start lalu tiap jam.
func cleanupSessions(ctx context.Context, log *slog.Logger, svc *auth.Service) {
	ticker := time.NewTicker(time.Hour)
	defer ticker.Stop()
	for {
		if n, err := svc.DeleteExpiredSessions(ctx); err != nil {
			log.Warn("session_cleanup_failed", slog.Any("error", err))
		} else if n > 0 {
			log.Info("expired sessions deleted", slog.Int64("count", n))
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func run() error {
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	log := logx.New(cfg.AppEnv, cfg.LogLevel)
	slog.SetDefault(log)
	if cfg.IsDevelopment() {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// --- PostgreSQL ---
	pool, err := db.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.WaitReady(ctx, pool, 30*time.Second); err != nil {
		return fmt.Errorf("database tidak dapat dijangkau (sudah `make infra-up`?): %w", err)
	}
	log.Info("database ready")

	// --- Object storage (SeaweedFS S3) ---
	store, err := storage.NewS3(storage.S3Config{
		Endpoint:  cfg.S3.Endpoint,
		AccessKey: cfg.S3.AccessKey,
		SecretKey: cfg.S3.SecretKey,
		Bucket:    cfg.S3.Bucket,
		Region:    cfg.S3.Region,
		UseSSL:    cfg.S3.UseSSL,
	})
	if err != nil {
		return err
	}
	if err := db.Retry(ctx, 60*time.Second, store.EnsureBucket); err != nil {
		return fmt.Errorf("object storage tidak siap (cek SeaweedFS & S3_ACCESS_KEY/S3_SECRET_KEY): %w", err)
	}
	log.Info("bucket ready", slog.String("bucket", cfg.S3.Bucket))

	// --- Auth ---
	authSvc := auth.NewService(pool, cfg.SessionTTL)
	go cleanupSessions(ctx, log, authSvc)

	// --- HTTP ---
	handler, err := server.New(server.Deps{
		Auth:           auth.NewHandler(authSvc, cfg.CookieSecure, cfg.AuthRateLimitPerMinute),
		Media:          media.NewHandler(sqlcdb.New(pool), store, cfg.MaxUploadBytes),
		Content:        content.NewHandler(pool),
		Practice:       practice.NewHandler(pool),
		Admin:          admin.NewHandler(pool),
		Logger:         log,
		DB:             pool,
		Storage:        store,
		AllowedOrigins: cfg.AllowedOrigins,
		TrustedProxies: cfg.TrustedProxies,
		MaxUploadBytes: cfg.MaxUploadBytes,
	})
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelError),
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("http server listening", slog.String("addr", cfg.HTTPAddr), slog.String("env", cfg.AppEnv))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		if err != nil {
			return fmt.Errorf("http server: %w", err)
		}
	case <-ctx.Done():
		log.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}
	log.Info("shutdown complete")
	return nil
}
