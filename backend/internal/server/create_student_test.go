package server

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestAdminCreateStudent(t *testing.T) {
	a := newAdminApp(t)
	body := func(name, email, grade, extra string) string {
		return `{"name":"` + name + `","email":"` + email + `","grade_level":` + grade + extra + `}`
	}
	const consent = `,"guardian_consent":true`
	login := func(email, password string) {
		a.call("POST", "/auth/login", `{"email":"`+email+`","password":"`+password+`"}`, "", 200)
	}
	var out struct {
		Temporary *string `json:"temporary_password"`
	}

	w := a.call("POST", "/admin/students", body("Sari", "sari@mail.com", "8", consent), a.admin, 201)
	a.decode(w, &out)
	if out.Temporary == nil || len(*out.Temporary) != 12 || strings.ContainsAny(*out.Temporary, "0O1lI") {
		t.Fatalf("sandi sementara: %s", w.Body)
	}
	if w.Header().Get("Cache-Control") != "no-store" || len(w.Result().Cookies()) != 0 {
		t.Fatalf("header: %v", w.Header())
	}
	login("sari@mail.com", *out.Temporary)
	if strings.Contains(a.logs.String(), *out.Temporary) {
		t.Fatal("sandi sementara ada di log")
	}
	var ok bool
	if err := a.pool.QueryRow(t.Context(), `SELECT role='STUDENT' AND guardian_consent_at IS NOT NULL AND grade_level=8
FROM users WHERE email='sari@mail.com'`).Scan(&ok); err != nil || !ok {
		t.Fatal(ok, err)
	}
	contains(t, a.call("GET", "/admin/students?q=sari@mail.com", "", a.admin, 200).Body.String(), `"total":1`)

	w = a.call("POST", "/admin/students", body("Tono", "tono@mail.com", "9", consent+`,"password":"RahasiaKuat1"`), a.admin, 201)
	contains(t, w.Body.String(), `"temporary_password":null`)
	login("tono@mail.com", "RahasiaKuat1")

	contains(t, a.call("POST", "/admin/students", body("Dua", "Budi@Mail.com", "7", consent), a.admin, 409).Body.String(), "EMAIL_TAKEN")
	contains(t, a.call("POST", "/admin/students", body("Ani", "ani@mail.com", "7", `,"guardian_consent":false`), a.admin, 422).Body.String(), `"guardian_consent"`)
	for _, bad := range []string{
		body("Ani", "ani@mail.com", "10", consent),
		body("A", "ani@mail.com", "7", consent),
		body("Ani", "ani@mail.com", "7", consent+`,"password":"1234567"`),
	} {
		a.call("POST", "/admin/students", bad, a.admin, 422)
	}

	valid := body("Ani", "ani@mail.com", "7", consent)
	a.call("POST", "/admin/students", valid, a.student, 403)
	a.call("POST", "/admin/students", valid, "", 401)
	req := httptest.NewRequest("POST", "/api/v1/admin/students", strings.NewReader(valid))
	req.Header.Set("Origin", "https://evil.example")
	contains(t, a.send(req, a.admin, 403).Body.String(), "FORBIDDEN_ORIGIN")
}
