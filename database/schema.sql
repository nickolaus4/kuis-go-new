-- =====================================================================
-- MathSMP — skema database (dibuat otomatis dari backend/migrations).
-- JANGAN diedit manual; jalankan `make db-export` untuk membuat ulang.
--
-- Untuk database KOSONG. Hasil: versi migrasi 7 (000007_chapters_subchapters).
-- Berisi:
--   000001_init
--   000002_users_sessions
--   000003_grades_chapters
--   000004_media_questions
--   000005_practice
--   000006_premium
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

-- ---------------------------------------------------------------------
-- 000005_practice
-- ---------------------------------------------------------------------
-- T-501: sesi latihan, jawaban, dan rekap progres per bab.
CREATE TABLE quiz_attempts (
  id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id            UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  chapter_id         UUID NOT NULL REFERENCES chapters(id),
  difficulty_mode    TEXT NOT NULL CHECK (difficulty_mode IN ('EASY','MEDIUM','HOTS','MIXED')),
  status             TEXT NOT NULL DEFAULT 'IN_PROGRESS' CHECK (status IN ('IN_PROGRESS','SUBMITTED')),
  total_questions    SMALLINT NOT NULL CHECK (total_questions BETWEEN 1 AND 50),
  correct_count      SMALLINT NULL,
  score              SMALLINT NULL CHECK (score BETWEEN 0 AND 100),
  time_limit_seconds INT NULL CHECK (time_limit_seconds > 0),
  started_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  expires_at         TIMESTAMPTZ NULL,
  completed_at       TIMESTAMPTZ NULL,
  CONSTRAINT quiz_attempts_submitted_chk CHECK (
    (status = 'SUBMITTED') = (completed_at IS NOT NULL AND score IS NOT NULL AND correct_count IS NOT NULL)
  )
);
CREATE INDEX quiz_attempts_user_chapter_idx ON quiz_attempts(user_id, chapter_id, started_at DESC);
CREATE INDEX quiz_attempts_user_completed_idx ON quiz_attempts(user_id, completed_at DESC) WHERE status = 'SUBMITTED';

CREATE TABLE attempt_answers (
  attempt_id         UUID NOT NULL REFERENCES quiz_attempts(id) ON DELETE CASCADE,
  question_id        UUID NOT NULL REFERENCES questions(id),
  position           SMALLINT NOT NULL,
  selected_option_id UUID NULL REFERENCES question_options(id) ON DELETE RESTRICT,
  is_correct         BOOLEAN NULL,
  answered_at        TIMESTAMPTZ NULL,
  PRIMARY KEY (attempt_id, question_id),
  CONSTRAINT attempt_answers_position_uq UNIQUE (attempt_id, position)
);
CREATE INDEX attempt_answers_question_idx ON attempt_answers(question_id);
CREATE INDEX attempt_answers_option_idx ON attempt_answers(selected_option_id);

CREATE TABLE user_chapter_progress (
  user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  chapter_id      UUID NOT NULL REFERENCES chapters(id),
  best_score      SMALLINT NOT NULL,
  last_score      SMALLINT NOT NULL,
  attempts_count  INT NOT NULL,
  total_correct   INT NOT NULL,
  total_answered  INT NOT NULL,
  accuracy_pct    NUMERIC(5,2) NOT NULL,
  last_attempt_at TIMESTAMPTZ NOT NULL,
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, chapter_id)
);

-- ---------------------------------------------------------------------
-- 000006_premium
-- ---------------------------------------------------------------------
-- T-603: bab premium & akses premium manual.
ALTER TABLE chapters ADD COLUMN is_premium BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE premium_grants (
  id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  starts_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  ends_at    TIMESTAMPTZ NOT NULL,
  note       TEXT NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
  granted_by UUID NULL REFERENCES users(id) ON DELETE SET NULL,
  revoked_at TIMESTAMPTZ NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT premium_grants_period_chk CHECK (ends_at > starts_at)
);
CREATE INDEX premium_grants_user_idx ON premium_grants(user_id, ends_at) WHERE revoked_at IS NULL;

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
