package auth_test

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/server"
	"mathsmp/backend/internal/testutil"
)

// Request paralel tidak boleh melewati batas 5 login gagal per email.
func TestParallelLoginFailuresLimited(t *testing.T) {
	pool := testutil.NewTestDB(t)
	testutil.TruncateAll(t, pool)
	app, err := server.New(server.Deps{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Auth:   auth.NewHandler(auth.NewService(pool, time.Hour), false, 100),
	})
	if err != nil {
		t.Fatal(err)
	}
	codes := make(chan int, 20)
	for range 20 {
		go func() {
			w := httptest.NewRecorder()
			app.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/auth/login",
				strings.NewReader(`{"email":"x@mail.com","password":"salah1234"}`)))
			codes <- w.Code
		}()
	}
	got := map[int]int{}
	for range 20 {
		got[<-codes]++
	}
	if got[401] != 5 || got[429] != 15 {
		t.Fatalf("status: %v", got)
	}
}

// Butir T-102: cost bcrypt, NOT_ADMIN tanpa sesi, dan batas 10 request/menit per IP.
func TestAuthCostSessionAndIPLimit(t *testing.T) {
	pool := testutil.NewTestDB(t)
	testutil.TruncateAll(t, pool)
	app, err := server.New(server.Deps{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Auth:   auth.NewHandler(auth.NewService(pool, time.Hour), false, 10),
	})
	if err != nil {
		t.Fatal(err)
	}
	call := func(path, body string) *httptest.ResponseRecorder {
		w := httptest.NewRecorder()
		app.ServeHTTP(w, httptest.NewRequest("POST", "/api/v1/auth/"+path, strings.NewReader(body)))
		return w
	}
	count := func() (sessions int, hash string) {
		err := pool.QueryRow(context.Background(),
			"SELECT (SELECT count(*) FROM sessions), password_hash FROM users").Scan(&sessions, &hash)
		if err != nil {
			t.Fatal(err)
		}
		return sessions, hash
	}

	call("register", `{"name":"Budi","email":"budi@mail.com","password":"rahasia123","grade_level":8,"guardian_consent":true}`)
	if n, hash := count(); n != 1 || !strings.HasPrefix(hash, "$2a$12$") {
		t.Fatalf("sesi=%d hash=%.7s", n, hash)
	}
	w := call("login", `{"email":"budi@mail.com","password":"rahasia123","portal":"admin"}`)
	if n, _ := count(); w.Code != 403 || !strings.Contains(w.Body.String(), "NOT_ADMIN") || n != 1 {
		t.Fatalf("NOT_ADMIN: %d sesi=%d %s", w.Code, n, w.Body)
	}
	// Instance baru: tanpa bcrypt, sehingga token tidak sempat terisi ulang (1 per 6 detik), juga di bawah -race.
	fresh, err := server.New(server.Deps{
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
		Auth:   auth.NewHandler(auth.NewService(pool, time.Hour), false, 10),
	})
	if err != nil {
		t.Fatal(err)
	}
	app = fresh
	for i := range 10 {
		if w := call("login", `{}`); w.Code == 429 {
			t.Fatalf("429 terlalu dini pada request ke-%d", i+1)
		}
	}
	if w := call("login", `{}`); w.Code != 429 || w.Header().Get("Retry-After") == "" {
		t.Fatalf("request ke-11: %d %s", w.Code, w.Body)
	}
}
