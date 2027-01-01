package server

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

type question struct {
	ID      string `json:"id"`
	Options []struct {
		ID       string `json:"id"`
		Position int    `json:"position"`
		Label    string `json:"label"`
		Correct  bool   `json:"is_correct"`
	} `json:"options"`
}

func TestAdminQuestions(t *testing.T) {
	a := newAdminApp(t)
	var ch chapter
	a.decode(a.call("POST", "/admin/chapters", `{"grade_id":8,"title":"Geometri"}`, a.admin, 201), &ch)
	var sub chapter
	a.decode(a.call("POST", "/admin/subchapters", `{"chapter_id":"`+ch.ID+`","title":"Pythagoras"}`, a.admin, 201), &sub)

	// body membuat payload; opts berupa "id|isi" (id boleh kosong), key = indeks kunci.
	body := func(subID, difficulty, explanation string, key int, opts ...string) string {
		list := make([]string, len(opts))
		for i, o := range opts {
			id, content, found := strings.Cut(o, "|")
			if !found {
				id, content = "", o
			}
			field := ""
			if id != "" {
				field = `"id":"` + id + `",`
			}
			list[i] = fmt.Sprintf(`{%s"content_md":%q,"is_correct":%t}`, field, content, i == key)
		}
		return fmt.Sprintf(`{"subchapter_id":%q,"difficulty":%q,"question_md":"Sisi Miring","explanation_md":%q,"options":[%s]}`,
			subID, difficulty, explanation, strings.Join(list, ","))
	}
	ok := body(sub.ID, "HOTS", "", 2, "7", "8", "10", "14")

	var q question
	a.decode(a.call("POST", "/admin/questions", ok, a.admin, 201), &q)
	for i, o := range q.Options {
		if o.Position != i+1 || o.Label != string("ABCD"[i]) || o.Correct != (i == 2) {
			t.Fatalf("opsi: %+v", q.Options)
		}
	}

	for _, bad := range []string{
		body(sub.ID, "HOTS", "", -1, "a", "b"),
		body(sub.ID, "HOTS", "", 0, "a"),
		body(sub.ID, "HOTS", "", 0, "1", "2", "3", "4", "5", "6"),
		strings.Replace(ok, `"is_correct":false`, `"is_correct":true`, 1),
		strings.Replace(ok, `"difficulty"`, `"image_asset_id":"00000000-0000-0000-0000-000000000009","difficulty"`, 1),
	} {
		a.call("POST", "/admin/questions", bad, a.admin, 422)
	}
	res := a.call("POST", "/admin/questions", body("00000000-0000-0000-0000-000000000001", "EASY", "", 0, "a", "b"), a.admin, 422)
	if !strings.Contains(res.Body.String(), `"subchapter_id"`) {
		t.Fatal(res.Body)
	}

	path := "/admin/questions/" + q.ID
	res = a.call("PATCH", path+"/publish", `{"is_published":true}`, a.admin, 422)
	if !strings.Contains(res.Body.String(), "PUBLISH_REQUIREMENTS_NOT_MET") || !strings.Contains(res.Body.String(), "explanation_md") {
		t.Fatal(res.Body)
	}

	// Kunci pindah C → A, opsi D dibuang, opsi baru ditambah.
	o := q.Options
	update := body(sub.ID, "HOTS", "Karena 6²+8²=10².", 0, o[0].ID+"|7", o[1].ID+"|8", o[2].ID+"|10", "12")
	var updated question
	a.decode(a.call("PUT", path, update, a.admin, 200), &updated)
	if len(updated.Options) != 4 || !updated.Options[0].Correct || updated.Options[3].Position != 4 || updated.Options[3].ID == o[3].ID {
		t.Fatalf("update: %+v", updated.Options)
	}
	a.call("PUT", path, body(sub.ID, "HOTS", "x", 0, o[3].ID+"|hilang", "b"), a.admin, 422)
	a.call("PATCH", path+"/publish", `{"is_published":true}`, a.admin, 200)
	a.call("PUT", path, body(sub.ID, "HOTS", "", 0, "a", "b"), a.admin, 422)
	a.call("POST", "/admin/questions", body(sub.ID, "EASY", "", 0, "a", "b"), a.admin, 201)

	list := func(query string, wantTotal, wantLen int) {
		t.Helper()
		var out struct {
			Data []struct{ ID string }
			Meta struct{ Total int }
		}
		w := a.call("GET", "/admin/questions"+query, "", a.admin, 200)
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		if out.Meta.Total != wantTotal || len(out.Data) != wantLen {
			t.Fatalf("%s: %s", query, w.Body)
		}
	}
	list("", 2, 2)
	list("?difficulty=HOTS&q=sisi%20MIRING&grade_id=8&chapter_id="+ch.ID, 1, 1)
	list("?subchapter_id="+sub.ID, 2, 2)
	list("?page=2&page_size=1", 2, 1)
	list("?page=9", 2, 0)
	a.call("GET", "/admin/questions?page_size=101", "", a.admin, 422)

	a.call("DELETE", path, "", a.admin, 204)
	list("?status=archived", 1, 1)
	a.call("PATCH", path+"/publish", `{"is_published":true}`, a.admin, 404)
	a.call("POST", path+"/restore", "", a.admin, 200)
	list("?status=draft", 2, 2)
	a.call("GET", "/admin/questions", "", a.student, 403)
	a.call("POST", "/admin/questions", ok, a.student, 403)

	a.call("DELETE", "/admin/chapters/"+ch.ID, "", a.admin, 204)
	a.call("POST", "/admin/questions", ok, a.admin, 422)
}
