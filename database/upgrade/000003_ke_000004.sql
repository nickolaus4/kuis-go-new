-- =====================================================================
-- MathSMP — skema database (dibuat otomatis dari backend/migrations).
-- JANGAN diedit manual; jalankan `make db-export` untuk membuat ulang.
--
-- Upgrade dari versi 3 ke versi 4 (000004_media_questions).
-- Berisi:
--   000004_media_questions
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
  IF v IS DISTINCT FROM 3 THEN
    RAISE EXCEPTION 'File ini untuk database versi 3, versi saat ini: %.', coalesce(v::text, 'kosong');
  END IF;
END
$guard$;

-- ---------------------------------------------------------------------
-- 000004_media_questions
-- ---------------------------------------------------------------------
-- T-202: media, soal, dan opsi jawaban.

CREATE TABLE media_assets (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  storage_key       TEXT NOT NULL UNIQUE,
  original_filename TEXT NOT NULL CHECK (char_length(original_filename) <= 255),
  mime_type         TEXT NOT NULL CHECK (mime_type IN ('image/png','image/jpeg','image/webp')),
  size_bytes        INT NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 5242880),
  width             INT NULL,
  height            INT NULL,
  sha256            TEXT NOT NULL,
  uploaded_by       UUID NULL REFERENCES users(id) ON DELETE SET NULL,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE questions (
  id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  chapter_id             UUID NOT NULL REFERENCES chapters(id) ON DELETE RESTRICT,
  difficulty             TEXT NOT NULL CHECK (difficulty IN ('EASY','MEDIUM','HOTS')),
  question_md            TEXT NOT NULL CHECK (char_length(question_md) BETWEEN 1 AND 10000),
  image_asset_id         UUID NULL REFERENCES media_assets(id) ON DELETE SET NULL,
  explanation_md         TEXT NOT NULL DEFAULT '' CHECK (char_length(explanation_md) <= 20000),
  explanation_youtube_id TEXT NULL CHECK (explanation_youtube_id ~ '^[A-Za-z0-9_-]{11}$'),
  sort_order             INT NOT NULL DEFAULT 0,
  is_published           BOOLEAN NOT NULL DEFAULT FALSE,
  archived_at            TIMESTAMPTZ NULL,
  created_by             UUID NULL REFERENCES users(id) ON DELETE SET NULL,
  created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at             TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX questions_chapter_idx ON questions(chapter_id, difficulty);
CREATE INDEX questions_active_idx ON questions(chapter_id, difficulty)
  WHERE is_published AND archived_at IS NULL;
CREATE TRIGGER questions_set_updated_at BEFORE UPDATE ON questions
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE question_options (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
  position    SMALLINT NOT NULL CHECK (position BETWEEN 1 AND 5),
  content_md  TEXT NOT NULL CHECK (char_length(content_md) BETWEEN 1 AND 2000),
  is_correct  BOOLEAN NOT NULL DEFAULT FALSE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT question_options_position_uq UNIQUE (question_id, position) DEFERRABLE INITIALLY DEFERRED
);
CREATE UNIQUE INDEX question_options_one_correct_uq ON question_options(question_id) WHERE is_correct;
CREATE TRIGGER question_options_set_updated_at BEFORE UPDATE ON question_options
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

DELETE FROM schema_migrations;
INSERT INTO schema_migrations (version, dirty) VALUES (4, false);

COMMIT;
