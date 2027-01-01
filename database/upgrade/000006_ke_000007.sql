-- =====================================================================
-- MathSMP — skema database (dibuat otomatis dari backend/migrations).
-- JANGAN diedit manual; jalankan `make db-export` untuk membuat ulang.
--
-- Upgrade dari versi 6 ke versi 7 (000007_chapters_subchapters).
-- Berisi:
--   000007_chapters_subchapters
-- =====================================================================

BEGIN;

CREATE TABLE IF NOT EXISTS schema_migrations (
  version bigint NOT NULL PRIMARY KEY,
  dirty   boolean NOT NULL
);

DO $guard$
DECLARE v bigint;
BEGIN
  SELECT version INTO v FROM schema_migrations LIMIT 1;
  IF v IS DISTINCT FROM 6 THEN
    RAISE EXCEPTION 'File ini untuk database versi 6, versi saat ini: %.', coalesce(v::text, 'kosong');
  END IF;
END
$guard$;

-- ---------------------------------------------------------------------
-- 000007_chapters_subchapters
-- ---------------------------------------------------------------------
-- T-801: Bab berisi beberapa Subbab (ADR-016).
-- Unit konten lama (ringkasan, video, soal, latihan) = "subbab" -> tabel `subchapters`.
-- Tabel `chapters` yang baru = Bab (induk). Setiap bab lama dibungkus 1 bab baru (judul sama).

-- 1) Unit konten lama menjadi subbab (rename metadata saja; data & FK tetap).
ALTER TABLE chapters RENAME TO subchapters;
ALTER TABLE subchapters RENAME CONSTRAINT chapters_pkey TO subchapters_pkey;
ALTER TABLE subchapters RENAME CONSTRAINT chapters_created_by_fkey TO subchapters_created_by_fkey;
ALTER TABLE subchapters RENAME CONSTRAINT chapters_title_check TO subchapters_title_check;
ALTER TABLE subchapters RENAME CONSTRAINT chapters_summary_md_check TO subchapters_summary_md_check;
ALTER TABLE subchapters RENAME CONSTRAINT chapters_youtube_video_id_check TO subchapters_youtube_video_id_check;
ALTER INDEX chapters_grade_order_idx RENAME TO subchapters_grade_order_idx;
ALTER TRIGGER chapters_set_updated_at ON subchapters RENAME TO subchapters_set_updated_at;

ALTER TABLE questions RENAME COLUMN chapter_id TO subchapter_id;
ALTER TABLE questions RENAME CONSTRAINT questions_chapter_id_fkey TO questions_subchapter_id_fkey;
ALTER INDEX questions_chapter_idx RENAME TO questions_subchapter_idx;

ALTER TABLE quiz_attempts RENAME COLUMN chapter_id TO subchapter_id;
ALTER TABLE quiz_attempts RENAME CONSTRAINT quiz_attempts_chapter_id_fkey TO quiz_attempts_subchapter_id_fkey;
ALTER INDEX quiz_attempts_user_chapter_idx RENAME TO quiz_attempts_user_subchapter_idx;

ALTER TABLE user_chapter_progress RENAME TO user_subchapter_progress;
ALTER TABLE user_subchapter_progress RENAME COLUMN chapter_id TO subchapter_id;
ALTER TABLE user_subchapter_progress RENAME CONSTRAINT user_chapter_progress_pkey TO user_subchapter_progress_pkey;
ALTER TABLE user_subchapter_progress RENAME CONSTRAINT user_chapter_progress_user_id_fkey TO user_subchapter_progress_user_id_fkey;
ALTER TABLE user_subchapter_progress RENAME CONSTRAINT user_chapter_progress_chapter_id_fkey TO user_subchapter_progress_subchapter_id_fkey;

-- 2) Bab (induk).
CREATE TABLE chapters (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  grade_id       SMALLINT NOT NULL REFERENCES grades(id),
  title          TEXT NOT NULL CHECK (char_length(title) BETWEEN 3 AND 150),
  description_md TEXT NOT NULL DEFAULT '' CHECK (char_length(description_md) <= 5000),
  sort_order     INT NOT NULL DEFAULT 0,
  is_published   BOOLEAN NOT NULL DEFAULT FALSE,
  archived_at    TIMESTAMPTZ NULL,
  created_by     UUID NULL REFERENCES users(id) ON DELETE SET NULL,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX chapters_grade_order_idx ON chapters(grade_id, sort_order) WHERE archived_at IS NULL;
CREATE TRIGGER chapters_set_updated_at BEFORE UPDATE ON chapters
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- 3) Backfill: 1 bab baru per subbab lama (id baru; pemetaan lewat kolom sementara).
ALTER TABLE chapters ADD COLUMN legacy_subchapter_id UUID;
INSERT INTO chapters (grade_id, title, sort_order, is_published, archived_at, created_by, created_at, updated_at, legacy_subchapter_id)
SELECT grade_id, title, sort_order, is_published, archived_at, created_by, created_at, updated_at, id
FROM subchapters;

ALTER TABLE subchapters ADD COLUMN chapter_id UUID NULL REFERENCES chapters(id) ON DELETE RESTRICT;
-- updated_at subbab tidak boleh ikut berubah karena backfill.
ALTER TABLE subchapters DISABLE TRIGGER subchapters_set_updated_at;
UPDATE subchapters s SET chapter_id = c.id, sort_order = 1
FROM chapters c WHERE c.legacy_subchapter_id = s.id;
ALTER TABLE subchapters ENABLE TRIGGER subchapters_set_updated_at;
ALTER TABLE subchapters ALTER COLUMN chapter_id SET NOT NULL;
ALTER TABLE chapters DROP COLUMN legacy_subchapter_id;

-- 4) Kelas kini diturunkan dari bab (ikut menghapus FK & index grade lama).
ALTER TABLE subchapters DROP COLUMN grade_id;
CREATE INDEX subchapters_chapter_order_idx ON subchapters(chapter_id, sort_order) WHERE archived_at IS NULL;

-- 5) Pengaturan latihan per subbab.
ALTER TABLE subchapters
  ADD COLUMN practice_time_limit_minutes SMALLINT NOT NULL DEFAULT 0
    CHECK (practice_time_limit_minutes BETWEEN 0 AND 180),
  ADD COLUMN reveal_answers BOOLEAN NOT NULL DEFAULT TRUE;

DELETE FROM schema_migrations;
INSERT INTO schema_migrations (version, dirty) VALUES (7, false);

COMMIT;
