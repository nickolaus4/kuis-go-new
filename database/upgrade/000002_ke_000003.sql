-- =====================================================================
-- MathSMP — skema database (dibuat otomatis dari backend/migrations).
-- JANGAN diedit manual; jalankan `make db-export` untuk membuat ulang.
--
-- Upgrade dari versi 2 ke versi 3 (000003_grades_chapters).
-- Berisi:
--   000003_grades_chapters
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
  IF v IS DISTINCT FROM 2 THEN
    RAISE EXCEPTION 'File ini untuk database versi 2, versi saat ini: %.', coalesce(v::text, 'kosong');
  END IF;
END
$guard$;

-- ---------------------------------------------------------------------
-- 000003_grades_chapters
-- ---------------------------------------------------------------------
-- T-201: kelas dan bab.

CREATE TABLE grades (
  id         SMALLINT PRIMARY KEY CHECK (id IN (7, 8, 9)),
  name       TEXT NOT NULL,
  sort_order SMALLINT NOT NULL
);
INSERT INTO grades (id, name, sort_order) VALUES (7, 'Kelas 7', 1), (8, 'Kelas 8', 2), (9, 'Kelas 9', 3);

ALTER TABLE users ADD CONSTRAINT users_grade_fk FOREIGN KEY (grade_level) REFERENCES grades(id);

CREATE TABLE chapters (
  id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  grade_id         SMALLINT NOT NULL REFERENCES grades(id),
  title            TEXT NOT NULL CHECK (char_length(title) BETWEEN 3 AND 150),
  sort_order       INT NOT NULL DEFAULT 0,
  summary_md       TEXT NOT NULL DEFAULT '' CHECK (char_length(summary_md) <= 20000),
  youtube_video_id TEXT NULL CHECK (youtube_video_id ~ '^[A-Za-z0-9_-]{11}$'),
  is_published     BOOLEAN NOT NULL DEFAULT FALSE,
  archived_at      TIMESTAMPTZ NULL,
  created_by       UUID NULL REFERENCES users(id) ON DELETE SET NULL,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX chapters_grade_order_idx ON chapters(grade_id, sort_order) WHERE archived_at IS NULL;
CREATE TRIGGER chapters_set_updated_at BEFORE UPDATE ON chapters
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DELETE FROM schema_migrations;
INSERT INTO schema_migrations (version, dirty) VALUES (3, false);

COMMIT;
