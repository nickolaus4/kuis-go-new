-- =====================================================================
-- MathSMP — skema database (dibuat otomatis dari backend/migrations).
-- JANGAN diedit manual; jalankan `make db-export` untuk membuat ulang.
--
-- Upgrade dari versi 5 ke versi 6 (000006_premium).
-- Berisi:
--   000006_premium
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
  IF v IS DISTINCT FROM 5 THEN
    RAISE EXCEPTION 'File ini untuk database versi 5, versi saat ini: %.', coalesce(v::text, 'kosong');
  END IF;
END
$guard$;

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

DELETE FROM schema_migrations;
INSERT INTO schema_migrations (version, dirty) VALUES (6, false);

COMMIT;
