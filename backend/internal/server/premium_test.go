package server

import (
	"fmt"
	"testing"
	"time"
)

func TestPremium(t *testing.T) {
	a := newPracticeApp(t)
	sub := a.sub.ID().String()
	var me struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
		Premium struct {
			Active bool       `json:"active"`
			EndsAt *time.Time `json:"ends_at"`
		} `json:"premium"`
	}
	refresh := func() {
		a.decode(a.call("GET", "/auth/me", "", a.student, 200), &me)
	}
	refresh()
	student := "/admin/students/" + me.User.ID
	startBody := fmt.Sprintf(`{"subchapter_id":%q,"difficulty_mode":"MIXED"}`, sub)
	detail := func(cookie string) string {
		return a.call("GET", "/subchapters/"+sub, "", cookie, 200).Body.String()
	}
	locked := func() {
		t.Helper()
		contains(t, detail(a.student), `"locked":true`, `"summary_md":null`, `"youtube_video_id":null`, `"question_counts"`)
		contains(t, a.call("POST", "/attempts", startBody, a.student, 403).Body.String(), "PREMIUM_REQUIRED")
	}

	// Attempt yang dimulai sebelum bab dikunci.
	old := a.start("MIXED", 10, false)
	a.exec(`UPDATE subchapters SET is_premium = TRUE WHERE id = $1`, sub)
	locked()
	var grade int
	if err := a.pool.QueryRow(t.Context(), `SELECT c.grade_id FROM subchapters s JOIN chapters c ON c.id = s.chapter_id WHERE s.id = $1`, sub).Scan(&grade); err != nil {
		t.Fatal(err)
	}
	contains(t, a.call("GET", fmt.Sprintf("/grades/%d/chapters", grade), "", a.student, 200).Body.String(), `"locked_count":1`)
	contains(t, detail(a.admin), `"locked":false`)
	a.call("POST", "/attempts/"+old.ID+"/submit", "", a.student, 200)
	a.call("GET", "/attempts/"+old.ID+"/review", "", a.student, 200)

	a.call("POST", student+"/premium", `{"months":1}`, a.student, 403)
	a.call("POST", student+"/premium", `{"months":0}`, a.admin, 422)
	a.call("POST", student+"/premium", `{"months":13}`, a.admin, 422)
	var res struct {
		Grants []struct {
			ID string `json:"id"`
		} `json:"premium_grants"`
	}
	a.call("POST", student+"/premium", `{"months":1,"note":"transfer"}`, a.admin, 200)
	contains(t, detail(a.student), `"locked":false`)
	a.call("POST", "/attempts", startBody, a.student, 201)
	a.decode(a.call("POST", student+"/premium", `{"months":1}`, a.admin, 200), &res)
	refresh()
	var want time.Time
	if err := a.pool.QueryRow(t.Context(), `SELECT now() + interval '1 month' + interval '1 month'`).Scan(&want); err != nil {
		t.Fatal(err)
	}
	if !me.Premium.Active || me.Premium.EndsAt == nil || me.Premium.EndsAt.Sub(want).Abs() > time.Minute || len(res.Grants) != 2 {
		t.Fatalf("premium: %+v %+v", me.Premium, res.Grants)
	}
	for _, g := range res.Grants {
		a.call("DELETE", student+"/premium/"+g.ID, "", a.admin, 200)
	}
	locked()
	a.call("DELETE", student+"/premium/"+sub, "", a.admin, 404)

	a.exec(`INSERT INTO premium_grants (user_id, starts_at, ends_at) VALUES ($1, now() - interval '2 days', now() - interval '1 day')`, me.User.ID)
	locked()
}
