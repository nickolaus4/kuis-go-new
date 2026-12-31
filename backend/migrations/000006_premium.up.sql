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
