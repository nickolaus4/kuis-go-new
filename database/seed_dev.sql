-- =====================================================================
-- MathSMP — data contoh KHUSUS DEVELOPMENT. JANGAN dijalankan di produksi.
--
-- Membuat akun:
--   admin@mathsmp.test   / AdminDev123!   (ADMIN)
--   siswa7@mathsmp.test  / SiswaDev123    (STUDENT, kelas 7)
--   siswa8@mathsmp.test  / SiswaDev123    (STUDENT, kelas 8)
--
-- Password di-hash dengan bcrypt (cost 12) memakai ekstensi pgcrypto, kompatibel
-- dengan hash yang dibuat backend Go. Aman dijalankan berulang (email yang sudah
-- ada dilewati). Butuh skema minimal versi 2 (tabel users).
-- =====================================================================

BEGIN;

CREATE EXTENSION IF NOT EXISTS pgcrypto;

INSERT INTO users (name, email, password_hash, role, grade_level, guardian_consent_at)
VALUES
  ('Admin Dev',     'admin@mathsmp.test',  crypt('AdminDev123!', gen_salt('bf', 12)), 'ADMIN',   NULL, NULL),
  ('Siswa Kelas 7', 'siswa7@mathsmp.test', crypt('SiswaDev123',  gen_salt('bf', 12)), 'STUDENT', 7,    now()),
  ('Siswa Kelas 8', 'siswa8@mathsmp.test', crypt('SiswaDev123',  gen_salt('bf', 12)), 'STUDENT', 8,    now())
ON CONFLICT (email) DO NOTHING;

COMMIT;

SELECT email, role, grade_level FROM users WHERE email LIKE '%@mathsmp.test' ORDER BY role, email;
