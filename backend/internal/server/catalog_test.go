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
	chapter := func(title string, order int, published, archived bool) string {
		return insert(`INSERT INTO chapters (grade_id, title, sort_order, summary_md, is_published, archived_at)
			VALUES (7, $1, $2, 'ringkasan', $3, CASE WHEN $4 THEN now() END)`, title, order, published, archived)
	}
	second := chapter("Kedua", 2, true, false)
	first := chapter("Pertama", 1, true, false)
	draft := chapter("Draf", 3, false, false)
	archived := chapter("Arsip", 4, false, true)
	for _, q := range []struct {
		difficulty string
		published  bool
	}{{"EASY", true}, {"EASY", true}, {"HOTS", true}, {"MEDIUM", false}} {
		insert(`INSERT INTO questions (chapter_id, difficulty, question_md, is_published) VALUES ($1, $2, 'rahasia', $3)`,
			first, q.difficulty, q.published)
	}

	var grades []struct {
		ID    int `json:"id"`
		Count int `json:"chapter_count"`
	}
	a.decode(a.call("GET", "/grades", "", a.student, 200), &grades)
	if len(grades) != 3 || grades[0].ID != 7 || grades[0].Count != 2 || grades[1].Count != 0 {
		t.Fatalf("grades: %+v", grades)
	}

	body := a.call("GET", "/grades/7/chapters", "", a.student, 200).Body.String()
	if !strings.Contains(body, `"question_counts":{"EASY":2,"MEDIUM":0,"HOTS":1,"total":3}`) ||
		strings.Index(body, first) > strings.Index(body, second) ||
		strings.Contains(body, draft) || strings.Contains(body, archived) || strings.Contains(body, "rahasia") {
		t.Fatal(body)
	}

	type link struct {
		ID string `json:"id"`
	}
	var detail struct {
		GradeName string `json:"grade_name"`
		Prev      *link  `json:"prev_chapter"`
		Next      *link  `json:"next_chapter"`
	}
	a.decode(a.call("GET", "/chapters/"+first, "", a.admin, 200), &detail)
	if detail.GradeName == "" || detail.Prev != nil || detail.Next == nil || detail.Next.ID != second {
		t.Fatalf("detail pertama: %+v", detail)
	}
	a.decode(a.call("GET", "/chapters/"+second, "", a.student, 200), &detail)
	if detail.Prev == nil || detail.Prev.ID != first || detail.Next != nil {
		t.Fatalf("detail kedua: %+v", detail)
	}

	for _, path := range []string{"/chapters/" + draft, "/chapters/" + archived, "/chapters/abc", "/grades/10/chapters", "/grades/x/chapters"} {
		a.call("GET", path, "", a.student, 404)
	}
	for _, path := range []string{"/grades", "/grades/7/chapters", "/chapters/" + first} {
		a.call("GET", path, "", "", 401)
	}
}
