package server

import (
	"fmt"
	"strings"
	"testing"
)

func TestAdminStudents(t *testing.T) {
	a := newPracticeApp(t)
	var list []struct {
		ID    string `json:"id"`
		Email string `json:"email"`
	}
	a.decode(a.call("GET", "/admin/students?q=budi&grade=7&status=active", "", a.admin, 200), &list)
	if len(list) != 1 {
		t.Fatalf("siswa: %+v", list)
	}
	id := list[0].ID
	contains(t, a.call("GET", "/admin/students?page_size=1&page=2", "", a.admin, 200).Body.String(), `"total":3`)
	contains(t, a.call("GET", "/admin/students?page=99", "", a.admin, 200).Body.String(), `"total":3`)
	a.call("GET", "/admin/students?grade=6", "", a.admin, 422)
	a.call("GET", "/admin/students?q=%25", "", a.admin, 200)
	a.call("GET", "/admin/students", "", a.student, 403)
	a.call("GET", "/admin/stats", "", a.student, 403)

	// Lima jawaban salah pada soal yang sama memunculkannya di daftar tersulit.
	for range 5 {
		at := a.start("MIXED", 10, false)
		for _, q := range at.Questions {
			a.answer(at.ID, q.ID, `"`+a.option(q.ID, false)+`"`, 200)
		}
		a.call("POST", "/attempts/"+at.ID+"/submit", "", a.student, 200)
	}
	var students int
	if err := a.pool.QueryRow(t.Context(), `SELECT count(*) FROM users WHERE role='STUDENT'`).Scan(&students); err != nil {
		t.Fatal(err)
	}
	contains(t, a.call("GET", "/admin/stats", "", a.admin, 200).Body.String(),
		fmt.Sprintf(`"students_total":%d`, students), fmt.Sprintf(`"students_active_7d":%d`, students), `"attempts_7d":5`, `"correct_rate":0`, `"by_grade"`)
	var published, draft, chapters, chapterDrafts, subs, subDrafts int
	if err := a.pool.QueryRow(t.Context(), `SELECT
(SELECT count(*) FROM questions WHERE archived_at IS NULL AND is_published),
(SELECT count(*) FROM questions WHERE archived_at IS NULL AND NOT is_published),
(SELECT count(*) FROM chapters WHERE archived_at IS NULL AND is_published),
(SELECT count(*) FROM chapters WHERE archived_at IS NULL AND NOT is_published),
(SELECT count(*) FROM subchapters WHERE archived_at IS NULL AND is_published),
(SELECT count(*) FROM subchapters WHERE archived_at IS NULL AND NOT is_published)`).Scan(&published, &draft, &chapters, &chapterDrafts, &subs, &subDrafts); err != nil {
		t.Fatal(err)
	}
	contains(t, a.call("GET", "/admin/stats", "", a.admin, 200).Body.String(),
		fmt.Sprintf(`"chapters":{"draft":%d,"published":%d}`, chapterDrafts, chapters),
		fmt.Sprintf(`"subchapters":{"draft":%d,"published":%d}`, subDrafts, subs),
		fmt.Sprintf(`"draft":%d,"published":%d}`, draft, published))
	for grade := 7; grade <= 9; grade++ {
		var n int
		if err := a.pool.QueryRow(t.Context(), `SELECT count(*) FROM questions q JOIN subchapters s ON s.id=q.subchapter_id JOIN chapters c ON c.id=s.chapter_id WHERE q.archived_at IS NULL AND c.grade_id=$1`, grade).Scan(&n); err != nil {
			t.Fatal(err)
		}
		contains(t, a.call("GET", "/admin/stats", "", a.admin, 200).Body.String(), fmt.Sprintf(`"%d":%d`, grade, n))
	}
	contains(t, a.call("GET", "/admin/students/"+id, "", a.admin, 200).Body.String(),
		`"attempts_count":5`, `"progress":[{`, `"attempts":[{`)

	var admins string
	if err := a.pool.QueryRow(t.Context(), `SELECT id::text FROM users WHERE role='ADMIN'`).Scan(&admins); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/admin/students/" + admins, "/admin/students/abc"} {
		a.call("GET", path, "", a.admin, 404)
		a.call("PATCH", path, `{"is_active":false}`, a.admin, 404)
		a.call("POST", path+"/reset-password", "", a.admin, 404)
	}
	a.call("PATCH", "/admin/students/"+id, `{"grade_level":5}`, a.admin, 422)
	contains(t, a.call("PATCH", "/admin/students/"+id, `{"grade_level":8}`, a.admin, 200).Body.String(), `"grade_level":8`)

	login := func(password string, want int) string {
		w := a.call("POST", "/auth/login", fmt.Sprintf(`{"email":"budi@mail.com","password":%q}`, password), "", want)
		if want != 200 {
			return w.Body.String()
		}
		c := w.Result().Cookies()[0]
		return c.Name + "=" + c.Value
	}
	a.call("PATCH", "/admin/students/"+id, `{"is_active":false}`, a.admin, 200)
	a.call("GET", "/auth/me", "", a.student, 401)
	contains(t, login("rahasia123", 403), "ACCOUNT_DISABLED")
	a.call("PATCH", "/admin/students/"+id, `{"is_active":true}`, a.admin, 200)
	session := login("rahasia123", 200)

	var reset struct {
		Password string `json:"temporary_password"`
	}
	a.decode(a.call("POST", "/admin/students/"+id+"/reset-password", "", a.admin, 200), &reset)
	if len(reset.Password) != 12 || strings.ContainsAny(reset.Password, "0O1lI") {
		t.Fatal("password sementara tidak sesuai")
	}
	a.call("GET", "/auth/me", "", session, 401)
	login("rahasia123", 401)
	first, second := login(reset.Password, 200), login(reset.Password, 200)
	if strings.Contains(a.logs.String(), reset.Password) || !strings.Contains(a.logs.String(), "reset-password") {
		t.Fatal("log memuat password sementara atau kosong")
	}

	contains(t, a.call("PATCH", "/me", `{"name":" Budi S ","grade_level":9}`, first, 200).Body.String(), `"name":"Budi S"`, `"grade_level":9`)
	a.call("PATCH", "/me", `{"name":"x"}`, first, 422)
	a.call("PATCH", "/me", `{"role":"ADMIN"}`, first, 400)
	a.call("PATCH", "/me", `{"grade_level":7}`, a.admin, 422)
	a.call("PUT", "/me/password", `{"current_password":"salah-sekali","new_password":"sandibaru123"}`, first, 422)
	a.call("PUT", "/me/password", fmt.Sprintf(`{"current_password":%q,"new_password":"pendek"}`, reset.Password), first, 422)
	a.call("PUT", "/me/password", fmt.Sprintf(`{"current_password":%q,"new_password":"sandibaru123"}`, reset.Password), first, 200)
	a.call("GET", "/auth/me", "", first, 200)
	a.call("GET", "/auth/me", "", second, 401)
	login("sandibaru123", 200)
}
