# Log Progres

Format entri: `## YYYY-MM-DD · T-xxx · judul` → **Perubahan** / **Test** / **Catatan**.

---

## 2026-12-13 · T-001 s.d. T-006 · Setup awal (Fase 0)

**Perubahan**

- T-001: struktur repo, `.gitignore`, `.editorconfig`, `Makefile`, `.env.example`, `docs/*`.
- T-002: `infra/docker-compose.yml` (PostgreSQL 18.7 + SeaweedFS 4.57, profile `app`), init DB `_test`,
  `infra/scripts/render-s3-config.sh`.
- T-003: Go API — config tervalidasi, logger slog, pgx pool + retry, klien S3 + `EnsureBucket`,
  `/healthz`, `/readyz`, graceful shutdown.
- T-004: `internal/httpx` — envelope respons/error, `AppError`, binding JSON ketat + pesan validasi
  Bahasa Indonesia, middleware RequestID/AccessLog/Recovery/ErrorHandler/SecurityHeaders/OriginCheck/DrainBody.
- T-005: runner migrasi internal (ADR-001), `manage migrate up|down|status|force|new`, migrasi
  `000001_init`, sqlc (`queries/health.sql`), `db.WithTx`, harness `testutil`, `.golangci.yml`.
- T-006: Next.js 16.5.1 + Tailwind v4, rewrites `/api/v1`, `apiFetch`/`serverFetch`/`ApiError`,
  Vitest, Playwright (desktop + Pixel 7), halaman status sistem, Dockerfile standalone.

**Test yang sudah dijalankan (lingkungan pembuat paket)**

| Pemeriksaan | Hasil |
|---|---|
| `go build ./...`, `go vet ./...` | ✓ |
| `golangci-lint run ./...` | ✓ 0 issues |
| `go test -race -p 1 ./...` terhadap PostgreSQL nyata (16) | ✓ config, httpx, storage, server, db, migrate |
| Harness test dijalankan 2× berturut-turut | ✓ idempoten |
| Pengaman: `TEST_DATABASE_URL` kosong / bukan `_test` | ✓ test gagal dengan pesan jelas |
| `manage migrate up/up/down/up/force/new` | ✓ sesuai harapan |
| Binary API: `/healthz` 200, `/readyz` 200 → 503 saat storage mati → 200 setelah pulih tanpa restart | ✓ |
| 404 JSON + `X-Request-ID`, Origin asing → 403, SIGTERM → `shutdown complete` exit 0 | ✓ |
| `pnpm lint`, `pnpm typecheck`, `pnpm test` (10 test), `pnpm build` | ✓ |
| Next.js produksi + Go API: halaman `/` "Siap", rewrite 404 JSON, Origin check lewat proxy | ✓ |
| Upload multipart 0,1 / 4 / 5,9 MB lewat proxy Next.js → status asli (bukan 500) | ✓ (setelah ADR-004) |
| Playwright smoke (6 test: desktop + mobile) | ✓ |
| `docker compose config` (mode infra & profile app), validasi variabel wajib | ✓ |
| `make help/env/infra-init`, validasi kunci S3 | ✓ |
| Ekstrak paket ke folder baru → `pnpm install --frozen-lockfile`, lint, typecheck, test, build | ✓ (`typecheck` menjalankan `next typegen` dulu agar tipe global seperti `LayoutProps` tersedia di clone bersih) |
| Backend dari folder ekstrak: build, vet, unit test | ✓ |

**Belum diverifikasi — WAJIB dicek di mesin Anda sebelum T-101**

Lingkungan pembuat paket tidak dapat menjalankan Docker daemon, mengunduh image Docker, maupun
mengunduh modul Go dari `proxy.golang.org`. Karena itu:

- [ ] `make infra-up` → `postgres` & `seaweedfs` **healthy**; database `mathsmp_test` terbentuk.
- [ ] Backend terhadap **SeaweedFS asli**: bucket `mathsmp-media` dibuat otomatis, `/readyz` storage `ok`.
      (Di lingkungan pembuat paket, S3 diwakili stub lokal.)
- [ ] `make setup` (menghasilkan `backend/go.sum` — commit file ini) lalu `make check` hijau dengan
      **Go 1.27** dan versi dependensi yang di-pin (gin v1.12.0, pgx v5.13.0, minio-go v7.4.1).
      Kode sudah dikompilasi & dites dengan Go 1.24 terhadap gin v1.11.0, pgx v5.8.0, minio-go v7.0.98
      (API yang dipakai sama).
- [ ] `make up` (profile `app`): build image backend & frontend, `migrate` exit 0, http://localhost:3000 "Siap".
- [ ] `make e2e` setelah `pnpm --dir frontend exec playwright install --with-deps chromium`.
- [ ] Data PostgreSQL tetap ada setelah `make infra-down && make infra-up`.

**Catatan**

- Test integrasi dijalankan pada PostgreSQL 16 (SQL yang dipakai kompatibel dengan 18).

---

## 2026-12-29 · T-101 s.d. T-106 · Pemulihan kode Fase 1

**Perubahan**

- Kode berikut tidak ada di repo dan ditulis ulang dari PLAN: migrasi `000002`, query users/sessions,
  `internal/auth`, `manage admin`, `manage migrate export`, `frontend/src/lib/{auth,validation,cn.ts,format.ts}`.
  Halaman & komponen UI Fase 1 sudah ada sebelumnya.
- `sqlc.yaml`: override `timestamptz` diperbaiki (sebelumnya tidak berlaku).
- `apiFetch`: 401 `UNAUTHENTICATED` di luar `/auth/*` → halaman login dengan `next`.
- `.env` & `infra/seaweedfs/s3.json` lokal dibuat (tidak di-commit).

**Test (Windows, tanpa make; Go 1.27.0, Node 24.18.0, PostgreSQL 18.7, SeaweedFS 4.57)**

| Pemeriksaan | Hasil |
|---|---|
| `go vet`, `go test -p 1 ./...` (tanpa `-race`) | ✓ |
| `golangci-lint` (image `latest`) | ✓ 0 issues (setelah `nolint` gosec di `healthcheck`) |
| `pnpm typecheck`, `lint` (0 error, 1 warning disengaja), `test` (20), `build` | ✓ |
| `/readyz` database & storage `ok` (SeaweedFS asli) | ✓ |
| Smoke: guard 307 + `next`, `/dev/ui` 404, register 201 lewat proxy, `/belajar` tampil nama, konten admin tidak bocor, `admin create/list` | ✓ |

## 2026-12-29 · T-201 · Tabel `grades` & `chapters`

**Perubahan** — migrasi `000003_grades_chapters`, `queries/chapters.sql`, kode sqlc,
`database/{schema,rollback}.sql`, `database/upgrade/000002_ke_000003.sql`.

**Test** — migrasi `up → down (3) → up` ✓; `grades` = 7, 8, 9 ✓; FK kelas 10, check video ID,
`grade_level=6`, trigger `updated_at` diuji di `internal/auth/auth_test.go` (`TestSchemaConstraints`).

**Belum diverifikasi**

- [ ] `make check` utuh & `go test -race` (make/CGO tidak ada di mesin ini).
- [ ] `make up` (profile `app`), `make e2e`, data tetap ada setelah `infra-down/up`.
- [ ] Skenario Playwright T-105/T-106 (login salah, logout + tombol Back, submit ganda, mobile 360 px).
- [ ] CLI `admin reset-password` dan prompt password interaktif (logika reset sudah diuji di Go).
- [ ] File `database/*.sql` hasil export belum dijalankan dengan `psql`.
- [ ] Commit (ditangani pemilik repo).


## 2026-12-30 - T-202 & T-203

**Perubahan** - migrasi `000004_media_questions`, `queries/{media,questions}.sql`, kode sqlc, `database/{schema,rollback}.sql`, `upgrade/000003_ke_000004.sql`; `internal/youtube`, `testdata/youtube_cases.json`.

**Test** - `go build`, `go vet`, `go test -p 1 ./...`, fuzz 30 detik, `golangci-lint` (0 issues), frontend `typecheck`/`test` (20)/`lint` (0 error, 1 warning lama): lulus. `schema.sql` -> `rollback.sql` -> `schema.sql` lewat `psql`: lulus.

**Catatan / belum diverifikasi** - `make check` utuh, `-race`, file `upgrade/000003_ke_000004.sql` via `psql`. Commit ditangani pemilik repo. (`-race` dan file upgrade sudah diverifikasi pada entri T-204 & T-205.)

## 2026-12-30 - T-204 & T-205

**Perubahan**

- T-204: `internal/media` (`POST /api/v1/admin/media`, `GET /api/v1/media/{id}`), dependensi `golang.org/x/image` v0.49.0 (ikut menaikkan `x/sync`, `x/text`).
- T-205: `internal/content` (CRUD, terbit, urutkan, arsip, pulihkan bab); query `LockChapterWrites`, `CountQuestionsByChapter` kini untuk banyak bab; kode `PUBLISH_REQUIREMENTS_NOT_MET`.
- Perbaikan kode Fase 1: hash bcrypt dipindah ke luar timeout query (`internal/auth`). Sebelumnya register/CreateAdmin gagal timeout di bawah `-race`.
- `docs/api.md`, `docs/DECISIONS.md` (ADR-008), `docs/PLAN.md` dicentang.

**Test**

| Pemeriksaan | Hasil |
|---|---|
| `go build`, `go test -p 1 ./...` (Go 1.27.0) | lulus |
| `go test -p 1 -race ./...` (container `golang:1.27`) | lulus |
| `golangci-lint` (image `latest`) | 0 issues |
| Frontend `lint`, `typecheck`, `test` (20) | lulus |
| Smoke: SeaweedFS asli + proxy Next.js (dev): login, unggah PNG, unduh, berkas 6 MB | 200, 201/data, 200 `image/png`, 413 |
| `psql`: `schema.sql` -> `rollback.sql` -> `schema.sql` | exit 0 |
| `psql`: `upgrade/000003_ke_000004.sql` dari kondisi versi 3 (simulasi: 3 tabel dihapus) | exit 0, versi 4, 3 tabel |

**Catatan / belum diverifikasi**

- `make check` utuh tidak dijalankan (tanpa `make`); langkah-langkahnya dijalankan terpisah.
- WEBP disimpan beserta metadata; orientasi EXIF JPEG tidak diterapkan.
- Smoke test membuat akun `smoke@contoh.id` dan satu gambar di database `mathsmp_test` (dikosongkan oleh test berikutnya); bucket sementara `mathsmp-smoke` sudah dihapus.
- T-101 s.d. T-106 dan T-201 belum dicentang di PLAN (ada butir yang belum diverifikasi di atas).
- Commit ditangani pemilik repo. Berikutnya: T-206.
