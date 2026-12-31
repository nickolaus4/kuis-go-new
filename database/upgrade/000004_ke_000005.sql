-- =====================================================================
-- MathSMP — skema database (dibuat otomatis dari backend/migrations).
-- JANGAN diedit manual; jalankan `make db-export` untuk membuat ulang.
--
-- Upgrade dari versi 4 ke versi 5 (000005_practice).
-- Berisi:
--   000005_practice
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
  IF v IS DISTINCT FROM 4 THEN
    RAISE EXCEPTION 'File ini untuk database versi 4, versi saat ini: %.', coalesce(v::text, 'kosong');
  END IF;
END
$guard$;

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

DELETE FROM schema_migrations;
INSERT INTO schema_migrations (version, dirty) VALUES (5, false);

COMMIT;
