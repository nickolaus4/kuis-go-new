package config

import (
	"strings"
	"testing"
	"time"
)

func envFrom(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

func validEnv() map[string]string {
	return map[string]string{
		"DATABASE_URL":  "postgres://u:p@127.0.0.1:5432/db?sslmode=disable",
		"S3_ENDPOINT":   "127.0.0.1:8333",
		"S3_ACCESS_KEY": "ak",
		"S3_SECRET_KEY": "sk",
		"S3_BUCKET":     "mathsmp-media",
	}
}

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load(envFrom(validEnv()))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.AppEnv != EnvDevelopment || cfg.HTTPAddr != ":8080" || cfg.SessionTTL != 168*time.Hour {
		t.Fatalf("default tidak sesuai: %+v", cfg)
	}
	if len(cfg.AllowedOrigins) != 1 || cfg.AllowedOrigins[0] != "http://localhost:3000" {
		t.Fatalf("AllowedOrigins default = %v", cfg.AllowedOrigins)
	}
	if cfg.S3.Region != "us-east-1" || cfg.MaxUploadBytes != 5242880 {
		t.Fatalf("S3/MaxUpload default salah: %+v", cfg)
	}
}

func TestLoadMissingRequiredListsAllVariables(t *testing.T) {
	_, err := Load(envFrom(map[string]string{}))
	if err == nil {
		t.Fatal("Load() seharusnya error")
	}
	for _, key := range []string{"DATABASE_URL", "S3_ENDPOINT", "S3_ACCESS_KEY", "S3_SECRET_KEY", "S3_BUCKET"} {
		if !strings.Contains(err.Error(), key) {
			t.Errorf("pesan error tidak menyebut %s: %v", key, err)
		}
	}
}

func TestLoadInvalidValues(t *testing.T) {
	cases := map[string]struct {
		key, value, want string
	}{
		"session ttl":   {"SESSION_TTL", "abc", "SESSION_TTL"},
		"app env":       {"APP_ENV", "staging", "APP_ENV"},
		"origin":        {"ALLOWED_ORIGINS", "localhost:3000", "ALLOWED_ORIGINS"},
		"proxy":         {"TRUSTED_PROXIES", "bukan-ip", "TRUSTED_PROXIES"},
		"bool":          {"COOKIE_SECURE", "ya", "COOKIE_SECURE"},
		"s3 scheme":     {"S3_ENDPOINT", "http://127.0.0.1:8333", "S3_ENDPOINT"},
		"database url":  {"DATABASE_URL", "mysql://x", "DATABASE_URL"},
		"upload bytes":  {"MAX_UPLOAD_BYTES", "-1", "MAX_UPLOAD_BYTES"},
		"log level":     {"LOG_LEVEL", "verbose", "LOG_LEVEL"},
		"ttl too short": {"SESSION_TTL", "10s", "SESSION_TTL"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env := validEnv()
			env[tc.key] = tc.value
			_, err := Load(envFrom(env))
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v, ingin menyebut %s", err, tc.want)
			}
		})
	}
}

func TestLoadProductionRequiresSecureCookie(t *testing.T) {
	env := validEnv()
	env["APP_ENV"] = EnvProduction
	if _, err := Load(envFrom(env)); err == nil || !strings.Contains(err.Error(), "COOKIE_SECURE") {
		t.Fatalf("produksi tanpa COOKIE_SECURE harus ditolak, err = %v", err)
	}
	env["COOKIE_SECURE"] = "true"
	if _, err := Load(envFrom(env)); err != nil {
		t.Fatalf("produksi dengan COOKIE_SECURE=true harus lolos: %v", err)
	}
}

func TestLoadParsesLists(t *testing.T) {
	env := validEnv()
	env["ALLOWED_ORIGINS"] = " http://localhost:3000/ , https://mathsmp.id "
	env["TRUSTED_PROXIES"] = "127.0.0.1, ::1, 10.0.0.0/8"
	cfg, err := Load(envFrom(env))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if got := strings.Join(cfg.AllowedOrigins, "|"); got != "http://localhost:3000|https://mathsmp.id" {
		t.Fatalf("AllowedOrigins = %q", got)
	}
	if len(cfg.TrustedProxies) != 3 {
		t.Fatalf("TrustedProxies = %v", cfg.TrustedProxies)
	}
}
