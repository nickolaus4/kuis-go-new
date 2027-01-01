package server

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/media"
	"mathsmp/backend/internal/seed"
	"mathsmp/backend/internal/storage"
)

type attemptBody struct {
	ID        string `json:"id"`
	Questions []struct {
		ID         string  `json:"id"`
		Difficulty string  `json:"difficulty"`
		Selected   *string `json:"selected_option_id"`
	} `json:"questions"`
}

type practiceApp struct {
	*adminApp
	sub seed.Subchapter
}

func newPracticeApp(t *testing.T) practiceApp {
	a := newAdminApp(t)
	images := media.NewHandler(sqlcdb.New(a.pool), storage.NewMemory(), 0)
	if err := seed.Run(context.Background(), a.pool, images); err != nil {
		t.Fatal(err)
	}
	sub := seed.Chapters()[0].Subchapters[0]
	p := practiceApp{a, sub}
	// Tes lama mengulang latihan; aturan sekali-kerjakan diuji di practice_rules_test.go.
	p.exec(`UPDATE subchapters SET reveal_answers = FALSE`)
	return p
}

func (a practiceApp) exec(sql string, args ...any) {
	a.t.Helper()
	if _, err := a.pool.Exec(context.Background(), sql, args...); err != nil {
		a.t.Fatal(err)
	}
}

func (a practiceApp) start(mode string, count int) (out attemptBody) {
	a.t.Helper()
	body := fmt.Sprintf(`{"subchapter_id":%q,"difficulty_mode":%q,"question_count":%d}`, a.sub.ID(), mode, count)
	a.decode(a.call("POST", "/attempts", body, a.student, 201), &out)
	return out
}

// option mengembalikan opsi benar (atau salah) sebuah soal seed.
func (a practiceApp) option(question string, correct bool) string {
	a.t.Helper()
	var id uuid.UUID
	err := a.pool.QueryRow(context.Background(),
		`SELECT id FROM question_options WHERE question_id=$1 AND is_correct=$2 ORDER BY position LIMIT 1`, question, correct).Scan(&id)
	if err != nil {
		a.t.Fatal(err)
	}
	return id.String()
}

func (a practiceApp) answer(attempt, question, option string, want int) string {
	a.t.Helper()
	return a.call("PUT", "/attempts/"+attempt+"/answers/"+question, `{"selected_option_id":`+option+`}`, a.student, want).Body.String()
}

func (a practiceApp) solve(correct int) attemptBody {
	a.t.Helper()
	at := a.start("MIXED", 10)
	for _, q := range at.Questions[:correct] {
		a.answer(at.ID, q.ID, `"`+a.option(q.ID, true)+`"`, 200)
	}
	return at
}

func contains(t *testing.T, body string, parts ...string) {
	t.Helper()
	for _, p := range parts {
		if !strings.Contains(body, p) {
			t.Fatalf("tidak memuat %s: %s", p, body)
		}
	}
}

func TestPracticeSession(t *testing.T) {
	a := newPracticeApp(t)
	if n := len(a.start("EASY", 5).Questions); n != 2 {
		t.Fatalf("EASY = %d soal", n)
	}
	var draft int
	for i, q := range a.sub.Questions {
		if q.Draft {
			draft = i
		}
	}
	var at attemptBody
	for range 20 {
		at = a.start("MIXED", 10)
		var order []string
		for _, q := range at.Questions {
			order = append(order, q.Difficulty)
			if q.ID == a.sub.QuestionID(draft).String() {
				t.Fatal("soal draf muncul")
			}
		}
		if got := strings.Join(order, ","); got != "EASY,EASY,MEDIUM,MEDIUM,HOTS,HOTS" {
			t.Fatal(got)
		}
	}
	path := "/attempts/" + at.ID
	raw := a.call("GET", path, "", a.student, 200).Body.String()
	if strings.Contains(raw, "is_correct") || strings.Contains(raw, "explanation") {
		t.Fatal("kunci bocor: " + raw)
	}
	a.call("GET", path, "", a.admin, 404)
	a.call("GET", path, "", "", 401)
	a.call("POST", path+"/submit", "", a.admin, 404)
	a.call("POST", path+"/submit", `{"score":100}`, a.student, 400)

	q0, q1 := at.Questions[0].ID, at.Questions[1].ID
	a.answer(at.ID, q0, `"`+a.option(q1, true)+`"`, 422)
	a.answer(at.ID, uuid.NewString(), `null`, 404)
	a.answer(at.ID, q0, `"`+a.option(q0, true)+`"`, 200)
	a.answer(at.ID, q0, `null`, 200)
	var reload attemptBody
	a.decode(a.call("GET", path, "", a.student, 200), &reload)
	if reload.Questions[0].Selected != nil {
		t.Fatal("jawaban tidak terhapus")
	}
	contains(t, a.call("GET", path+"/review", "", a.student, 409).Body.String(), "ATTEMPT_NOT_SUBMITTED")

	activeURL := "/me/attempts/active?subchapter_id=" + a.sub.ID().String()
	a.exec(`UPDATE subchapters SET practice_time_limit_minutes = 9 WHERE id=$1`, a.sub.ID())
	timed := a.start("MIXED", 10)
	contains(t, a.call("GET", activeURL, "", a.student, 200).Body.String(), timed.ID, `"time_limit_seconds":540`)
	a.exec(`UPDATE quiz_attempts SET expires_at = now() - interval '1 minute' WHERE id=$1`, timed.ID)
	contains(t, a.answer(timed.ID, timed.Questions[0].ID, `null`, 409), "ATTEMPT_EXPIRED")
	if strings.Contains(a.call("GET", activeURL, "", a.student, 200).Body.String(), timed.ID) {
		t.Fatal("attempt kedaluwarsa masih aktif")
	}
	a.call("POST", "/attempts/"+timed.ID+"/submit", "", a.student, 200)

	for _, count := range []int{3, 25} {
		a.call("POST", "/attempts", fmt.Sprintf(`{"subchapter_id":%q,"difficulty_mode":"MIXED","question_count":%d}`, a.sub.ID(), count), a.student, 422)
	}
	a.call("POST", "/attempts", fmt.Sprintf(`{"chapter_id":%q,"difficulty_mode":"MIXED"}`, a.sub.ID()), a.student, 400)
	a.exec(`UPDATE questions SET is_published=FALSE WHERE subchapter_id=$1`, a.sub.ID())
	body := fmt.Sprintf(`{"subchapter_id":%q,"difficulty_mode":"MIXED"}`, a.sub.ID())
	contains(t, a.call("POST", "/attempts", body, a.student, 409).Body.String(), "NO_QUESTIONS_AVAILABLE")
	a.exec(`UPDATE subchapters SET is_published=FALSE WHERE id=$1`, a.sub.ID())
	a.call("POST", "/attempts", body, a.student, 404)
}
