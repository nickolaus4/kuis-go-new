package server

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mathsmp/backend/internal/admin"
	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/content"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/media"
	"mathsmp/backend/internal/practice"
	"mathsmp/backend/internal/storage"
	"mathsmp/backend/internal/testutil"
)

type adminApp struct {
	t              *testing.T
	app            http.Handler
	pool           *pgxpool.Pool
	admin, student string // header Cookie
	logs           *bytes.Buffer
}

func (a *adminApp) send(req *http.Request, cookie string, want int) *httptest.ResponseRecorder {
	a.t.Helper()
	if cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
	w := httptest.NewRecorder()
	a.app.ServeHTTP(w, req)
	if w.Code != want {
		a.t.Fatalf("%s %s = %d, ingin %d: %s", req.Method, req.URL, w.Code, want, w.Body)
	}
	return w
}

func (a *adminApp) call(method, path, body, cookie string, want int) *httptest.ResponseRecorder {
	a.t.Helper()
	return a.send(httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body)), cookie, want)
}

func (a *adminApp) decode(w *httptest.ResponseRecorder, dst any) {
	a.t.Helper()
	if err := json.Unmarshal(w.Body.Bytes(), &struct {
		Data any `json:"data"`
	}{dst}); err != nil {
		a.t.Fatal(err)
	}
}

func newAdminApp(t *testing.T) *adminApp {
	t.Helper()
	pool := testutil.NewTestDB(t)
	testutil.TruncateAll(t, pool)
	svc := auth.NewService(pool, time.Hour)
	logs := &bytes.Buffer{}
	h, err := New(Deps{
		Logger:   slog.New(slog.NewTextHandler(logs, nil)),
		Auth:     auth.NewHandler(svc, false, 100),
		Media:    media.NewHandler(sqlcdb.New(pool), storage.NewMemory(), 0),
		Content:  content.NewHandler(pool),
		Practice: practice.NewHandler(pool),
		Admin:    admin.NewHandler(pool),
	})
	if err != nil {
		t.Fatal(err)
	}
	a := &adminApp{t: t, app: h, pool: pool, logs: logs}
	session := func(w *httptest.ResponseRecorder) string {
		c := w.Result().Cookies()[0]
		return c.Name + "=" + c.Value
	}
	if err := svc.CreateAdmin(context.Background(), "Admin", "admin@contoh.id", "RahasiaKuat123"); err != nil {
		t.Fatal(err)
	}
	a.admin = session(a.call("POST", "/auth/login", `{"email":"admin@contoh.id","password":"RahasiaKuat123"}`, "", 200))
	a.student = session(a.call("POST", "/auth/register",
		`{"name":"Budi","email":"budi@mail.com","password":"rahasia123","grade_level":7,"guardian_consent":true}`, "", 201))
	return a
}
