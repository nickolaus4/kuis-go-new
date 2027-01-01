package server

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

type rulesAttempt struct {
	attemptBody
	Mode      string     `json:"difficulty_mode"`
	Limit     *int       `json:"time_limit_seconds"`
	StartedAt time.Time  `json:"started_at"`
	ExpiresAt *time.Time `json:"expires_at"`
}

func newRulesApp(t *testing.T) (practiceApp, string) {
	a := newPracticeApp(t)
	a.exec(`UPDATE subchapters SET reveal_answers = TRUE`)
	return a, fmt.Sprintf(`{"subchapter_id":%q}`, a.sub.ID())
}

func (a practiceApp) begin(body, cookie string) (out rulesAttempt) {
	a.t.Helper()
	a.decode(a.call("POST", "/attempts", body, cookie, 201), &out)
	return out
}

func (a practiceApp) count(query string, args ...any) (n int) {
	a.t.Helper()
	if err := a.pool.QueryRow(context.Background(), query, args...).Scan(&n); err != nil {
		a.t.Fatal(err)
	}
	return n
}

func (a practiceApp) submit(id string) {
	a.t.Helper()
	a.call("POST", "/attempts/"+id+"/submit", "", a.student, 200)
}

func TestPracticeTimeAndMode(t *testing.T) {
	a, body := newRulesApp(t)
	at := a.begin(body, a.admin)
	if at.Limit != nil || at.ExpiresAt != nil || at.Mode != "MIXED" {
		t.Fatalf("default: %+v", at)
	}
	var order []string
	for _, q := range at.Questions {
		order = append(order, q.Difficulty)
	}
	if got := strings.Join(order, ","); got != "EASY,EASY,MEDIUM,MEDIUM,HOTS,HOTS" {
		t.Fatal(got)
	}
	a.call("POST", "/attempts", fmt.Sprintf(`{"subchapter_id":%q,"timed":false}`, a.sub.ID()), a.admin, 400)

	a.exec(`UPDATE subchapters SET practice_time_limit_minutes = 15`)
	at = a.begin(body, a.admin)
	if at.Limit == nil || *at.Limit != 900 || at.ExpiresAt == nil || at.ExpiresAt.Sub(at.StartedAt) != 900*time.Second {
		t.Fatalf("15 menit: %+v", at)
	}
	a.exec(`UPDATE subchapters SET practice_time_limit_minutes = 60`)
	contains(t, a.call("GET", "/attempts/"+at.ID, "", a.admin, 200).Body.String(), `"time_limit_seconds":900`)
}

func TestSingleAttemptParallel(t *testing.T) {
	a, body := newRulesApp(t)
	var wg sync.WaitGroup
	codes := make([]int, 5)
	for i := range codes {
		wg.Go(func() {
			req := httptest.NewRequest(http.MethodPost, "/api/v1/attempts", strings.NewReader(body))
			req.Header.Set("Cookie", a.student)
			w := httptest.NewRecorder()
			a.app.ServeHTTP(w, req)
			codes[i] = w.Code
		})
	}
	wg.Wait()
	got := map[int]int{}
	for _, c := range codes {
		got[c]++
	}
	if n := a.count(`SELECT count(*) FROM quiz_attempts`); got[201] != 1 || got[409] != 4 || n != 1 {
		t.Fatal(codes, n)
	}
}

func TestSingleAttemptRules(t *testing.T) {
	a, body := newRulesApp(t)
	detail := "/subchapters/" + a.sub.ID().String()
	contains(t, a.call("GET", detail, "", a.student, 200).Body.String(), `"can_start":true`, `"last_attempt":null`)
	at := a.begin(body, a.student)
	contains(t, a.call("POST", "/attempts", body, a.student, 409).Body.String(), "ATTEMPT_IN_PROGRESS")
	a.submit(at.ID)
	contains(t, a.call("POST", "/attempts", body, a.student, 409).Body.String(), "RETRY_NOT_ALLOWED")
	contains(t, a.call("GET", detail, "", a.student, 200).Body.String(), `"can_start":false`, `"last_attempt":{"id":"`+at.ID)
	contains(t, a.call("GET", "/me/progress", "", a.student, 200).Body.String(), `"can_retry":false`, `"last_attempt_id":"`+at.ID)
	a.begin(body, a.admin)
	a.begin(body, a.admin)

	// Tampil ke sembunyi: kunci tertutup, boleh mengulang.
	a.exec(`UPDATE subchapters SET reveal_answers = FALSE`)
	raw := a.call("GET", "/attempts/"+at.ID+"/review", "", a.student, 200).Body.String()
	contains(t, raw, `"answers_revealed":false`, `"items":[]`, `"unanswered_count":6`)
	for _, leak := range []string{"is_correct", "explanation", "question_md", "options"} {
		if strings.Contains(raw, leak) {
			t.Fatal("bocor: " + raw)
		}
	}
	contains(t, a.call("GET", detail, "", a.student, 200).Body.String(), `"can_start":true`, `"last_attempt":{`)
	contains(t, a.call("GET", "/me/progress", "", a.student, 200).Body.String(), `"can_retry":true`)
	for range 3 {
		a.begin(body, a.student)
	}
	// 4 soal: 2 benar, 1 salah, 1 kosong.
	four := a.begin(body, a.student)
	a.exec(`DELETE FROM attempt_answers WHERE attempt_id=$1 AND position > 4`, four.ID)
	a.exec(`UPDATE quiz_attempts SET total_questions = 4 WHERE id=$1`, four.ID)
	for i, q := range four.Questions[:3] {
		a.answer(four.ID, q.ID, `"`+a.option(q.ID, i < 2)+`"`, 200)
	}
	a.submit(four.ID)
	contains(t, a.call("GET", "/attempts/"+four.ID+"/review", "", a.student, 200).Body.String(),
		`"correct_count":2`, `"wrong_count":1`, `"unanswered_count":1`)

	// Sembunyi ke tampil: pembahasan lama terbuka, tidak bisa mulai lagi.
	a.exec(`UPDATE subchapters SET reveal_answers = TRUE`)
	contains(t, a.call("GET", "/attempts/"+at.ID+"/review", "", a.student, 200).Body.String(), `"answers_revealed":true`, `"is_correct"`)
	contains(t, a.call("POST", "/attempts", body, a.student, 409).Body.String(), "RETRY_NOT_ALLOWED")
}

func TestSingleAttemptFinalizesExpired(t *testing.T) {
	a, body := newRulesApp(t)
	a.exec(`UPDATE subchapters SET practice_time_limit_minutes = 5`)
	at := a.begin(body, a.student)
	a.exec(`UPDATE quiz_attempts SET expires_at = now() - interval '1 minute'`)
	contains(t, a.call("POST", "/attempts", body, a.student, 409).Body.String(), "RETRY_NOT_ALLOWED")
	// Finalisasi harus tetap tersimpan walau permintaan ditolak.
	if n := a.count(`SELECT count(*) FROM quiz_attempts WHERE id=$1 AND status='SUBMITTED'`, at.ID); n != 1 {
		t.Fatal("attempt kedaluwarsa tidak difinalisasi")
	}
	if n := a.count(`SELECT attempts_count FROM user_subchapter_progress`); n != 1 {
		t.Fatal(n)
	}
}

func TestSubmitClosesOtherAttempts(t *testing.T) {
	a, body := newRulesApp(t)
	at := a.begin(body, a.student)
	a.exec(`INSERT INTO quiz_attempts (user_id, subchapter_id, difficulty_mode, total_questions)
SELECT user_id, subchapter_id, difficulty_mode, total_questions FROM quiz_attempts`)
	a.submit(at.ID)
	if n := a.count(`SELECT count(*) FROM quiz_attempts WHERE status='SUBMITTED'`); n != 2 {
		t.Fatal(n)
	}
	if n := a.count(`SELECT attempts_count FROM user_subchapter_progress`); n != 2 {
		t.Fatal(n)
	}
}
