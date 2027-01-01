package server

import (
	"context"
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	a := newAdminApp(t)
	insert := func(sql string, args ...any) string {
		t.Helper()
		var id string
		if err := a.pool.QueryRow(context.Background(), sql+" RETURNING id::text", args...).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	chapter := func(title string, order int, published bool) string {
		return insert(`INSERT INTO chapters (grade_id, title, sort_order, is_published) VALUES (7, $1, $2, $3)`,
			title, order, published)
	}
	sub := func(chapterID, title string, order int, published, archived bool) string {
		return insert(`INSERT INTO subchapters (chapter_id, title, sort_order, summary_md, is_published, archived_at)
			VALUES ($1, $2, $3, 'ringkasan', $4, CASE WHEN $5 THEN now() END)`, chapterID, title, order, published, archived)
	}
	main := chapter("Utama", 1, true)
	hidden := chapter("Draf", 2, false)
	empty := chapter("Kosong", 3, true)
	second := sub(main, "Kedua", 2, true, false)
	first := sub(main, "Pertama", 1, true, false)
	draft := sub(main, "Draf", 3, false, false)
	archived := sub(main, "Arsip", 4, false, true)
	inHidden := sub(hidden, "Tersembunyi", 1, true, false)
	for _, q := range []struct {
		difficulty string
		published  bool
	}{{"EASY", true}, {"EASY", true}, {"HOTS", true}, {"MEDIUM", false}} {
		insert(`INSERT INTO questions (subchapter_id, difficulty, question_md, is_published) VALUES ($1, $2, 'rahasia', $3)`,
			first, q.difficulty, q.published)
	}

	var grades []struct {
		ID    int `json:"id"`
		Count int `json:"chapter_count"`
	}
	a.decode(a.call("GET", "/grades", "", a.student, 200), &grades)
	if len(grades) != 3 || grades[0].ID != 7 || grades[0].Count != 1 || grades[1].Count != 0 {
		t.Fatalf("grades: %+v", grades)
	}

	list := a.call("GET", "/grades/7/chapters", "", a.student, 200).Body.String()
	contains(t, list, main, `"subchapter_count":2`, `"locked_count":0`)
	if strings.Contains(list, hidden) || strings.Contains(list, empty) {
		t.Fatal(list)
	}

	body := a.call("GET", "/chapters/"+main, "", a.student, 200).Body.String()
	contains(t, body, `"question_counts":{"EASY":2,"MEDIUM":0,"HOTS":1,"total":3}`)
	if strings.Index(body, first) > strings.Index(body, second) ||
		strings.Contains(body, draft) || strings.Contains(body, archived) || strings.Contains(body, "rahasia") {
		t.Fatal(body)
	}

	type link struct {
		ID string `json:"id"`
	}
	type detail struct {
		GradeName string `json:"grade_name"`
		Position  int    `json:"position"`
		Total     int    `json:"total_in_chapter"`
		Prev      *link  `json:"prev_subchapter"`
		Next      *link  `json:"next_subchapter"`
	}
	var d1, d2 detail
	a.decode(a.call("GET", "/subchapters/"+first, "", a.admin, 200), &d1)
	if d1.GradeName == "" || d1.Position != 1 || d1.Total != 2 || d1.Prev != nil || d1.Next == nil || d1.Next.ID != second {
		t.Fatalf("detail pertama: %+v", d1)
	}
	a.decode(a.call("GET", "/subchapters/"+second, "", a.student, 200), &d2)
	if d2.Prev == nil || d2.Prev.ID != first || d2.Next != nil {
		t.Fatalf("detail kedua: %+v", d2)
	}

	for _, path := range []string{
		"/chapters/" + hidden, "/chapters/" + empty, "/chapters/abc", "/grades/10/chapters", "/grades/x/chapters",
		"/subchapters/" + draft, "/subchapters/" + archived, "/subchapters/" + inHidden, "/subchapters/abc",
	} {
		a.call("GET", path, "", a.student, 404)
	}
	for _, path := range []string{"/grades", "/grades/7/chapters", "/chapters/" + main, "/subchapters/" + first} {
		a.call("GET", path, "", "", 401)
	}
}
