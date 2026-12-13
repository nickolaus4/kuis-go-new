-- =====================================================================
-- MathSMP — ROLLBACK penuh: menghapus SEMUA tabel & data aplikasi.
-- Dibuat otomatis dari backend/migrations (`make db-export`).
-- Hanya berjalan jika database berada di versi 2 (000002_users_sessions).
-- =====================================================================

BEGIN;

DO $guard$
DECLARE v bigint;
BEGIN
  SELECT version INTO v FROM schema_migrations LIMIT 1;
  IF v IS DISTINCT FROM 2 THEN
    RAISE EXCEPTION 'File ini untuk database versi 2, versi saat ini: %.', coalesce(v::text, 'kosong');
  END IF;
END
$guard$;

-- 000002_users_sessions (down)
DROP TABLE IF EXISTS sessions;
DROP TABLE IF EXISTS users;

-- 000001_init (down)
DROP FUNCTION IF EXISTS set_updated_at();

DELETE FROM schema_migrations;

COMMIT;
