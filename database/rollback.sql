-- =====================================================================
-- MathSMP — ROLLBACK penuh: menghapus SEMUA tabel & data aplikasi.
-- Dibuat otomatis dari backend/migrations (`make db-export`).
-- Hanya berjalan jika database berada di versi 4 (000004_media_questions).
-- =====================================================================

BEGIN;

DO $guard$
DECLARE v bigint;
BEGIN
  SELECT version INTO v FROM schema_migrations LIMIT 1;
  IF v IS DISTINCT FROM 4 THEN
    RAISE EXCEPTION 'File ini untuk database versi 4, versi saat ini: %.', coalesce(v::text, 'kosong');
  END IF;
END
$guard$;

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
