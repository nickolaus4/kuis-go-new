package httpx

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

type errResp struct {
	Error struct {
		Code    string       `json:"code"`
		Message string       `json:"message"`
		Details []FieldError `json:"details"`
	} `json:"error"`
	RequestID string `json:"request_id"`
}

type signupReq struct {
	Name  string `json:"name" binding:"required,min=2,max=100"`
	Email string `json:"email" binding:"required,email"`
	Grade int    `json:"grade_level" binding:"required,oneof=7 8 9"`
}

// newTestEngine membangun engine dengan route khusus test (tidak ada di binary produksi).
func newTestEngine(t *testing.T, logBuf *bytes.Buffer) *gin.Engine {
	t.Helper()
	log := slog.New(slog.NewTextHandler(logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	r, err := NewEngine(EngineOptions{Logger: log, AllowedOrigins: []string{"http://localhost:3000"}})
	if err != nil {
		t.Fatal(err)
	}
	r.GET("/t/not-found", H(func(c *gin.Context) error { return NotFound() }))
	r.GET("/t/panic", func(c *gin.Context) { panic("boom") })
	r.GET("/t/leak", H(func(c *gin.Context) error { return errors.New("db password=xyz") }))
	r.GET("/t/ok", func(c *gin.Context) { OK(c, http.StatusOK, gin.H{"x": 1}) })
	r.POST("/t/signup", H(func(c *gin.Context) error {
		var req signupReq
		if err := BindJSON(c, &req); err != nil {
			return err
		}
		OK(c, http.StatusCreated, req)
		return nil
	}))
	return r
}

func do(r http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func decodeErr(t *testing.T, w *httptest.ResponseRecorder) errResp {
	t.Helper()
	var e errResp
	if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil {
		t.Fatalf("body bukan JSON error envelope: %q (%v)", w.Body.String(), err)
	}
	return e
}

func TestNotFoundEnvelopeAndRequestID(t *testing.T) {
	var logs bytes.Buffer
	w := do(newTestEngine(t, &logs), http.MethodGet, "/t/not-found", "", nil)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
	e := decodeErr(t, w)
	if e.Error.Code != CodeNotFound {
		t.Fatalf("code = %q", e.Error.Code)
	}
	if e.RequestID == "" || w.Header().Get("X-Request-ID") != e.RequestID {
		t.Fatalf("request_id body %q != header %q", e.RequestID, w.Header().Get("X-Request-ID"))
	}
}

func TestIncomingRequestIDIsReusedOnlyWhenSafe(t *testing.T) {
	var logs bytes.Buffer
	r := newTestEngine(t, &logs)
	w := do(r, http.MethodGet, "/t/ok", "", map[string]string{"X-Request-ID": "abc12345-req"})
	if got := w.Header().Get("X-Request-ID"); got != "abc12345-req" {
		t.Fatalf("X-Request-ID = %q", got)
	}
	w = do(r, http.MethodGet, "/t/ok", "", map[string]string{"X-Request-ID": "<script>"})
	if got := w.Header().Get("X-Request-ID"); got == "<script>" || got == "" {
		t.Fatalf("request id tidak aman diterima: %q", got)
	}
}

func TestPanicReturns500AndLogsStack(t *testing.T) {
	var logs bytes.Buffer
	w := do(newTestEngine(t, &logs), http.MethodGet, "/t/panic", "", nil)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}
	if e := decodeErr(t, w); e.Error.Code != CodeInternal {
		t.Fatalf("code = %q", e.Error.Code)
	}
	if !strings.Contains(logs.String(), "panic_recovered") || !strings.Contains(logs.String(), "goroutine") {
		t.Fatalf("log tidak memuat stack trace: %s", logs.String())
	}
}

func TestInternalErrorDoesNotLeakDetails(t *testing.T) {
	var logs bytes.Buffer
	w := do(newTestEngine(t, &logs), http.MethodGet, "/t/leak", "", nil)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d", w.Code)
	}
	if strings.Contains(w.Body.String(), "password=xyz") {
		t.Fatalf("detail internal bocor ke klien: %s", w.Body.String())
	}
	if !strings.Contains(logs.String(), "password=xyz") {
		t.Fatalf("detail internal seharusnya tercatat di log")
	}
}

func TestBindJSONErrors(t *testing.T) {
	var logs bytes.Buffer
	r := newTestEngine(t, &logs)
	cases := []struct {
		name, body string
		status     int
		code       string
	}{
		{"malformed", `{"name":`, http.StatusBadRequest, CodeBadRequest},
		{"empty", ``, http.StatusBadRequest, CodeBadRequest},
		{"unknown field", `{"name":"Budi","email":"b@x.id","grade_level":7,"role":"ADMIN"}`, http.StatusBadRequest, CodeBadRequest},
		{"wrong type", `{"name":"Budi","email":"b@x.id","grade_level":"tujuh"}`, http.StatusBadRequest, CodeBadRequest},
		{"trailing data", `{"name":"Budi","email":"b@x.id","grade_level":7}{}`, http.StatusBadRequest, CodeBadRequest},
		{"validation", `{"name":"B","email":"bukan-email","grade_level":10}`, http.StatusUnprocessableEntity, CodeValidation},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := do(r, http.MethodPost, "/t/signup", tc.body, nil)
			if w.Code != tc.status {
				t.Fatalf("status = %d, ingin %d, body %s", w.Code, tc.status, w.Body.String())
			}
			if e := decodeErr(t, w); e.Error.Code != tc.code {
				t.Fatalf("code = %q, ingin %q", e.Error.Code, tc.code)
			}
		})
	}
}

func TestValidationDetailsUseJSONNamesAndIndonesianMessages(t *testing.T) {
	var logs bytes.Buffer
	w := do(newTestEngine(t, &logs), http.MethodPost, "/t/signup", `{"name":"","email":"x","grade_level":10}`, nil)
	e := decodeErr(t, w)
	got := map[string]string{}
	for _, d := range e.Error.Details {
		got[d.Field] = d.Message
	}
	want := map[string]string{
		"name":        "wajib diisi",
		"email":       "format email tidak valid",
		"grade_level": "nilai tidak valid (pilihan: 7, 8, 9)",
	}
	for f, msg := range want {
		if got[f] != msg {
			t.Errorf("details[%s] = %q, ingin %q (semua: %v)", f, got[f], msg, got)
		}
	}
}

func TestBodyTooLarge(t *testing.T) {
	var logs bytes.Buffer
	big := `{"name":"` + strings.Repeat("a", int(MaxJSONBodyBytes)+512*1024) + `"}`
	w := do(newTestEngine(t, &logs), http.MethodPost, "/t/signup", big, nil)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d", w.Code)
	}
	if e := decodeErr(t, w); e.Error.Code != CodePayloadTooLarge {
		t.Fatalf("code = %q", e.Error.Code)
	}
}

func TestValidBodyAccepted(t *testing.T) {
	var logs bytes.Buffer
	w := do(newTestEngine(t, &logs), http.MethodPost, "/t/signup", `{"name":"Budi","email":"budi@contoh.id","grade_level":8}`, nil)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d body %s", w.Code, w.Body.String())
	}
	var got struct {
		Data signupReq `json:"data"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Data.Grade != 8 {
		t.Fatalf("respons data salah: %s", w.Body.String())
	}
}

func TestOriginCheck(t *testing.T) {
	var logs bytes.Buffer
	r := newTestEngine(t, &logs)
	body := `{"name":"Budi","email":"budi@contoh.id","grade_level":8}`

	w := do(r, http.MethodPost, "/t/signup", body, map[string]string{"Origin": "https://evil.example"})
	if w.Code != http.StatusForbidden || decodeErr(t, w).Error.Code != CodeForbiddenOrigin {
		t.Fatalf("origin asing harus 403 FORBIDDEN_ORIGIN, dapat %d %s", w.Code, w.Body.String())
	}
	if w := do(r, http.MethodPost, "/t/signup", body, map[string]string{"Origin": "http://localhost:3000"}); w.Code != http.StatusCreated {
		t.Fatalf("origin diizinkan harus lolos, dapat %d", w.Code)
	}
	if w := do(r, http.MethodPost, "/t/signup", body, nil); w.Code != http.StatusCreated {
		t.Fatalf("tanpa Origin harus lolos, dapat %d", w.Code)
	}
	if w := do(r, http.MethodGet, "/t/ok", "", map[string]string{"Origin": "https://evil.example"}); w.Code != http.StatusOK {
		t.Fatalf("GET dengan origin asing harus lolos, dapat %d", w.Code)
	}
}

func TestUnknownRouteAndMethodAreJSON(t *testing.T) {
	var logs bytes.Buffer
	r := newTestEngine(t, &logs)
	w := do(r, http.MethodGet, "/tidak-ada", "", nil)
	if w.Code != http.StatusNotFound || decodeErr(t, w).Error.Code != CodeNotFound {
		t.Fatalf("404 harus JSON, dapat %d %s", w.Code, w.Body.String())
	}
	w = do(r, http.MethodDelete, "/t/ok", "", nil)
	if w.Code != http.StatusMethodNotAllowed || decodeErr(t, w).Error.Code != CodeMethodNotAllowed {
		t.Fatalf("405 harus JSON, dapat %d %s", w.Code, w.Body.String())
	}
}

func TestSecurityHeadersAndAccessLog(t *testing.T) {
	var logs bytes.Buffer
	w := do(newTestEngine(t, &logs), http.MethodPost, "/t/signup", `{"name":"Rahasia","email":"budi@contoh.id","grade_level":8}`, nil)
	for h, v := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"Referrer-Policy":        "strict-origin-when-cross-origin",
		"X-Frame-Options":        "DENY",
	} {
		if got := w.Header().Get(h); got != v {
			t.Errorf("%s = %q, ingin %q", h, got, v)
		}
	}
	out := logs.String()
	for _, s := range []string{"http_request", "request_id=", "status=201", "latency_ms="} {
		if !strings.Contains(out, s) {
			t.Errorf("access log tidak memuat %q: %s", s, out)
		}
	}
	if strings.Contains(out, "Rahasia") {
		t.Errorf("access log tidak boleh memuat isi body: %s", out)
	}
}

// countingReader menghitung berapa byte yang benar-benar dibaca server.
type countingReader struct {
	remaining int
	read      int
}

func (r *countingReader) Read(p []byte) (int, error) {
	if r.remaining == 0 {
		return 0, io.EOF
	}
	n := min(len(p), r.remaining)
	r.remaining -= n
	r.read += n
	return n, nil
}

func TestDrainBodyConsumesUnreadBodyWithinLimit(t *testing.T) {
	var logs bytes.Buffer
	r := newTestEngine(t, &logs) // DrainLimit default 6 MiB

	body := &countingReader{remaining: 4 << 20}
	req := httptest.NewRequest(http.MethodPost, "/route-tidak-ada", body)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d", w.Code)
	}
	if body.read != 4<<20 {
		t.Fatalf("body yang dibuang = %d byte, ingin seluruh 4 MiB", body.read)
	}

	huge := &countingReader{remaining: 20 << 20}
	r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/route-tidak-ada", huge))
	if huge.read > int(DefaultDrainLimit) {
		t.Fatalf("drain harus dibatasi %d byte, terbaca %d", DefaultDrainLimit, huge.read)
	}
}
