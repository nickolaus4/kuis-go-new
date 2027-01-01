package server

import (
	"context"
	"testing"
)

func TestAdminSubchapters(t *testing.T) {
	a := newAdminApp(t)
	var parent chapter
	a.decode(a.call("POST", "/admin/chapters", `{"grade_id":7,"title":"Bab"}`, a.admin, 201), &parent)
	body := func(title, extra string) string {
		return `{"chapter_id":"` + parent.ID + `","title":"` + title + `"` + extra + `}`
	}
	create := func(title, extra string) chapter {
		t.Helper()
		var s chapter
		a.decode(a.call("POST", "/admin/subchapters", body(title, extra), a.admin, 201), &s)
		return s
	}
	s1 := create("Satu", `,"youtube_input":"https://youtu.be/dQw4w9WgXcQ?si=abc"`)
	s2 := create("Dua", `,"practice_time_limit_minutes":0,"reveal_answers":false`)
	if s1.Video == nil || *s1.Video != "dQw4w9WgXcQ" || s1.SortOrder != 1 || s2.SortOrder != 2 ||
		s2.TimeLimit != 0 || s2.Reveal || !s1.Reveal {
		t.Fatalf("create: %+v %+v", s1, s2)
	}
	contains(t, a.call("POST", "/admin/subchapters", body("Bab", `,"youtube_input":"https://vimeo.com/1"`), a.admin, 422).Body.String(), `"youtube_input"`)
	a.call("POST", "/admin/subchapters", body("Bab", `,"practice_time_limit_minutes":181`), a.admin, 422)
	a.call("POST", "/admin/subchapters", `{"title":"Tanpa bab"}`, a.admin, 422)

	// Pengaturan yang tidak dikirim memakai nilai lama.
	path := "/admin/subchapters/" + s2.ID
	var s chapter
	a.decode(a.call("PUT", path, body("Dua", ""), a.admin, 200), &s)
	if s.TimeLimit != 0 || s.Reveal {
		t.Fatalf("update: %+v", s)
	}

	contains(t, a.call("PATCH", path+"/publish", `{"is_published":true}`, a.admin, 422).Body.String(), "PUBLISH_REQUIREMENTS_NOT_MET")
	a.call("PUT", path, body("Dua", `,"summary_md":"Ringkasan yang cukup panjang."`), a.admin, 200)
	a.call("PATCH", path+"/publish", `{"is_published":true}`, a.admin, 200)
	// Subbab terbit tidak boleh diubah hingga melanggar syarat.
	a.call("PUT", path, body("Dua", ""), a.admin, 422)

	reorder := func(ids string, want int) {
		t.Helper()
		a.call("PUT", "/admin/subchapters/reorder", `{"chapter_id":"`+parent.ID+`","subchapter_ids":[`+ids+`]}`, a.admin, want)
	}
	reorder(`"`+s2.ID+`","`+s1.ID+`"`, 204)
	reorder(`"`+s1.ID+`"`, 422)
	var items []chapter
	a.decode(a.call("GET", "/admin/subchapters?chapter_id="+parent.ID, "", a.admin, 200), &items)
	if len(items) != 2 || items[0].ID != s2.ID {
		t.Fatalf("urutan: %+v", items)
	}

	if _, err := a.pool.Exec(context.Background(), `INSERT INTO questions (subchapter_id, difficulty, question_md, is_published)
		VALUES ($1,'EASY','a',true), ($1,'HOTS','b',false)`, s1.ID); err != nil {
		t.Fatal(err)
	}
	a.decode(a.call("GET", "/admin/subchapters/"+s1.ID, "", a.admin, 200), &s)
	if s.Counts.Total != 2 || s.Counts.Published != 1 || s.Counts.ByDifficulty["EASY"] != 1 || s.Counts.ByDifficulty["HOTS"] != 0 {
		t.Fatalf("hitungan: %+v", s.Counts)
	}
	a.decode(a.call("GET", "/admin/chapters/"+parent.ID, "", a.admin, 200), &s)
	if s.Subs.Total != 2 || s.Subs.Published != 1 {
		t.Fatalf("hitungan subbab: %+v", s.Subs)
	}

	a.call("DELETE", path, "", a.admin, 204)
	a.decode(a.call("POST", path+"/restore", "", a.admin, 200), &s)
	if s.Published || s.SortOrder <= 1 {
		t.Fatalf("restore: %+v", s)
	}
	a.call("DELETE", "/admin/chapters/"+parent.ID, "", a.admin, 204)
	a.call("POST", "/admin/subchapters", body("Baru", ""), a.admin, 422)
	a.call("GET", "/admin/subchapters", "", a.student, 403)
	a.call("POST", "/admin/subchapters", body("Baru", ""), a.student, 403)
}
