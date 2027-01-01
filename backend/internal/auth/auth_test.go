package auth_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/server"
	"mathsmp/backend/internal/testutil"
)

func TestAuthFlow(t *testing.T) {
	pool := testutil.NewTestDB(t)
	testutil.TruncateAll(t, pool)
	ctx := context.Background()
	svc := auth.NewService(pool, time.Hour)
	app, err := server.New(server.Deps{Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), Auth: auth.NewHandler(svc, false, 100)})
	if err != nil {
		t.Fatal(err)
	}

	call := func(method, path, body, cookie string, want int) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		w := httptest.NewRecorder()
		app.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("%s %s = %d, ingin %d: %s", method, path, w.Code, want, w.Body)
		}
		if strings.Contains(w.Body.String(), "password_hash") {
			t.Fatalf("hash bocor: %s", w.Body)
		}
		return w
	}
	session := func(w *httptest.ResponseRecorder) string {
		c := w.Result().Cookies()[0]
		if !c.HttpOnly || c.SameSite != http.SameSiteLaxMode {
			t.Fatalf("atribut cookie salah: %+v", c)
		}
		return c.Name + "=" + c.Value
	}

	const reg = `{"name":"Budi","email":"Budi@Mail.com","password":"rahasia123","grade_level":8,"guardian_consent":true}`
	student := session(call("POST", "/auth/register", reg, "", 201))
	call("POST", "/auth/register", strings.ToLower(reg), "", 409)
	for _, bad := range []string{
		strings.Replace(reg, `"grade_level":8`, `"grade_level":10`, 1),
		strings.Replace(reg, "rahasia123", "1234567", 1),
		strings.Replace(reg, "rahasia123", strings.Repeat("a", 73), 1),
		strings.Replace(reg, `"guardian_consent":true`, `"guardian_consent":false`, 1),
	} {
		call("POST", "/auth/register", bad, "", 422)
	}

	call("GET", "/auth/me", "", student, 200)
	call("GET", "/auth/me", "", "", 401)
	call("GET", "/admin/ping", "", "", 401)
	call("GET", "/admin/ping", "", student, 403)
	call("POST", "/auth/login", `{"email":"budi@mail.com","password":"rahasia123","portal":"admin"}`, "", 403)
	call("POST", "/auth/logout", "", student, 204)
	call("GET", "/auth/me", "", student, 401)

	if err := svc.CreateAdmin(ctx, "Admin", "admin@contoh.id", "RahasiaKuat123"); err != nil {
		t.Fatal(err)
	}
	if err := svc.CreateAdmin(ctx, "Admin", "admin@contoh.id", "RahasiaKuat123"); err == nil {
		t.Fatal("email admin duplikat harus ditolak")
	}
	const adminLogin = `{"email":"admin@contoh.id","password":"RahasiaKuat123","portal":"admin"}`
	admin := session(call("POST", "/auth/login", adminLogin, "", 200))
	call("GET", "/admin/ping", "", admin, 200)
	if err := svc.ResetAdminPassword(ctx, "admin@contoh.id", "SandiBaru456"); err != nil {
		t.Fatal(err)
	}
	call("GET", "/auth/me", "", admin, 401)
	call("POST", "/auth/login", adminLogin, "", 401)
	call("POST", "/auth/login", strings.Replace(adminLogin, "RahasiaKuat123", "SandiBaru456", 1), "", 200)

	// Sesi kedaluwarsa & akun nonaktif.
	login := `{"email":"budi@mail.com","password":"rahasia123"}`
	student = session(call("POST", "/auth/login", login, "", 200))
	if _, err := pool.Exec(ctx, "UPDATE sessions SET expires_at = now() - interval '1 second'"); err != nil {
		t.Fatal(err)
	}
	call("GET", "/auth/me", "", student, 401)
	student = session(call("POST", "/auth/login", login, "", 200))
	if _, err := pool.Exec(ctx, "UPDATE users SET is_active = false WHERE email = 'budi@mail.com'"); err != nil {
		t.Fatal(err)
	}
	call("GET", "/auth/me", "", student, 401)
	call("POST", "/auth/login", login, "", 403)

	// 5 kegagalan per email → 429.
	wrong := `{"email":"tidak@ada.id","password":"salahsalah"}`
	for range 5 {
		call("POST", "/auth/login", wrong, "", 401)
	}
	if call("POST", "/auth/login", wrong, "", 429).Header().Get("Retry-After") == "" {
		t.Fatal("Retry-After kosong")
	}
}

func TestSchemaConstraints(t *testing.T) {
	pool := testutil.NewTestDB(t)
	testutil.TruncateAll(t, pool)
	ctx := context.Background()
	const user = "INSERT INTO users (name, email, password_hash, role, grade_level) VALUES ('Ab', $1, 'x', $2, $3)"
	const chapter = "INSERT INTO chapters (grade_id, title) VALUES ($1, 'Aljabar')"
	const video = "WITH c AS (INSERT INTO chapters (grade_id, title) VALUES ($1, 'Aljabar') RETURNING id) " +
		"INSERT INTO subchapters (chapter_id, title, youtube_video_id) SELECT id, 'Variabel', $2 FROM c"
	cases := []struct {
		name, sql, code string
		args            []any
	}{
		{"admin tanpa kelas", user, "", []any{"a@b.id", "ADMIN", nil}},
		{"email duplikat", user, "23505", []any{"a@b.id", "ADMIN", nil}},
		{"email huruf besar", user, "23514", []any{"A@b.id", "ADMIN", nil}},
		{"role asing", user, "23514", []any{"g@b.id", "GURU", nil}},
		{"siswa tanpa kelas", user, "23514", []any{"s@b.id", "STUDENT", nil}},
		{"kelas asing", chapter, "23503", []any{10}},
		{"video id pendek", video, "23514", []any{7, "abc"}},
		{"video id sah", video, "", []any{7, "dQw4w9WgXcQ"}},
		{"ubah ke kelas 6", "UPDATE users SET grade_level = 6", "23514", nil},
		// now() tetap dalam satu statement, jadi trigger diuji dengan membandingkan created_at.
		{"trigger updated_at", `DO $$ BEGIN
			UPDATE chapters SET title = 'Aljabar 2';
			IF EXISTS (SELECT 1 FROM chapters WHERE updated_at <= created_at) THEN RAISE EXCEPTION 'trigger mati'; END IF;
		END $$`, "", nil},
		{"trigger users", `DO $$ BEGIN
			UPDATE users SET name = 'Cd';
			IF EXISTS (SELECT 1 FROM users WHERE updated_at <= created_at) THEN RAISE EXCEPTION 'trigger mati'; END IF;
		END $$`, "", nil},
		{"cascade sesi", `DO $$ BEGIN
			INSERT INTO sessions (user_id, token_hash, expires_at) SELECT id, '\x01', now() FROM users;
			DELETE FROM users;
			IF EXISTS (SELECT 1 FROM sessions) THEN RAISE EXCEPTION 'sesi tersisa'; END IF;
		END $$`, "", nil},
	}
	for _, tc := range cases {
		_, err := pool.Exec(ctx, tc.sql, tc.args...)
		var pgErr *pgconn.PgError
		got := ""
		if errors.As(err, &pgErr) {
			got = pgErr.Code
		}
		if got != tc.code || (tc.code == "" && err != nil) {
			t.Errorf("%s: kode %q (err %v), ingin %q", tc.name, got, err, tc.code)
		}
	}
}
