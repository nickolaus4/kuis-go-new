-- =====================================================================
-- MathSMP — skema database (dibuat otomatis dari backend/migrations).
-- JANGAN diedit manual; jalankan `make db-export` untuk membuat ulang.
--
-- Untuk database KOSONG. Hasil: versi migrasi 4 (000004_media_questions).
-- Berisi:
--   000001_init
--   000002_users_sessions
--   000003_grades_chapters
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
  IF v IS NOT NULL THEN
    RAISE EXCEPTION 'Database sudah berisi migrasi (versi %). File ini hanya untuk database kosong; gunakan file upgrade atau `make migrate-up`.', v;
  END IF;
END
$guard$;

-- ---------------------------------------------------------------------
-- 000001_init
-- ---------------------------------------------------------------------
-- Fungsi trigger untuk mengisi kolom updated_at secara otomatis.
-- Pemakaian: CREATE TRIGGER <tabel>_set_updated_at BEFORE UPDATE ON <tabel>
--            FOR EACH ROW EXECUTE FUNCTION set_updated_at();
CREATE OR REPLACE FUNCTION set_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$$;

-- ---------------------------------------------------------------------
-- 000002_users_sessions
-- ---------------------------------------------------------------------
-- T-101: akun pengguna (siswa & admin) dan sesi login.

CREATE TABLE users (
  id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name                TEXT NOT NULL CHECK (char_length(name) BETWEEN 2 AND 100),
  -- Email selalu disimpan dalam huruf kecil (dinormalisasi oleh aplikasi).
  email               TEXT NOT NULL CHECK (email = lower(email) AND char_length(email) <= 254),
  password_hash       TEXT NOT NULL,
  role                TEXT NOT NULL CHECK (role IN ('STUDENT', 'ADMIN')),
  grade_level         SMALLINT NULL CHECK (grade_level IN (7, 8, 9)),
  is_active           BOOLEAN NOT NULL DEFAULT TRUE,
  -- Waktu persetujuan orang tua/wali saat registrasi siswa (UU PDP Pasal 25).
  guardian_consent_at TIMESTAMPTZ NULL,
  last_login_at       TIMESTAMPTZ NULL,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT users_email_key UNIQUE (email),
  CONSTRAINT users_student_grade_chk CHECK (role <> 'STUDENT' OR grade_level IS NOT NULL)
);

CREATE TRIGGER users_set_updated_at BEFORE UPDATE ON users
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE sessions (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  -- SHA-256 dari token cookie. Token asli tidak pernah disimpan.
  token_hash   BYTEA NOT NULL,
  expires_at   TIMESTAMPTZ NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  user_agent   TEXT NULL,
  ip_address   INET NULL,
  CONSTRAINT sessions_token_hash_key UNIQUE (token_hash)
);

CREATE INDEX sessions_user_id_idx ON sessions(user_id);
CREATE INDEX sessions_expires_at_idx ON sessions(expires_at);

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
