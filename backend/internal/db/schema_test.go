package db

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/migrate"
	"mathsmp/backend/internal/testutil"
	"mathsmp/backend/migrations"
)

func TestQuestionSchema(t *testing.T) {
	ctx := context.Background()
	pool := testutil.NewTestDB(t)

	// up → down → up
	ms, err := migrate.Load(migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	r := migrate.New(pool, ms)
	if _, err := r.Down(ctx, len(ms)); err != nil {
		t.Fatalf("down: %v", err)
	}
	if _, err := r.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	testutil.TruncateAll(t, pool)

	// wantCode kosong = harus sukses.
	exec := func(name, sql string, wantCodes ...string) {
		t.Helper()
		_, err := pool.Exec(ctx, sql)
		var pgErr *pgconn.PgError
		if len(wantCodes) == 0 {
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		} else if !errors.As(err, &pgErr) || !slices.Contains(wantCodes, pgErr.Code) {
			t.Fatalf("%s: %v, ingin kode %v", name, err, wantCodes)
		}
	}

	exec("seed", `
		INSERT INTO chapters (grade_id, title) VALUES (7, 'Aljabar');
		INSERT INTO media_assets (storage_key, original_filename, mime_type, size_bytes, sha256) VALUES ('k', 'a.png', 'image/png', 10, 'x');
		INSERT INTO subchapters (chapter_id, title) SELECT id, 'Subbab' FROM chapters;
		INSERT INTO questions (subchapter_id, difficulty, question_md, image_asset_id)
		  SELECT s.id, 'EASY', 'Soal', m.id FROM subchapters s, media_assets m;
		INSERT INTO question_options (question_id, position, content_md, is_correct)
		  SELECT id, p, 'opsi', p = 1 FROM questions, generate_series(1, 2) p;`)

	exec("dua kunci", "UPDATE question_options SET is_correct = TRUE", "23505")
	exec("posisi 6", "UPDATE question_options SET position = 6 WHERE position = 2", "23514")
	exec("posisi ganda", "UPDATE question_options SET position = 1 WHERE position = 2", "23505")
	// Dua statement dalam satu transaksi implisit: hanya lolos jika constraint deferred.
	exec("tukar posisi", `
		UPDATE question_options SET position = 2 WHERE content_md = 'opsi' AND is_correct;
		UPDATE question_options SET position = 1 WHERE NOT is_correct;`)
	exec("svg", "UPDATE media_assets SET mime_type = 'image/svg+xml'", "23514")
	exec("terlalu besar", "UPDATE media_assets SET size_bytes = 6000000", "23514")
	// PostgreSQL 18 memakai 23001 untuk ON DELETE RESTRICT, versi lama 23503.
	exec("hapus bab berisi soal", "DELETE FROM subchapters", "23001", "23503")

	q := sqlcdb.New(pool)
	rows, err := q.ListQuestionsAdmin(ctx, sqlcdb.ListQuestionsAdminParams{Status: "active", RowLimit: 10})
	if err != nil || len(rows) != 1 || rows[0].Total != 1 {
		t.Fatalf("ListQuestionsAdmin = %+v, %v", rows, err)
	}

	exec("hapus media", "DELETE FROM media_assets")
	exec("gambar NULL", `DO $$ BEGIN
		IF EXISTS (SELECT 1 FROM questions WHERE image_asset_id IS NOT NULL) THEN RAISE EXCEPTION 'masih terisi'; END IF;
	END $$`)
	exec("hapus soal", "DELETE FROM questions")
	exec("opsi ikut terhapus", `DO $$ BEGIN
		IF EXISTS (SELECT 1 FROM question_options) THEN RAISE EXCEPTION 'opsi tersisa'; END IF;
	END $$`)
}
