package db_test

import (
	"context"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"mathsmp/backend/internal/migrate"
	"mathsmp/backend/internal/testutil"
	"mathsmp/backend/migrations"
)

// Backfill 6 → 7 → 6 dengan data berisi.
func TestSubchapterBackfill(t *testing.T) {
	ctx := context.Background()
	pool := testutil.NewTestDB(t)
	ms, err := migrate.Load(migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	m := migrate.New(pool, ms)
	up := func() {
		t.Helper()
		if _, err := m.Up(ctx); err != nil {
			t.Fatal(err)
		}
	}
	down := func() {
		t.Helper()
		if _, err := m.Down(ctx, len(ms)-6); err != nil {
			t.Fatal(err)
		}
	}
	text := func(sql string) (out string) {
		t.Helper()
		if err := pool.QueryRow(ctx, sql).Scan(&out); err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		return out
	}

	testutil.TruncateAll(t, pool)
	down()
	defer up()
	if _, err := pool.Exec(ctx, `
		INSERT INTO users (name, email, password_hash, role, grade_level) VALUES ('Budi','b@x.id','h','STUDENT',7);
		INSERT INTO chapters (grade_id, title, sort_order, summary_md, is_published, archived_at) VALUES
		  (7,'Satu',1,'r',true,NULL), (7,'Dua',2,'r',false,NULL), (7,'Arsip',3,'r',false,now()), (8,'Delapan',1,'r',true,NULL);
		INSERT INTO questions (chapter_id, difficulty, question_md) SELECT id,'EASY',title FROM chapters;
		INSERT INTO question_options (question_id, position, content_md, is_correct) SELECT id,1,'a',true FROM questions;
		INSERT INTO quiz_attempts (user_id, chapter_id, difficulty_mode, total_questions)
		  SELECT u.id, c.id, 'EASY', 1 FROM users u, chapters c WHERE c.title='Satu';
		INSERT INTO attempt_answers (attempt_id, question_id, position, selected_option_id)
		  SELECT a.id, q.id, 1, o.id FROM quiz_attempts a JOIN questions q ON q.chapter_id=a.chapter_id
		  JOIN question_options o ON o.question_id=q.id;
		INSERT INTO user_chapter_progress (user_id, chapter_id, best_score, last_score, attempts_count, total_correct, total_answered, accuracy_pct, last_attempt_at)
		  SELECT user_id, chapter_id, 80, 80, 1, 1, 1, 100, now() FROM quiz_attempts;`); err != nil {
		t.Fatal(err)
	}
	const rows = `SELECT string_agg(to_jsonb(c)::text, E'\n' ORDER BY c.id) FROM chapters c`
	before := text(rows)

	up()
	for name, sql := range map[string]string{
		"bab = judul, kelas, urutan, status lama": `SELECT (count(*) = 4 AND bool_and(c.title = s.title AND s.sort_order = 1
			AND c.is_published = s.is_published AND (c.archived_at IS NULL) = (s.archived_at IS NULL)
			AND s.practice_time_limit_minutes = 0 AND s.reveal_answers AND s.updated_at = c.updated_at AND c.id <> s.id))::text
			FROM subchapters s JOIN chapters c ON c.id = s.chapter_id`,
		"kelas bab": `SELECT (string_agg(grade_id::text, ',' ORDER BY grade_id) = '7,7,7,8')::text FROM chapters`,
		"relasi utuh": `SELECT (count(*) = 1)::text FROM attempt_answers a
			JOIN quiz_attempts t ON t.id = a.attempt_id JOIN questions q ON q.id = a.question_id
			JOIN user_subchapter_progress p ON p.subchapter_id = t.subchapter_id
			WHERE q.subchapter_id = t.subchapter_id`,
	} {
		if text(sql) != "true" {
			t.Fatal(name)
		}
	}

	const sub = `INSERT INTO subchapters (chapter_id, title, practice_time_limit_minutes) SELECT id, 'Subbab', `
	for _, c := range []struct{ sql, code string }{
		{`INSERT INTO subchapters (title) VALUES ('Subbab')`, "23502"},
		{sub + `181 FROM chapters`, "23514"},
		{sub + `-1 FROM chapters`, "23514"},
		{`DELETE FROM chapters`, "23503"},
		{`INSERT INTO chapters (grade_id, title) VALUES (7, 'ab')`, "23514"},
	} {
		var pgErr *pgconn.PgError
		// 23001: ON DELETE RESTRICT di PostgreSQL 18.
		if _, err := pool.Exec(ctx, c.sql); !errors.As(err, &pgErr) ||
			(pgErr.Code != c.code && (c.code != "23503" || pgErr.Code != "23001")) {
			t.Fatalf("%s: mau %s, dapat %v", c.sql, c.code, err)
		}
	}

	down()
	if after := text(rows); after != before {
		t.Fatalf("data v6 berubah:\n%s\n---\n%s", before, after)
	}
}
