package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"mathsmp/backend/internal/storage"
)

func init() { gin.SetMode(gin.TestMode) }

type fakePinger struct{ err error }

func (f *fakePinger) Ping(context.Context) error { return f.err }

func newServer(t *testing.T, db, st Pinger) http.Handler {
	t.Helper()
	h, err := New(Deps{
		Logger:         slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
		DB:             db,
		Storage:        st,
		AllowedOrigins: []string{"http://localhost:3000"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func get(h http.Handler, path string) (*httptest.ResponseRecorder, map[string]any) {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	var body map[string]any
	_ = json.Unmarshal(w.Body.Bytes(), &body)
	return w, body
}

func TestHealthz(t *testing.T) {
	w, body := get(newServer(t, &fakePinger{}, storage.NewMemory()), "/healthz")
	if w.Code != http.StatusOK || body["status"] != "ok" {
		t.Fatalf("healthz = %d %v", w.Code, body)
	}
}

func TestReadyzAllOK(t *testing.T) {
	w, body := get(newServer(t, &fakePinger{}, storage.NewMemory()), "/readyz")
	if w.Code != http.StatusOK || body["status"] != "ready" {
		t.Fatalf("readyz = %d %v", w.Code, body)
	}
	checks := body["checks"].(map[string]any)
	if checks["database"] != "ok" || checks["storage"] != "ok" {
		t.Fatalf("checks = %v", checks)
	}
}

func TestReadyzStorageDown(t *testing.T) {
	st := storage.NewMemory()
	st.PingErr = errors.New("connection refused secret=abc")
	h := newServer(t, &fakePinger{}, st)

	w, body := get(h, "/readyz")
	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d", w.Code)
	}
	checks := body["checks"].(map[string]any)
	if checks["storage"] != "error" || checks["database"] != "ok" {
		t.Fatalf("checks = %v", checks)
	}
	if bytes.Contains(w.Body.Bytes(), []byte("secret=abc")) {
		t.Fatal("detail error tidak boleh bocor ke respons readyz")
	}

	// Pulih tanpa restart.
	st.PingErr = nil
	if w, _ := get(h, "/readyz"); w.Code != http.StatusOK {
		t.Fatalf("setelah pulih status = %d", w.Code)
	}
}

func TestUnknownAPIRouteReturnsJSON404(t *testing.T) {
	w, body := get(newServer(t, &fakePinger{}, storage.NewMemory()), "/api/v1/tidak-ada")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
	errObj, _ := body["error"].(map[string]any)
	if errObj["code"] != "NOT_FOUND" || w.Header().Get("X-Request-ID") == "" {
		t.Fatalf("body = %v, header X-Request-ID = %q", body, w.Header().Get("X-Request-ID"))
	}
}
