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
