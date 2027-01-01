package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db"
)

// Data sintetis untuk uji beban: 50 bab, 5.000 soal, 500 siswa, 20.000 attempt.
// Password siswa load-N@mathsmp.test: SiswaLoad123.
var loadSQL = []string{
	`INSERT INTO users (name, email, password_hash, role, grade_level)
	 SELECT 'Siswa Load ' || n, 'load-' || n || '@mathsmp.test', $1, 'STUDENT', 7 + n % 3
	 FROM generate_series(1, 500) n`,
	`INSERT INTO chapters (grade_id, title, sort_order, is_published)
	 SELECT 7 + n % 3, 'Bab Load ' || n, 1000 + n, TRUE FROM generate_series(1, 50) n`,
	`INSERT INTO subchapters (chapter_id, title, sort_order, summary_md, is_published, reveal_answers)
	 SELECT id, title, 1, 'Ringkasan $x^2$', TRUE, FALSE FROM chapters WHERE title LIKE 'Bab Load %'`,
	`INSERT INTO questions (subchapter_id, difficulty, question_md, explanation_md, sort_order, is_published)
	 SELECT c.id, (ARRAY['EASY','MEDIUM','HOTS'])[1 + n % 3], 'Soal load ' || n, 'Pembahasan', n, TRUE
	 FROM subchapters c CROSS JOIN generate_series(1, 100) n WHERE c.title LIKE 'Bab Load %'`,
	`INSERT INTO question_options (question_id, position, content_md, is_correct)
	 SELECT q.id, p, 'Opsi ' || p, p = 1 FROM questions q CROSS JOIN generate_series(1, 4) p
	 WHERE q.question_md LIKE 'Soal load %'`,
	`WITH u AS (SELECT id, row_number() OVER () - 1 AS n FROM users WHERE email LIKE 'load-%@mathsmp.test'),
	      c AS (SELECT id, row_number() OVER () - 1 AS n FROM subchapters WHERE title LIKE 'Bab Load %')
	 INSERT INTO quiz_attempts (user_id, subchapter_id, difficulty_mode, status, total_questions, correct_count, score, started_at, completed_at)
	 SELECT u.id, c.id, 'MIXED', 'SUBMITTED', 10, g % 11, g % 11 * 10, now() - g * interval '1 minute', now() - g * interval '1 minute'
	 FROM generate_series(0, 19999) g JOIN u ON u.n = g % 500 JOIN c ON c.n = (g / 500 + g) % 50`,
	`WITH q AS (SELECT id, subchapter_id, row_number() OVER (PARTITION BY subchapter_id ORDER BY sort_order) AS position
	            FROM questions WHERE question_md LIKE 'Soal load %')
	 INSERT INTO attempt_answers (attempt_id, question_id, position, selected_option_id, is_correct, answered_at)
	 SELECT a.id, q.id, q.position, o.id, o.is_correct, a.completed_at
	 FROM quiz_attempts a
	 JOIN q ON q.subchapter_id = a.subchapter_id AND q.position <= 10
	 JOIN question_options o ON o.question_id = q.id AND o.position = CASE WHEN q.position <= a.correct_count THEN 1 ELSE 2 END`,
	`INSERT INTO user_subchapter_progress (user_id, subchapter_id, best_score, last_score, attempts_count, total_correct, total_answered, accuracy_pct, last_attempt_at)
	 SELECT user_id, subchapter_id, max(score), max(score), count(*), sum(correct_count), sum(total_questions),
	        round(100.0 * sum(correct_count) / sum(total_questions), 2), max(completed_at)
	 FROM quiz_attempts a JOIN users u ON u.id = a.user_id WHERE u.email LIKE 'load-%@mathsmp.test'
	 GROUP BY user_id, subchapter_id`,
	`ANALYZE`,
}

func seedLoad() error {
	// Hanya dev: data sintetis tidak boleh masuk database produksi.
	if os.Getenv("APP_ENV") != "development" {
		return fmt.Errorf("seed load ditolak: APP_ENV harus development")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	pool, err := db.NewPool(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		return err
	}
	defer pool.Close()
	hash, err := auth.HashPassword("SiswaLoad123")
	if err != nil {
		return err
	}
	// Satu transaksi: gagal di tengah atau dijalankan dua kali (email unik) tidak menyisakan data.
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op setelah commit
	for i, q := range loadSQL {
		args := []any{}
		if i == 0 {
			args = append(args, hash)
		}
		if _, err := tx.Exec(ctx, q, args...); err != nil {
			return fmt.Errorf("seed load langkah %d: %w", i+1, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	fmt.Println("data beban siap")
	return nil
}
