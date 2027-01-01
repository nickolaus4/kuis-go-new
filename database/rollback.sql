-- =====================================================================
-- MathSMP — ROLLBACK penuh: menghapus SEMUA tabel & data aplikasi.
-- Dibuat otomatis dari backend/migrations (`make db-export`).
-- Hanya berjalan jika database berada di versi 7 (000007_chapters_subchapters).
-- =====================================================================

BEGIN;

DO $guard$
DECLARE v bigint;
BEGIN
  SELECT version INTO v FROM schema_migrations LIMIT 1;
  IF v IS DISTINCT FROM 7 THEN
    RAISE EXCEPTION 'File ini untuk database versi 7, versi saat ini: %.', coalesce(v::text, 'kosong');
  END IF;
END
$guard$;

-- 000007_chapters_subchapters (down)
-- Kembali ke struktur v6. Pengelompokan bab (judul/deskripsi bab, urutan subbab) HILANG:
-- setiap subbab kembali menjadi bab tersendiri di kelas bab induknya.
ALTER TABLE subchapters ADD COLUMN grade_id SMALLINT NULL REFERENCES grades(id);
ALTER TABLE subchapters DISABLE TRIGGER subchapters_set_updated_at;
UPDATE subchapters s
SET grade_id     = x.grade_id,
    sort_order   = x.rn,
    is_published = s.is_published AND x.bab_visible,
    archived_at  = COALESCE(s.archived_at, x.bab_archived_at)
FROM (
  SELECT s2.id, c.grade_id, c.is_published AND c.archived_at IS NULL AS bab_visible, c.archived_at AS bab_archived_at,
         row_number() OVER (PARTITION BY c.grade_id ORDER BY c.sort_order, s2.sort_order, s2.created_at, s2.id) AS rn
  FROM subchapters s2 JOIN chapters c ON c.id = s2.chapter_id
) x
WHERE x.id = s.id;
ALTER TABLE subchapters ENABLE TRIGGER subchapters_set_updated_at;
ALTER TABLE subchapters ALTER COLUMN grade_id SET NOT NULL;

ALTER TABLE subchapters DROP COLUMN reveal_answers, DROP COLUMN practice_time_limit_minutes;
ALTER TABLE subchapters DROP COLUMN chapter_id;
DROP TABLE chapters;

ALTER TABLE subchapters RENAME TO chapters;
ALTER TABLE chapters RENAME CONSTRAINT subchapters_pkey TO chapters_pkey;
ALTER TABLE chapters RENAME CONSTRAINT subchapters_created_by_fkey TO chapters_created_by_fkey;
ALTER TABLE chapters RENAME CONSTRAINT subchapters_grade_id_fkey TO chapters_grade_id_fkey;
ALTER TABLE chapters RENAME CONSTRAINT subchapters_title_check TO chapters_title_check;
ALTER TABLE chapters RENAME CONSTRAINT subchapters_summary_md_check TO chapters_summary_md_check;
ALTER TABLE chapters RENAME CONSTRAINT subchapters_youtube_video_id_check TO chapters_youtube_video_id_check;
ALTER TRIGGER subchapters_set_updated_at ON chapters RENAME TO chapters_set_updated_at;
CREATE INDEX chapters_grade_order_idx ON chapters(grade_id, sort_order) WHERE archived_at IS NULL;

ALTER TABLE questions RENAME COLUMN subchapter_id TO chapter_id;
ALTER TABLE questions RENAME CONSTRAINT questions_subchapter_id_fkey TO questions_chapter_id_fkey;
ALTER INDEX questions_subchapter_idx RENAME TO questions_chapter_idx;

ALTER TABLE quiz_attempts RENAME COLUMN subchapter_id TO chapter_id;
ALTER TABLE quiz_attempts RENAME CONSTRAINT quiz_attempts_subchapter_id_fkey TO quiz_attempts_chapter_id_fkey;
ALTER INDEX quiz_attempts_user_subchapter_idx RENAME TO quiz_attempts_user_chapter_idx;

ALTER TABLE user_subchapter_progress RENAME TO user_chapter_progress;
ALTER TABLE user_chapter_progress RENAME COLUMN subchapter_id TO chapter_id;
ALTER TABLE user_chapter_progress RENAME CONSTRAINT user_subchapter_progress_pkey TO user_chapter_progress_pkey;
ALTER TABLE user_chapter_progress RENAME CONSTRAINT user_subchapter_progress_user_id_fkey TO user_chapter_progress_user_id_fkey;
ALTER TABLE user_chapter_progress RENAME CONSTRAINT user_subchapter_progress_subchapter_id_fkey TO user_chapter_progress_chapter_id_fkey;

-- 000006_premium (down)
DROP TABLE IF EXISTS premium_grants;
ALTER TABLE chapters DROP COLUMN IF EXISTS is_premium;

-- 000005_practice (down)
DROP TABLE IF EXISTS user_chapter_progress;
DROP TABLE IF EXISTS attempt_answers;
DROP TABLE IF EXISTS quiz_attempts;

-- 000004_media_questions (down)
DROP TABLE question_options;
DROP TABLE questions;
DROP TABLE media_assets;

-- 000003_grades_chapters (down)
DROP TABLE chapters;
ALTER TABLE users DROP CONSTRAINT users_grade_fk;
DROP TABLE grades;

-- 000002_users_sessions (down)
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;

-- 000001_init (down)
DROP FUNCTION IF EXISTS set_updated_at();

DELETE FROM schema_migrations;

COMMIT;
