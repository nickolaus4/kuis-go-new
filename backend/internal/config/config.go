// Package config memuat dan memvalidasi konfigurasi aplikasi dari environment variable.
package config

import (
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Nilai APP_ENV yang valid.
const (
	EnvDevelopment = "development"
	EnvTest        = "test"
	EnvProduction  = "production"
)

// S3 berisi konfigurasi object storage (SeaweedFS S3 gateway).
type S3 struct {
	Endpoint  string // host:port tanpa skema, mis. 127.0.0.1:8333
	AccessKey string
	SecretKey string
	Bucket    string
	Region    string
	UseSSL    bool
}

// Config adalah konfigurasi lengkap proses API.
type Config struct {
	AppEnv         string
	HTTPAddr       string
	LogLevel       string
	DatabaseURL    string
	S3             S3
	SessionTTL     time.Duration
	CookieSecure   bool
	AllowedOrigins []string
	TrustedProxies []string
	MaxUploadBytes int64
	// AuthRateLimitPerMinute: batas login+register per IP per menit.
	AuthRateLimitPerMinute int
}

// IsProduction bernilai true jika APP_ENV=production.
func (c Config) IsProduction() bool { return c.AppEnv == EnvProduction }

// IsDevelopment bernilai true jika APP_ENV=development.
func (c Config) IsDevelopment() bool { return c.AppEnv == EnvDevelopment }

// Load membaca konfigurasi memakai fungsi getenv (biasanya os.Getenv).
// Semua kesalahan dikumpulkan agar pengguna melihat seluruh masalah sekaligus.
func Load(getenv func(string) string) (Config, error) {
	var errs []error
	get := func(key, def string) string {
		if v := strings.TrimSpace(getenv(key)); v != "" {
			return v
		}
		return def
	}
	required := func(key string) string {
		v := strings.TrimSpace(getenv(key))
		if v == "" {
			errs = append(errs, fmt.Errorf("%s wajib diisi", key))
		}
		return v
	}

	cfg := Config{
		AppEnv:      get("APP_ENV", EnvDevelopment),
		HTTPAddr:    get("HTTP_ADDR", ":8080"),
		LogLevel:    strings.ToLower(get("LOG_LEVEL", "info")),
		DatabaseURL: required("DATABASE_URL"),
		S3: S3{
			Endpoint:  required("S3_ENDPOINT"),
			AccessKey: required("S3_ACCESS_KEY"),
			SecretKey: required("S3_SECRET_KEY"),
			Bucket:    required("S3_BUCKET"),
			Region:    get("S3_REGION", "us-east-1"),
		},
	}

	switch cfg.AppEnv {
	case EnvDevelopment, EnvTest, EnvProduction:
	default:
		errs = append(errs, fmt.Errorf("APP_ENV harus salah satu dari development, test, production (didapat %q)", cfg.AppEnv))
	}

	switch cfg.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		errs = append(errs, fmt.Errorf("LOG_LEVEL harus salah satu dari debug, info, warn, error (didapat %q)", cfg.LogLevel))
	}

	if cfg.DatabaseURL != "" {
		if u, err := url.Parse(cfg.DatabaseURL); err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") {
			errs = append(errs, errors.New("DATABASE_URL harus berupa URL dengan skema postgres://"))
		}
	}

	if strings.Contains(cfg.S3.Endpoint, "://") {
		errs = append(errs, errors.New("S3_ENDPOINT harus berupa host:port tanpa skema (mis. 127.0.0.1:8333)"))
	}

	var err error
	if cfg.S3.UseSSL, err = parseBool(get("S3_USE_SSL", "false")); err != nil {
		errs = append(errs, fmt.Errorf("S3_USE_SSL: %w", err))
	}
	if cfg.CookieSecure, err = parseBool(get("COOKIE_SECURE", "false")); err != nil {
		errs = append(errs, fmt.Errorf("COOKIE_SECURE: %w", err))
	}
	if cfg.SessionTTL, err = time.ParseDuration(get("SESSION_TTL", "168h")); err != nil {
		errs = append(errs, fmt.Errorf("SESSION_TTL tidak valid (contoh: 168h): %w", err))
	} else if cfg.SessionTTL < time.Minute {
		errs = append(errs, errors.New("SESSION_TTL minimal 1m"))
	}
	if cfg.MaxUploadBytes, err = strconv.ParseInt(get("MAX_UPLOAD_BYTES", "5242880"), 10, 64); err != nil || cfg.MaxUploadBytes <= 0 {
		errs = append(errs, errors.New("MAX_UPLOAD_BYTES harus bilangan bulat positif"))
	}

	if cfg.AuthRateLimitPerMinute, err = strconv.Atoi(get("AUTH_RATE_LIMIT_PER_MINUTE", "10")); err != nil || cfg.AuthRateLimitPerMinute <= 0 {
		errs = append(errs, errors.New("AUTH_RATE_LIMIT_PER_MINUTE harus bilangan bulat positif"))
	}

	cfg.AllowedOrigins = splitList(get("ALLOWED_ORIGINS", "http://localhost:3000"))
	for _, o := range cfg.AllowedOrigins {
		u, perr := url.Parse(o)
		if perr != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || (u.Path != "" && u.Path != "/") {
			errs = append(errs, fmt.Errorf("ALLOWED_ORIGINS berisi origin tidak valid: %q (format: https://domain.tld)", o))
		}
	}

	cfg.TrustedProxies = splitList(get("TRUSTED_PROXIES", ""))
	for _, p := range cfg.TrustedProxies {
		if _, perr := netip.ParsePrefix(p); perr == nil {
			continue
		}
		if _, perr := netip.ParseAddr(p); perr != nil {
			errs = append(errs, fmt.Errorf("TRUSTED_PROXIES berisi IP/CIDR tidak valid: %q", p))
		}
	}

	if cfg.IsProduction() && !cfg.CookieSecure {
		errs = append(errs, errors.New("COOKIE_SECURE wajib true saat APP_ENV=production"))
	}

	if len(errs) > 0 {
		return Config{}, fmt.Errorf("konfigurasi tidak valid:\n  - %w", joinLines(errs))
	}
	return cfg, nil
}

func parseBool(s string) (bool, error) {
	b, err := strconv.ParseBool(s)
	if err != nil {
		return false, fmt.Errorf("nilai boolean tidak valid %q (gunakan true/false)", s)
	}
	return b, nil
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if p := strings.TrimSpace(part); p != "" {
			out = append(out, strings.TrimSuffix(p, "/"))
		}
	}
	return out
}

// joinLines menggabungkan error menjadi satu error dengan pemisah baris yang rapi.
func joinLines(errs []error) error {
	msgs := make([]string, len(errs))
	for i, e := range errs {
		msgs[i] = e.Error()
	}
	return errors.New(strings.Join(msgs, "\n  - "))
}
