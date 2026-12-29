-- =====================================================================
-- MathSMP — skema database (dibuat otomatis dari backend/migrations).
-- JANGAN diedit manual; jalankan `make db-export` untuk membuat ulang.
--
-- Untuk database KOSONG. Hasil: versi migrasi 3 (000003_grades_chapters).
-- Berisi:
--   000001_init
--   000002_users_sessions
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

DELETE FROM schema_migrations;
INSERT INTO schema_migrations (version, dirty) VALUES (3, false);

COMMIT;
