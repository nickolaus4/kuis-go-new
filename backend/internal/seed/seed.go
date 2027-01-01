package seed

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/png"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"mathsmp/backend/internal/media"
)

var accounts = []struct {
	email, name, password, role string
	grade                       *int16
}{
	{"admin@mathsmp.test", "Admin Dev", "AdminDev123!", "ADMIN", nil},
	{"siswa7@mathsmp.test", "Siswa Tujuh", "SiswaDev123", "STUDENT", ptr(int16(7))},
	{"siswa8@mathsmp.test", "Siswa Delapan", "SiswaDev123", "STUDENT", ptr(int16(8))},
}

func ptr[T any](v T) *T { return &v }

// Run mengisi akun & konten contoh. Aman dijalankan berulang (upsert dengan UUID/email tetap).
func Run(ctx context.Context, pool *pgxpool.Pool, images *media.Handler) error {
	for _, a := range accounts {
		hash, err := bcrypt.GenerateFromPassword([]byte(a.password), 12)
		if err != nil {
			return err
		}
		_, err = pool.Exec(ctx, `INSERT INTO users (name, email, password_hash, role, grade_level, guardian_consent_at)
			VALUES ($1,$2,$3,$4,$5, CASE WHEN $4 = 'STUDENT' THEN now() END)
			ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash, grade_level = EXCLUDED.grade_level, is_active = TRUE`,
			a.name, a.email, string(hash), a.role, a.grade)
		if err != nil {
			return fmt.Errorf("seed: akun %s: %w", a.email, err)
		}
	}
	order := map[int16]int{}
	for _, c := range Chapters() {
		order[c.Grade]++
		if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return seedChapter(ctx, tx, c, order[c.Grade]) }); err != nil {
			return fmt.Errorf("seed: bab %s: %w", c.Title, err)
		}
		for _, s := range c.Subchapters {
			if err := seedImages(ctx, pool, images, s); err != nil {
				return fmt.Errorf("seed: gambar %s: %w", s.Title, err)
			}
		}
	}
	return nil
}

func seedChapter(ctx context.Context, tx pgx.Tx, c Chapter, order int) error {
	_, err := tx.Exec(ctx, `INSERT INTO chapters (id, grade_id, title, description_md, sort_order, is_published)
VALUES ($1,$2,$3,$4,$5,$6)
ON CONFLICT (id) DO UPDATE SET grade_id = EXCLUDED.grade_id, title = EXCLUDED.title,
description_md = EXCLUDED.description_md, sort_order = EXCLUDED.sort_order,
is_published = EXCLUDED.is_published, archived_at = NULL`,
		c.ID(), c.Grade, c.Title, c.Description, order, !c.Draft)
	if err != nil {
		return err
	}
	for i, s := range c.Subchapters {
		if err := seedSubchapter(ctx, tx, c.ID(), s, i+1); err != nil {
			return err
		}
	}
	return nil
}

func seedSubchapter(ctx context.Context, tx pgx.Tx, chapterID uuid.UUID, c Subchapter, order int) error {
	var video *string
	if c.Video {
		video = ptr(SampleVideoID)
	}
	_, err := tx.Exec(ctx, `INSERT INTO subchapters (id, chapter_id, title, sort_order, summary_md, youtube_video_id,
is_published, practice_time_limit_minutes, reveal_answers)
VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)
ON CONFLICT (id) DO UPDATE SET chapter_id = EXCLUDED.chapter_id, title = EXCLUDED.title,
sort_order = EXCLUDED.sort_order, summary_md = EXCLUDED.summary_md,
youtube_video_id = EXCLUDED.youtube_video_id, is_published = EXCLUDED.is_published,
practice_time_limit_minutes = EXCLUDED.practice_time_limit_minutes,
reveal_answers = EXCLUDED.reveal_answers, archived_at = NULL`,
		c.ID(), chapterID, c.Title, order, c.Summary, video, !c.Draft, c.TimeLimitMinutes, !c.HideAnswers)
	if err != nil {
		return err
	}
	for i, x := range c.Questions {
		id := c.QuestionID(i)
		_, err := tx.Exec(ctx, `INSERT INTO questions (id, subchapter_id, difficulty, question_md, explanation_md, sort_order, is_published)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (id) DO UPDATE SET subchapter_id = EXCLUDED.subchapter_id, difficulty = EXCLUDED.difficulty,
				question_md = EXCLUDED.question_md, explanation_md = EXCLUDED.explanation_md,
				sort_order = EXCLUDED.sort_order, is_published = EXCLUDED.is_published, archived_at = NULL`,
			id, c.ID(), x.Difficulty, x.Text, x.Explanation, i+1, !x.Draft)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE question_options SET is_correct = FALSE WHERE question_id = $1`, id); err != nil {
			return err
		}
		ids := make([]uuid.UUID, len(x.Options))
		for j := range x.Options {
			ids[j] = c.OptionID(i, j)
		}
		// Opsi tambahan buatan manual dibuang agar posisi tidak bentrok.
		if _, err := tx.Exec(ctx, `DELETE FROM question_options WHERE question_id = $1 AND NOT (id = ANY($2))`, id, ids); err != nil {
			return err
		}
		for j, content := range x.Options {
			_, err := tx.Exec(ctx, `INSERT INTO question_options (id, question_id, position, content_md, is_correct)
				VALUES ($1,$2,$3,$4,$5)
				ON CONFLICT (id) DO UPDATE SET position = EXCLUDED.position, content_md = EXCLUDED.content_md, is_correct = EXCLUDED.is_correct`,
				ids[j], id, j+1, content, j == x.Key)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

// seedImages mengunggah gambar hanya untuk soal yang belum punya gambar.
func seedImages(ctx context.Context, pool *pgxpool.Pool, images *media.Handler, c Subchapter) error {
	for i, x := range c.Questions {
		if !x.Image {
			continue
		}
		var missing bool
		if err := pool.QueryRow(ctx, `SELECT image_asset_id IS NULL FROM questions WHERE id = $1`, c.QuestionID(i)).Scan(&missing); err != nil {
			return err
		}
		if !missing {
			continue
		}
		data, err := triangle()
		if err != nil {
			return err
		}
		asset, err := images.Save(ctx, data, "segitiga.png", uuid.NullUUID{})
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, `UPDATE questions SET image_asset_id = $2 WHERE id = $1`, c.QuestionID(i), asset.ID); err != nil {
			return err
		}
	}
	return nil
}

// triangle menggambar segitiga siku-siku sederhana (alas:tinggi = 12:5).
func triangle() ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, 320, 160))
	for y := range 160 {
		for x := range 320 {
			img.Set(x, y, color.White)
		}
	}
	line := func(x0, y0, x1, y1 int) {
		const steps = 600
		for s := range steps + 1 {
			x, y := x0+(x1-x0)*s/steps, y0+(y1-y0)*s/steps
			for d := range 3 {
				img.Set(x+d, y, color.Black)
				img.Set(x, y+d, color.Black)
			}
		}
	}
	line(40, 130, 280, 130)
	line(40, 130, 40, 30)
	line(40, 30, 280, 130)
	line(40, 115, 55, 115)
	line(55, 115, 55, 130)
	var buf bytes.Buffer
	err := png.Encode(&buf, img)
	return buf.Bytes(), err
}
