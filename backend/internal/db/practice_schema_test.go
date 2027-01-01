package db_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/migrate"
	"mathsmp/backend/internal/testutil"
	"mathsmp/backend/migrations"
)

func TestPracticeSchema(t *testing.T) {
	pool := testutil.NewTestDB(t)
	testutil.TruncateAll(t, pool)
	ctx := context.Background()

	ms, err := migrate.Load(migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	m := migrate.New(pool, ms)
	if _, err := m.Down(ctx, len(ms)-2); err != nil {
		t.Fatal(err)
	}
	if _, err := m.Up(ctx); err != nil {
		t.Fatal(err)
	}

	id := func(sql string, args ...any) (out string) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql+" RETURNING id::text", args...).Scan(&out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	rejects := func(codes [2]string, sql string, args ...any) {
		t.Helper()
		_, err := pool.Exec(ctx, sql, args...)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || (pgErr.Code != codes[0] && pgErr.Code != codes[1]) {
			t.Fatalf("%s: ingin %v, dapat %v", sql, codes, err)
		}
	}
	user := id(`INSERT INTO users (name, email, password_hash, role, grade_level) VALUES ('Budi','b@x.id','h','STUDENT',7)`)
	chapter := id(`INSERT INTO chapters (grade_id, title) VALUES (7,'Bab')`)
	sub := id(`INSERT INTO subchapters (chapter_id, title) VALUES ($1,'Subbab')`, chapter)
	question := id(`INSERT INTO questions (subchapter_id, difficulty, question_md) VALUES ($1,'EASY','q')`, sub)
	option := id(`INSERT INTO question_options (question_id, position, content_md) VALUES ($1,1,'a')`, question)
	attempt := id(`INSERT INTO quiz_attempts (user_id, subchapter_id, difficulty_mode, total_questions) VALUES ($1,$2,'EASY',1)`, user, sub)

	rejects([2]string{"23514", "23514"}, `UPDATE quiz_attempts SET status='SUBMITTED', completed_at=now() WHERE id=$1`, attempt)
	answer := `INSERT INTO attempt_answers (attempt_id, question_id, position, selected_option_id) VALUES ($1,$2,$3,$4)`
	if _, err := pool.Exec(ctx, answer, attempt, question, 1, option); err != nil {
		t.Fatal(err)
	}
	rejects([2]string{"23505", "23505"}, answer, attempt, question, 2, nil)
	// PostgreSQL 18 melaporkan RESTRICT sebagai 23001; versi lama 23503.
	rejects([2]string{"23503", "23001"}, `DELETE FROM question_options WHERE id=$1`, option)

	q := sqlcdb.New(pool)
	var p sqlcdb.UpsertSubchapterProgressParams
	if err := pool.QueryRow(ctx, `SELECT $1::uuid, $2::uuid`, user, sub).Scan(&p.UserID, &p.SubchapterID); err != nil {
		t.Fatal(err)
	}
	for _, r := range []struct{ score, correct int16 }{{80, 8}, {60, 6}} {
		p.Score, p.Correct, p.Total, p.AttemptedAt = r.score, int32(r.correct), 10, time.Now()
		if err := q.UpsertSubchapterProgress(ctx, p); err != nil {
			t.Fatal(err)
		}
	}
	got, err := q.GetSubchapterProgress(ctx, sqlcdb.GetSubchapterProgressParams{UserID: p.UserID, SubchapterID: p.SubchapterID})
	if err != nil {
		t.Fatal(err)
	}
	var correct, answered int
	if err := pool.QueryRow(ctx, `SELECT total_correct, total_answered FROM user_subchapter_progress`).Scan(&correct, &answered); err != nil {
		t.Fatal(err)
	}
	if got.BestScore != 80 || got.LastScore != 60 || got.AttemptsCount != 2 || got.AccuracyPct != 70 || correct != 14 || answered != 20 {
		t.Fatalf("progres: %+v %d/%d", got, correct, answered)
	}

	if _, err := pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, user); err != nil {
		t.Fatal(err)
	}
	var left int
	if err := pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM quiz_attempts) + (SELECT count(*) FROM attempt_answers)
		+ (SELECT count(*) FROM user_subchapter_progress)`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("cascade: sisa %d, %v", left, err)
	}
}
