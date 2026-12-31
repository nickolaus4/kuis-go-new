-- =====================================================================
-- MathSMP — ROLLBACK penuh: menghapus SEMUA tabel & data aplikasi.
-- Dibuat otomatis dari backend/migrations (`make db-export`).
-- Hanya berjalan jika database berada di versi 6 (000006_premium).
-- =====================================================================

BEGIN;

DO $guard$
DECLARE v bigint;
BEGIN
  SELECT version INTO v FROM schema_migrations LIMIT 1;
  IF v IS DISTINCT FROM 6 THEN
    RAISE EXCEPTION 'File ini untuk database versi 6, versi saat ini: %.', coalesce(v::text, 'kosong');
  END IF;
END
$guard$;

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
