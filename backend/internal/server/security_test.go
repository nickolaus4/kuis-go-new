package server

import (
	"fmt"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	"mathsmp/backend/internal/seed"
)

func TestSecurityRegression(t *testing.T) {
	a := newPracticeApp(t)
	sub := a.sub.ID().String()
	chapter := seed.Chapters()[0].ID().String()
	at := a.start("MIXED", 10)
	question := at.Questions[0].ID

	register := a.call("POST", "/auth/register",
		`{"name":"Sari","email":"sari@mail.com","password":"rahasia456","grade_level":7,"guardian_consent":true}`, "", 201)
	cookie := func(w *httptest.ResponseRecorder) string {
		c := w.Result().Cookies()[0]
		return c.Name + "=" + c.Value
	}
	other := cookie(register)

	// IDOR: attempt milik siswa lain.
	path := "/attempts/" + at.ID
	a.call("GET", path, "", other, 404)
	a.call("PUT", path+"/answers/"+question, `{"selected_option_id":null}`, other, 404)
	a.call("POST", path+"/submit", "", other, 404)
	a.call("GET", path+"/review", "", other, 404)

	// Semua endpoint admin ber-ID ditolak untuk siswa.
	id := uuid.NewString()
	for _, route := range []string{
		"GET /admin/students/%s", "PATCH /admin/students/%s", "POST /admin/students/%s/reset-password",
		"POST /admin/students/%s/premium", "DELETE /admin/students/%s/premium/%s",
		"GET /admin/chapters/%s", "PUT /admin/chapters/%s", "DELETE /admin/chapters/%s",
		"PATCH /admin/chapters/%s/publish", "POST /admin/chapters/%s/restore",
		"GET /admin/subchapters/%s", "PUT /admin/subchapters/%s", "DELETE /admin/subchapters/%s",
		"PATCH /admin/subchapters/%s/publish", "POST /admin/subchapters/%s/restore",
		"GET /admin/questions/%s", "PUT /admin/questions/%s", "DELETE /admin/questions/%s",
		"PATCH /admin/questions/%s/publish", "POST /admin/questions/%s/restore",
	} {
		method, p, _ := strings.Cut(strings.ReplaceAll(route, "%s", id), " ")
		a.call(method, p, "{}", other, 403)
	}

	// Kunci tidak bocor di GET siswa selain /review (sebelum dan sesudah submit).
	scan := func() {
		for _, p := range []string{
			"/auth/me", "/grades", "/grades/7/chapters", "/chapters/" + chapter, "/subchapters/" + sub, path,
			"/me/attempts", "/me/attempts/active?subchapter_id=" + sub, "/me/progress",
		} {
			body := a.call("GET", p, "", a.student, 200).Body.String()
			if strings.Contains(body, "is_correct") || strings.Contains(body, "explanation") {
				t.Fatalf("kunci bocor di %s: %s", p, body)
			}
		}
	}
	scan()
	a.call("POST", path+"/submit", "", a.student, 200)
	scan()
	// Mode sembunyi: review juga tidak boleh memuat kunci.
	if body := a.call("GET", path+"/review", "", a.student, 200).Body.String(); strings.Contains(body, "is_correct") || strings.Contains(body, "explanation") {
		t.Fatal("kunci bocor di review: " + body)
	}

	// Log bersih dari password, token sesi, dan password sementara.
	var me struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	}
	a.decode(a.call("GET", "/auth/me", "", other, 200), &me)
	a.call("POST", "/auth/login", `{"email":"sari@mail.com","password":"salah-rahasia"}`, "", 401)
	var reset struct {
		Password string `json:"temporary_password"`
	}
	a.decode(a.call("POST", "/admin/students/"+me.User.ID+"/reset-password", "", a.admin, 200), &reset)
	login := a.call("POST", "/auth/login",
		fmt.Sprintf(`{"email":"sari@mail.com","password":%q}`, reset.Password), "", 200)

	logs := a.logs.String()
	if logs == "" || reset.Password == "" {
		t.Fatal("log atau password sementara kosong")
	}
	secrets := []string{"rahasia123", "rahasia456", "salah-rahasia", "RahasiaKuat123", reset.Password}
	for _, c := range []string{a.admin, a.student, other, cookie(login)} {
		_, token, _ := strings.Cut(c, "=")
		secrets = append(secrets, token)
	}
	for _, s := range secrets {
		if strings.Contains(logs, s) {
			t.Fatalf("log memuat rahasia %q", s)
		}
	}
}
