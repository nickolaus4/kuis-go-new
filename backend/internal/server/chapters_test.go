package server

import (
	"context"
	"strings"
	"testing"
)

type chapter struct {
	ID        string  `json:"id"`
	SortOrder int     `json:"sort_order"`
	Published bool    `json:"is_published"`
	Video     *string `json:"youtube_video_id"`
	Counts    struct {
		Total        int            `json:"total"`
		Published    int            `json:"published"`
		ByDifficulty map[string]int `json:"by_difficulty"`
	} `json:"question_counts"`
}

func TestAdminChapters(t *testing.T) {
	a := newAdminApp(t)
	admin, student := a.admin, a.student

	create := func(title, extra string) chapter {
		t.Helper()
		var ch chapter
		a.decode(a.call("POST", "/admin/chapters", `{"grade_id":7,"title":"`+title+`","summary_md":""`+extra+`}`, admin, 201), &ch)
		return ch
	}
	c1 := create("Satu", `,"youtube_input":"https://youtu.be/dQw4w9WgXcQ?si=abc"`)
	c2, c3 := create("Dua", ""), create("Tiga", "")
	if c1.Video == nil || *c1.Video != "dQw4w9WgXcQ" || c1.SortOrder != 1 || c2.SortOrder != 2 || c3.SortOrder != 3 {
		t.Fatalf("create: %+v %+v %+v", c1, c2, c3)
	}
	bad := a.call("POST", "/admin/chapters", `{"grade_id":7,"title":"Bab","youtube_input":"https://vimeo.com/1"}`, admin, 422)
	if !strings.Contains(bad.Body.String(), `"youtube_input"`) {
		t.Fatal(bad.Body)
	}
	a.call("POST", "/admin/chapters", `{"grade_id":10,"title":"x"}`, admin, 422)
	a.call("GET", "/admin/chapters?status=apa", "", admin, 422)

	list := func(query string) string {
		t.Helper()
		var items []chapter
		a.decode(a.call("GET", "/admin/chapters"+query, "", admin, 200), &items)
		var ids []string
		for _, it := range items {
			ids = append(ids, it.ID)
		}
		return strings.Join(ids, ",")
	}
	order := `"` + c3.ID + `","` + c1.ID + `","` + c2.ID + `"`
	a.call("PUT", "/admin/chapters/reorder", `{"grade_id":7,"chapter_ids":[`+order+`]}`, admin, 204)
	if got := list("?grade_id=7"); got != c3.ID+","+c1.ID+","+c2.ID {
		t.Fatalf("urutan = %s", got)
	}
	a.call("PUT", "/admin/chapters/reorder", `{"grade_id":7,"chapter_ids":["`+c1.ID+`"]}`, admin, 422)
	a.call("PUT", "/admin/chapters/reorder", `{"grade_id":7,"chapter_ids":[`+order+`,"`+c1.ID+`"]}`, admin, 422)
	if got := list("?q=%25"); got != "" {
		t.Fatalf("%% harus literal: %v", got)
	}

	path := "/admin/chapters/" + c1.ID
	res := a.call("PATCH", path+"/publish", `{"is_published":true}`, admin, 422)
	if !strings.Contains(res.Body.String(), "PUBLISH_REQUIREMENTS_NOT_MET") {
		t.Fatal(res.Body)
	}
	const full = `{"grade_id":7,"title":"Satu","summary_md":"Ringkasan yang cukup panjang."}`
	a.call("PUT", path, full, admin, 200)
	var ch chapter
	a.decode(a.call("PATCH", path+"/publish", `{"is_published":true}`, admin, 200), &ch)
	if !ch.Published || ch.Video != nil {
		t.Fatalf("publish: %+v", ch)
	}
	// Bab terbit tidak boleh diubah hingga melanggar syarat.
	a.call("PUT", path, `{"grade_id":7,"title":"Satu","summary_md":""}`, admin, 422)

	if _, err := a.pool.Exec(context.Background(), `INSERT INTO questions (chapter_id, difficulty, question_md, is_published)
		VALUES ($1,'EASY','a',true), ($1,'HOTS','b',false)`, c1.ID); err != nil {
		t.Fatal(err)
	}
	a.decode(a.call("GET", path, "", admin, 200), &ch)
	if ch.Counts.Total != 2 || ch.Counts.Published != 1 || ch.Counts.ByDifficulty["EASY"] != 1 || ch.Counts.ByDifficulty["HOTS"] != 0 {
		t.Fatalf("hitungan: %+v", ch.Counts)
	}

	a.call("DELETE", path, "", admin, 204)
	a.call("DELETE", path, "", admin, 204)
	if strings.Contains(list(""), c1.ID) || list("?status=archived") != c1.ID {
		t.Fatal("arsip salah")
	}
	a.call("PATCH", path+"/publish", `{"is_published":true}`, admin, 404)
	a.decode(a.call("POST", path+"/restore", "", admin, 200), &ch)
	if ch.Published || !strings.HasSuffix(list("?grade_id=7"), c1.ID) {
		t.Fatalf("restore: %+v", ch)
	}
	// Pindah kelas → urutan akhir kelas baru.
	a.decode(a.call("PUT", path, strings.Replace(full, `"grade_id":7`, `"grade_id":8`, 1), admin, 200), &ch)
	if ch.SortOrder != 1 {
		t.Fatalf("pindah kelas: %+v", ch)
	}
	a.call("GET", "/admin/chapters/abc", "", admin, 404)
	a.call("GET", "/admin/chapters/00000000-0000-0000-0000-000000000001", "", admin, 404)
	a.call("GET", "/admin/chapters", "", student, 403)
	a.call("POST", "/admin/chapters", full, student, 403)
	a.call("DELETE", path, "", "", 401)
}
