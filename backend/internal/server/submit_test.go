package server

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
)

func TestSubmitReviewProgress(t *testing.T) {
	a := newPracticeApp(t)
	a.exec(`UPDATE subchapters SET reveal_answers = TRUE`)
	// Pengulangan diizinkan untuk tes ini: submit dulu, lalu buka lagi lewat ADMIN tidak diperlukan.
	// 3/6 = 50: masuk needs_review.
	first := a.solve(3)
	path := "/attempts/" + first.ID
	var wg sync.WaitGroup
	codes := make([]string, 5)
	for i := range codes {
		wg.Go(func() { codes[i] = a.call("POST", path+"/submit", "", a.student, 200).Body.String() })
	}
	wg.Wait()
	for _, c := range codes {
		if c != codes[0] {
			t.Fatal("submit tidak idempoten: " + c)
		}
	}
	contains(t, codes[0], `"score":50`, `"attempts_count":1`)
	contains(t, a.answer(first.ID, first.Questions[0].ID, `null`, 409), "ATTEMPT_ALREADY_SUBMITTED")
	contains(t, a.call("GET", "/me/progress", "", a.student, 200).Body.String(), `"needs_review":true`, `"not_started":[{`)

	var review struct {
		Items []struct {
			IsCorrect   bool   `json:"is_correct"`
			KeyChanged  bool   `json:"key_changed"`
			Explanation string `json:"explanation_md"`
		} `json:"items"`
	}
	a.exec(`UPDATE subchapters SET reveal_answers = TRUE`)
	a.decode(a.call("GET", path+"/review", "", a.student, 200), &review)
	a.exec(`UPDATE subchapters SET reveal_answers = FALSE`)
	correct := 0
	for _, it := range review.Items {
		if it.Explanation == "" || it.KeyChanged {
			t.Fatal("pembahasan kosong / key_changed awal")
		}
		if it.IsCorrect {
			correct++
		}
	}
	if len(review.Items) != 6 || correct != 3 {
		t.Fatalf("items=%d benar=%d", len(review.Items), correct)
	}
	a.call("GET", path+"/review", "", a.admin, 404)

	// 5/6 = 83: keluar dari needs_review.
	second := a.solve(5)
	contains(t, a.call("POST", "/attempts/"+second.ID+"/submit", "{}", a.student, 200).Body.String(),
		`"score":83`, `"best_score":83`, `"last_score":83`, `"accuracy_pct":66.67`, `"attempts_count":2`)
	contains(t, a.call("GET", "/me/progress", "", a.student, 200).Body.String(), `"needs_review":[]`, `"total_attempts":2`)

	a.start("MIXED", 10) // IN_PROGRESS tidak boleh masuk riwayat
	contains(t, a.call("GET", "/me/attempts?page_size=1", "", a.student, 200).Body.String(), second.ID, `"total":2`)
	contains(t, a.call("GET", "/me/attempts?page=9", "", a.student, 200).Body.String(), `"total":2`, `"data":[]`)

	// Ubah kunci soal pertama: hasil historis tetap, key_changed menyala.
	q0 := first.Questions[0].ID
	picked, wrong := a.option(q0, true), a.option(q0, false)
	a.exec(`UPDATE question_options SET is_correct=FALSE WHERE question_id=$1`, q0)
	a.exec(`UPDATE question_options SET is_correct=TRUE WHERE id=$1`, wrong)
	a.exec(`UPDATE subchapters SET reveal_answers = TRUE`)
	contains(t, a.call("GET", path+"/review", "", a.student, 200).Body.String(), `"key_changed":true`)
	a.exec(`UPDATE subchapters SET reveal_answers = FALSE`)

	// Opsi terpilih tidak bisa dihapus; soal tidak berubah.
	var question map[string]any
	url := "/admin/questions/" + q0
	a.decode(a.call("GET", url, "", a.admin, 200), &question)
	update := func(drop string) string {
		var options []any
		for _, o := range question["options"].([]any) {
			m := o.(map[string]any)
			if m["id"] != drop {
				options = append(options, map[string]any{"id": m["id"], "content_md": m["content_md"], "is_correct": m["id"] == wrong})
			}
		}
		b, _ := json.Marshal(map[string]any{
			"subchapter_id": a.sub.ID(), "difficulty": question["difficulty"], "question_md": question["question_md"],
			"explanation_md": question["explanation_md"], "options": options,
		})
		return string(b)
	}
	contains(t, a.call("PUT", url, update(picked), a.admin, 409).Body.String(), "OPTION_IN_USE")
	var n int
	if err := a.pool.QueryRow(context.Background(), `SELECT count(*) FROM question_options WHERE question_id=$1`, q0).Scan(&n); err != nil || n != 4 {
		t.Fatalf("soal berubah: %d %v", n, err)
	}
	var unused string
	for _, o := range question["options"].([]any) {
		if id := o.(map[string]any)["id"].(string); id != picked && id != wrong {
			unused = id
		}
	}
	a.call("PUT", url, update(unused), a.admin, 200)
	// Pembulatan: 4/6 -> 67, 2/6 -> 33, kosong -> 0.
	for correct, score := range map[int]string{4: `"score":67,`, 2: `"score":33,`, 0: `"score":0,`} {
		at := a.solve(correct)
		contains(t, a.call("POST", "/attempts/"+at.ID+"/submit", "", a.student, 200).Body.String(), score)
	}

	// not_started hanya berisi bab kelas siswa.
	var progress struct {
		NotStarted []struct {
			ID string `json:"subchapter_id"`
		} `json:"not_started"`
	}
	a.decode(a.call("GET", "/me/progress", "", a.student, 200), &progress)
	grades := map[int16]bool{}
	for _, c := range progress.NotStarted {
		var grade int16
		if err := a.pool.QueryRow(context.Background(), `SELECT c.grade_id FROM subchapters s JOIN chapters c ON c.id=s.chapter_id WHERE s.id=$1`, c.ID).Scan(&grade); err != nil {
			t.Fatal(err)
		}
		grades[grade] = true
	}
	if len(grades) != 1 {
		t.Fatalf("not_started lintas kelas: %v", grades)
	}
}
