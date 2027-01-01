package server

import (
	"strings"
	"testing"
)

type chapter struct {
	ID        string  `json:"id"`
	SortOrder int     `json:"sort_order"`
	Published bool    `json:"is_published"`
	Video     *string `json:"youtube_video_id"`
	TimeLimit int     `json:"practice_time_limit_minutes"`
	Reveal    bool    `json:"reveal_answers"`
	Subs      struct {
		Total     int `json:"total"`
		Published int `json:"published"`
	} `json:"subchapter_counts"`
	Counts struct {
		Total        int            `json:"total"`
		Published    int            `json:"published"`
		ByDifficulty map[string]int `json:"by_difficulty"`
	} `json:"question_counts"`
}

func TestAdminChapters(t *testing.T) {
	a := newAdminApp(t)
	admin, student := a.admin, a.student

	create := func(title string) chapter {
		t.Helper()
		var ch chapter
		a.decode(a.call("POST", "/admin/chapters", `{"grade_id":7,"title":"`+title+`"}`, admin, 201), &ch)
		return ch
	}
	c1, c2, c3 := create("Satu"), create("Dua"), create("Tiga")
	if c1.SortOrder != 1 || c2.SortOrder != 2 || c3.SortOrder != 3 {
		t.Fatalf("create: %+v %+v %+v", c1, c2, c3)
	}
	a.call("POST", "/admin/chapters", `{"grade_id":10,"title":"xyz"}`, admin, 422)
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
	var ch chapter
	a.decode(a.call("PATCH", path+"/publish", `{"is_published":true}`, admin, 200), &ch)
	if !ch.Published {
		t.Fatalf("publish: %+v", ch)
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
	a.decode(a.call("PUT", path, `{"grade_id":8,"title":"Satu"}`, admin, 200), &ch)
	if ch.SortOrder != 1 {
		t.Fatalf("pindah kelas: %+v", ch)
	}
	a.call("GET", "/admin/chapters/abc", "", admin, 404)
	a.call("GET", "/admin/chapters/00000000-0000-0000-0000-000000000001", "", admin, 404)
	a.call("GET", "/admin/chapters", "", student, 403)
	a.call("POST", "/admin/chapters", `{"grade_id":7,"title":"Satu"}`, student, 403)
	a.call("DELETE", path, "", "", 401)
}
