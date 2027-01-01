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

## 2026-12-30 · T-206 · CRUD admin soal & opsi

**Perubahan** — `internal/content/questions_*.go`; `ListQuestionsAdmin` kini membawa judul bab & kelas; `docs/api.md`.

**Test** — `internal/server/questions_test.go` (validasi opsi/kunci, pindah kunci, syarat terbit, filter, paginasi, arsip, 403): lulus.

## 2026-12-30 · T-207 · Seeder data contoh

**Perubahan** — `internal/seed`, `manage seed dev`, `make seed-dev`, `media.Handler.Save`, akun dev di README.

**Test** — dijalankan 2x: 42 soal, 36 terbit, 1 gambar; `APP_ENV=production` exit 1; login `siswa8` & admin 200; gambar 200 `image/png`; `seed_test.go` lulus. `make` tidak tersedia, dijalankan lewat `go run ./cmd/manage seed dev`.

## 2026-12-30 · T-301 · Renderer Markdown + KaTeX

**Perubahan** — `MathContent`, `MediaImage`, `lib/math.ts`, `/dev/math`; dependensi `katex` 0.16, `react-markdown`, `remark-math`, `remark-gfm`, `rehype-katex`.

**Test** — Vitest (render, rumus rusak, HTML/`javascript:`/gambar luar ditolak) dan Playwright persamaan panjang di 360 px (server dev): lulus.

## 2026-12-30 · T-302 · YouTube embed

**Perubahan** — `lib/youtube.ts`, `YouTubeEmbed`.

**Test** — paritas `testdata/youtube_cases.json`, facade, ID tidak valid: lulus.

**Belum diverifikasi (belum dicentang)**

- [ ] Manual, butuh internet: video contoh benar-benar bisa diputar.

## 2026-12-30 · T-303 · Panel admin: dasbor & bab

**Perubahan** — `components/admin/{Dashboard,ChapterList,ChapterRow,ChapterForm,VideoField,shared}`, halaman `/admin`, `/admin/bab/**`, `apiFetchPage`.

**Test** — `tests/e2e/admin.spec.ts` & `layout.spec.ts` (desktop + mobile, 360/1280 px): lulus.

## 2026-12-30 · T-304 · Bank soal & unggah gambar

**Perubahan** — `components/admin/{QuestionList,QuestionForm,QuestionFields,OptionsEditor,ImageUploader}`, halaman `/admin/soal/**`, `lib/validation/content.ts`.

**Test** — `tests/e2e/questions.spec.ts` (kunci wajib, batas opsi, terbit, soal beruntun, 6 MB, berkas palsu, filter bertahan saat reload): lulus.

## 2026-12-30 · T-305 · Live preview & toolbar rumus

**Perubahan** — `QuestionView` (mode preview), `LivePreview`, `ContentField`, `MathToolbar`, `MathGuideModal`, `lib/insertSnippet.ts`.

**Test** — `insertSnippet.test.ts` dan E2E pratinjau (rumus, panel error, gambar, video, tab di 360 px): lulus.

## 2026-12-30 · Verifikasi T-101 s.d. T-106 & T-201, regresi akhir

**Perubahan**

- Perbaikan T-104: `src/app/page.tsx` (halaman status Fase 0) menutupi landing page; dihapus atas persetujuan pemilik. Status sistem tetap di `/dev/status`.
- Test baru: `auth/limits_test.go`, `tests/e2e/{auth,landing}.spec.ts`. `playwright.config.ts`: `workers: 1`.

**Test**

| Pemeriksaan | Hasil |
|---|---|
| `go test -p 1 -race ./...` (container `golang:1.27`) | lulus |
| `golangci-lint`, `go vet`, `gofmt` | bersih |
| Frontend `lint` (0 error, 1 warning lama), `typecheck`, `test` (65), `build` | lulus |
| Playwright desktop + mobile: build produksi (24), server dev `/dev/math` (2) | lulus |
| CLI `admin create/duplikat/sandi pendek/reset-password/list` | sesuai |
| `/dev/ui` pada build produksi | 404 |

**Catatan / belum diverifikasi**

- T-106 "sesi dicabut": diuji di halaman admin; halaman siswa belum memanggil API dari klien.
- CLI: prompt password interaktif belum diuji.
- T-303 s.d. T-305 dicentang walau T-302 masih menunggu satu cek manual.
- T-001 s.d. T-006 tidak disentuh (butir Docker di atas masih terbuka).
- `make check` utuh tidak dijalankan (tanpa `make`); langkahnya dijalankan terpisah.
- E2E meninggalkan data uji (bab, soal, siswa) di database development.
- Commit ditangani pemilik repo. Berikutnya: T-401.

## 2026-12-30 · T-401 · Endpoint katalog kelas, bab & materi

**Perubahan** - `queries/catalog.sql`, `content/catalog_handler.go`, `GET /grades`, `/grades/{gradeId}/chapters`, `/chapters/{id}` (login wajib), `docs/api.md`.

**Test** - `go test -p 1 -race ./...` (container `golang:1.27`) lulus; paket `youtube` diulang dengan mount root repo (fixture di `testdata/`). `golangci-lint` 0 isu. Seed: 3 kelas, `chapter_count` kelas 7 = 2, soal per bab 2/2/2 (total 6). `latency_ms` lokal 5-19 (warm).

**Catatan** - Saat E2E, satu request pertama tercatat 112 ms (cold start); request berikutnya di bawah 100 ms.

## 2026-12-30 · T-402 · Pemilihan kelas & bab

**Perubahan** - `/belajar`, `/belajar/kelas/[grade]` (+ `loading.tsx`, `error.tsx`), `components/catalog/ChapterGrid.tsx`, `tests/e2e/catalog.spec.ts`.

**Test** - `lint` (0 error, 1 warning lama), `typecheck`, `test` (65), `build` lulus. Playwright desktop + mobile: `catalog` 6/6; suite lain lulus di build produksi, `/dev/math` (2) di server dev.

**Catatan** - `error.tsx` dan skeleton tidak diuji otomatis. `notFound()` saat streaming membalas HTTP 200 dengan UI 404. Tautan bab menuju `/belajar/bab/[id]` yang baru dibuat di T-403. T-403 tertahan: T-302 menunggu cek manual pemutaran video.

## 2026-12-30 · T-403 · Halaman bab

**Perubahan** - `/belajar/bab/[chapterId]`, `tests/e2e/chapter.spec.ts`.

**Test** - `lint` (0 error, 1 warning lama), `typecheck`, `test` (65), `build` lulus. Playwright `chapter` + `catalog` desktop + mobile: 12/12.

**Catatan** - Dikerjakan walau T-302 belum dicentang (ADR-010): pemutaran video asli masih perlu cek manual. E2E meninggalkan bab uji terarsip di database development.

## 2026-12-31 - T-302 - Verifikasi manual video

Pemutaran video diuji manual oleh pemilik: lulus. T-302 dicentang (menutup ADR-010).

## 2026-12-31 - T-501 s.d. T-504 - Database & backend latihan

**Perubahan** - migrasi `000005_practice`, `internal/practice/`, query latihan & progres, ekspor `database/`, `docs/api.md`.

**Test** - `go vet`, `go test -p 1 ./...` lulus; `golangci-lint` 0 isu. `go test -race ./...` lulus sebelum tambahan assert terakhir di `submit_test.go` (tidak diulang).

**Catatan** - Contoh skor 7/10 tidak diuji persis (bab seed hanya 6 soal); pembulatan diuji dengan 4/6, 2/6, 0/6.

## 2026-12-31 - T-505 s.d. T-507 - UI latihan, hasil, progres

**Perubahan** - `components/quiz/`, `components/progress/`, halaman `latihan/[attemptId]` (+ `hasil`), `/progres`, badge skor terbaik, `tests/e2e/practice.{spec,helpers}.ts`. Perbaikan: kumpulkan manual setelah auto-submit gagal tidak lagi ditolak.

**Test** - `lint` (0 error, 1 warning lama), `typecheck`, `test` (65), `build` lulus. Playwright `practice` 10/10 (build produksi). Suite penuh 44/48 sebelum perbaikan test keyboard; 2 gagal keyboard sudah lulus, 2 `admin` `/dev/math` lulus di server dev. Di server dev, `admin` "kelola bab" mobile timeout (lulus di build produksi).

**Catatan / belum diverifikasi**

- E2E memakai siswa baru kelas 9, bukan `siswa8`.
- Skenario dasbor diuji dengan skor 83 lalu 50 (bukan 50 lalu 90).
- Filter kelas di `/progres` dan lipat nomor soal di mobile belum diuji otomatis.
- Riwayat di `/progres` hanya 20 terbaru.
- E2E meninggalkan data uji di database development.

## 2026-12-31 - T-601 & T-602 - Statistik, kelola siswa, akun mandiri

**Perubahan** - `internal/admin/`, `internal/auth/account.go`, `queries/admin.sql`, `docs/api.md`; dasbor statistik, `/admin/siswa` (+ `[id]`), `/akun`, `tests/e2e/students.spec.ts`. `ConfirmDialog` memakai ID unik (`useId`).

**Test** - `go vet`, `go test -p 1 -race ./...`, `golangci-lint` lulus (setelahnya hanya assert di `admin_test.go` ditambah; `TestAdminStudents` diulang, lulus). `lint` (0 error, 1 warning lama), `typecheck`, `test` (65), `build` lulus. Playwright suite penuh (build produksi) 48/50; 2 gagal = `/dev/math` yang memang 404 di produksi (lulus di server dev). `students.spec.ts` 2/2.

**Catatan** - `make` tidak tersedia, perintah dijalankan langsung / via Docker. "Aktif 7 hari" = login, daftar, atau mulai latihan. E2E meninggalkan data uji di database development.
## 2026-12-31 - T-603 - Bab premium & akses premium manual

**Perubahan** - migrasi `000006_premium`, `internal/premium/`, `internal/admin/premium.go`, content/practice/auth, `database/`, `docs/api.md`, `server/premium_test.go`.

**Test** - `go vet`, `go test -p 1 -race ./...`: hanya `TestPremium` gagal (asersi akhir bulan di test); setelah diperbaiki, paket `internal/server` lulus. `golangci-lint` 0 isu. Migrasi up-down-up lulus (`TestRealMigrationsUpDownUp`).

**Belum diverifikasi** - `database/upgrade/000005_ke_000006.sql` belum dijalankan pada database.

## 2026-12-31 - T-604 - Tampilan terkunci, halaman premium, kelola premium

**Perubahan** - badge dan cuplikan bab terkunci, `/premium`, badge header, toggle `Bab premium`, `PremiumSection`, `NEXT_PUBLIC_CONTACT_URL` di Dockerfile/compose, `premium.spec.ts`.

**Test** - lint 0 error, `tsc` lulus, unit 65/65, build lulus. Playwright produksi 47/52; `premium.spec.ts` diperbaiki lalu bersama `auth.spec.ts` 8/8. Sisa 2 gagal: `/dev/math` 404 di produksi (disengaja). `auth.spec.ts` desktop sempat gagal sekali (flaky).

## 2026-12-31 - T-701 - Hardening keamanan, aksesibilitas & kinerja

**Perubahan** - header keamanan produksi (`next.config.ts`), `manage seed load`, `tests/load/practice.js`, `server/security_test.go`, `tests/e2e/a11y.spec.ts` (+ `@axe-core/playwright`), warna `success` digelapkan (kontras), `golang.org/x/net` v0.64.0 dan `quic-go` v0.59.1.

**Test**
- `go vet`, `go test -p 1 -race ./...` lulus; `golangci-lint` 0 isu; `govulncheck` 0 kerentanan terpanggil.
- `pnpm audit --prod`: 1 low (KaTeX, GHSA-238p-pmpm-9mq7), tanpa high/critical.
- lint 0 error, `tsc`, unit 65/65, build lulus. Keempat header tampil di `curl -I`.
- Playwright produksi 52/54; 2 gagal = `/dev/math` 404 di produksi (disengaja).
- k6 (50 VU, 2 menit): p95 34,77 ms, error 0%, 14.450 request.
- EXPLAIN (5.000 soal): pilih soal memakai `questions_active_idx` (0,9 ms), hitung per bab `questions_chapter_idx` (0,2 ms), submit index (1,2 ms), progres index (0,3 ms). Seq Scan pada `questions`: katalog (1,4 ms) dan daftar soal admin (9,7 ms), lihat ADR-012.

**Belum diverifikasi** - pemutaran video YouTube asli di bawah CSP (test memakai placeholder). T-701 belum dicentang.
## 2026-12-31 - T-702 - Suite E2E alur lengkap

**Perubahan** - `tests/e2e/full-flow.spec.ts` (bab diarsipkan di akhir agar tidak mengganggu `catalog.spec`), `make e2e-reset` (`manage seed reset`, ditolak jika `APP_ENV=production`), paket `internal/dbreset` (dipakai juga oleh `testutil.TruncateAll`), trace `retain-on-failure`, test `/dev/math` di-skip pada build produksi.

**Test**
- 3 run berturut-turut (reset tiap run): 54 lulus, 2 skip (`/dev/math`), 4,6-4,7 menit.
- Kegagalan sengaja: trace dan screenshot tersimpan di `playwright-report/data`.
- `go vet`, `golangci-lint` 0 isu, `go test -p 1 -race ./...` lulus. `tsc` lulus.
- Dijalankan tanpa `make` (perintah setara) pada DB terpisah `mathsmp_e2e`; DB development tidak disentuh.
- Run Go sebelumnya sempat gagal di paket `auth` (diduga dua proses test berbagi `mathsmp_test`); run ulang lulus.
## 2027-01-01 - T-701 & T-702 - Verifikasi ulang

**Perubahan**
- Race rate limiter per IP diperbaiki (`ratelimit.go`).
- Batas 5 login gagal per email tidak bisa lagi dilewati request paralel (lock per email).
- Go 1.27.5 (go.mod, Dockerfile) untuk menutup kerentanan stdlib.
- `premium.spec.ts` menunggu salinan streaming hilang sebelum memeriksa status.

**Hasil**
- `go vet`, `go test -p 1 ./...`, `go test -race -p 1 ./...` (container Linux), `golangci-lint` (0 isu) lulus. Docker build backend lulus.
- `govulncheck`: 0 kerentanan terpanggil. `pnpm audit --prod`: 1 low (katex < 0.18.2), belum diperbarui.
- Frontend: typecheck, vitest 65/65, lint 0 error (1 warning), build lulus.
- E2E: 3 run berturut-turut 54 lulus, 2 skip (`/dev/math`), 4,7-5,2 menit. Diulang 3 run dengan `seed reset` sebelum tiap run (DB `mathsmp_e2e`): 54 lulus, 2 skip, 4,4-4,8 menit.
- Satu run sebelumnya gagal di `questions.spec.ts` (preview gambar) saat race test dan docker build berjalan bersamaan; tidak terulang pada 3 run berikutnya.
- k6 (50 VU, 2 menit): p95 81 ms, max 3,99 s, error 0%, 14.018 request.
- Header keamanan produksi lengkap (`curl -I`).

**Belum diverifikasi** - pemutaran video YouTube asli di bawah CSP; EXPLAIN tidak diulang (lihat ADR-012); `database/upgrade/000005_ke_000006.sql` belum pernah dijalankan. T-701 belum dicentang.

## Catatan 2027-01-01: Docker
- Profil `app` awalnya gagal build (test frontend mengimpor `testdata/` di luar context); diperbaiki lewat `frontend/.dockerignore`.
- `up --build --wait`, `/readyz`, `/masuk` (200), `down` lalu `up`: lulus, data admin tetap ada. `make check` tidak dijalankan (`make` tidak tersedia).

## 2027-01-01 - Fix login Docker: "Origin permintaan tidak diizinkan"

**Penyebab** - `ALLOWED_ORIGINS` hanya `http://localhost:3000`; membuka aplikasi lewat `http://127.0.0.1:3000` ditolak 403 `FORBIDDEN_ORIGIN`.

**Perubahan** - `infra/docker-compose.yml`: `http://127.0.0.1:${FRONTEND_PORT}` selalu ditambahkan ke `ALLOWED_ORIGINS` backend. `.env` tidak diubah.

**Test** - `up -d --build --wait` lulus; login admin, siswa7, siswa8 lewat `localhost:3000` dan `127.0.0.1:3000` = 200 (request curl dengan header Origin); origin asing tetap 403. `make check` tidak dijalankan.

**Catatan** - Domain/IP lain (LAN, Tailscale) harus ditambahkan ke `ALLOWED_ORIGINS` di `.env`, lalu `up -d`.
## 2027-01-01 - BUG-001 & BUG-002

**Perubahan** - cari soal admin menyaring saat mengetik; video YouTube dilepas saat pindah halaman; backlog `docs/BUGS.md`; test `tests/e2e/bugs.spec.ts`; selektor `chapter.spec.ts` diperketat (DB dev punya bab duplikat "bilangan bulat").

**Test** - `bugs.spec.ts` gagal sebelum perbaikan, lulus sesudahnya. `chapter` 6/6, `questions` + `bugs` 10/10 (Docker, desktop + mobile). `tsc` lulus, lint 0 error (1 warning lama), unit 65/65.

**Catatan** - Suite E2E penuh dan `make check` tidak dijalankan. Menjalankan beberapa spec sekaligus bisa kena rate limit login (429). Cek manual video asli belum dilakukan.

## 2027-01-01 - T-001 s.d. T-006, T-701, T-703 s.d. T-705 - Verifikasi akhir
Host Windows tanpa `make`: perintah setara dijalankan lewat Docker Compose, kontainer Go, dan `corepack pnpm`.

**Lulus (dicentang)**
- T-002: postgres 18.7, database `mathsmp` + `mathsmp_test`, S3 anonim 403, 9333/8888 tidak dipublikasikan (8888 di host dipakai `httpd` lain), data bertahan, secret kosong ditolak.
- T-003/T-004: build, vet, test `-race` dua kali hijau; `/readyz` 503 saat SeaweedFS mati lalu 200 tanpa restart; `bucket ready` tiap start; SIGTERM -> `shutdown complete`, exit 0.
- T-005: migrasi down/up (6 versi), `migrate new`, `make sqlc` tanpa selisih, pesan `TEST_DATABASE_URL`, lint 0 issue.
- T-006: lint, typecheck, test, build, smoke E2E (6) hijau; rewrite dan header Origin benar.
- T-703: compose valid; HTTPS login, cookie `Secure`, upload & gambar tersaji; 7 MB -> 413; `X-Forwarded-For` palsu tetap kena 429; data & sesi bertahan setelah restart; DB/S3 tidak dipublikasikan; non-root; backend 56,8 MB (di atas panduan 40 MB, lihat ADR-014), frontend 231 MB.
- T-704: backup (1 berkas = 1 object), restore ke volume kosong, retensi, batal tanpa konfirmasi.

**Belum lulus (tidak dicentang)**
- T-001: `git status` belum bersih; commit oleh pemilik repo.
- T-701: pemutaran video YouTube asli di bawah CSP harus dicek manual oleh pemilik. Sudah lulus: 0 pelanggaran CSP di halaman utama; `000005_ke_000006.sql` berhasil di DB sementara. T-702 sudah dicentang walau bergantung pada T-701.
- T-705: CI belum pernah berjalan di GitHub. Sudah lulus: test route gagal saat dokumentasi dihapus; stack dari salinan bersih naik (112 detik); label `ADMIN_GUIDE.md` ada di UI.

## 2027-01-01 - T-UI-01..04 - Revamp visual biru-emas

**Perubahan** - token `globals.css`, `components/ui`, header/footer/shell navy, landing, halaman siswa, panel admin, target sentuh 44 px, test 360 px di `layout.spec.ts`. ADR-015.

**Lulus** - lint (1 warning lama), typecheck, Vitest 65, `go vet`, `go test -p 1`, E2E 60 lulus + 2 skip (`/dev/math`) di stack Docker terpisah dengan data baru.

**Catatan** - Run E2E tanpa reset data sempat gagal tidak konsisten (auth logout/login admin, simpan jawaban, jumlah bab di katalog). `auth.spec.ts` mengunci `localhost:3000`; diganti sementara ke port 3100 saat uji, lalu dikembalikan. Cek visual manual hanya landing, `/belajar`, `/admin/soal`.

```text
 docs/DECISIONS.md                                             |  6 +++
 frontend/src/app/(public)/layout.tsx                          | 10 ++--
 frontend/src/app/(public)/page.tsx                            | 65 ++++++++++++++++----------
 frontend/src/app/(public)/premium/page.tsx                    |  4 +-
 frontend/src/app/(student)/belajar/bab/[chapterId]/page.tsx   | 10 ++--
 frontend/src/app/(student)/belajar/kelas/[grade]/page.tsx     |  2 +-
 frontend/src/app/(student)/belajar/page.tsx                   | 10 ++--
 frontend/src/app/(student)/latihan/[attemptId]/hasil/page.tsx |  2 +-
 frontend/src/app/(student)/progres/page.tsx                   | 12 ++---
 frontend/src/app/admin/masuk/page.tsx                         |  4 +-
 frontend/src/app/globals.css                                  | 78 ++++++++++++++++++++++++-------
 frontend/src/app/layout.tsx                                   |  2 +-
 frontend/src/components/admin/Dashboard.tsx                   |  2 +-
 frontend/src/components/admin/LivePreview.tsx                 |  2 +-
 frontend/src/components/admin/MathGuideModal.tsx              |  2 +-
 frontend/src/components/admin/MathToolbar.tsx                 |  2 +-
 frontend/src/components/admin/OptionsEditor.tsx               |  2 +-
 frontend/src/components/admin/QuestionList.tsx                |  8 ++--
 frontend/src/components/admin/StudentList.tsx                 |  4 +-
 frontend/src/components/auth/AuthCard.tsx                     |  2 +-
 frontend/src/components/auth/RegisterForm.tsx                 |  6 +--
 frontend/src/components/catalog/ChapterGrid.tsx               |  2 +-
 frontend/src/components/content/QuestionView.tsx              |  6 +--
 frontend/src/components/landing/SampleQuestion.tsx            |  4 +-
 frontend/src/components/layout/AdminShell.tsx                 | 18 +++----
 frontend/src/components/layout/Logo.tsx                       |  4 +-
 frontend/src/components/layout/PublicHeader.tsx               |  6 +--
 frontend/src/components/layout/StudentShell.tsx               | 18 +++----
 frontend/src/components/progress/ChapterProgressList.tsx      |  4 +-
 frontend/src/components/quiz/QuestionNav.tsx                  |  4 +-
 frontend/src/components/quiz/ResultSummary.tsx                |  2 +-
 frontend/src/components/quiz/ReviewList.tsx                   |  4 +-
 frontend/src/components/quiz/StartPracticeForm.tsx            |  2 +-
 frontend/src/components/ui/Button.tsx                         |  4 +-
 frontend/src/components/ui/Choice.tsx                         |  6 +--
 frontend/src/components/ui/ConfirmDialog.tsx                  |  2 +-
 frontend/src/components/ui/Feedback.tsx                       |  4 +-
 frontend/src/components/ui/Input.tsx                          |  4 +-
 frontend/tests/e2e/layout.spec.ts                             | 40 ++++++++++++++++
 39 files changed, 239 insertions(+), 130 deletions(-)
```

## 2027-01-01 - T-801 - Bab berisi Subbab (DB + backend)

**Perubahan** - migrasi 000007, query sqlc, API admin bab/subbab, katalog, rename latihan/statistik, seed, `database/` v7, `docs/api.md`.

**Lulus** - `gofmt`, `go vet`, golangci-lint (0 isu), `go test -p 1 ./...`, `-race` untuk `internal/server`, backfill 6-7-6, seed idempoten; frontend lint (1 warning lama), typecheck, Vitest 65.

**Catatan** - DB dev belum dimigrasi (container masih kode lama). Frontend belum mengikuti kontrak baru sampai T-804..T-809, jadi E2E belum dijalankan. `make` tidak tersedia; perintah setara dijalankan langsung.
## 2027-01-01 - T-802 - Aturan latihan per subbab (backend)

**Perubahan** - waktu dari subbab, mode default MIXED, `timed` dihapus, aturan sekali-kerjakan (advisory lock), review tertutup, `can_start`/`last_attempt`/`can_retry`, skrip load test.

**Lulus** - gofmt, go vet, golangci-lint (0 isu), `go test -p 1 ./...` termasuk `practice_rules_test.go`.

**Catatan** - `PracticeState` dipecah (plus `ListInProgressAttempts`) sesuai catatan Lampiran B. `-race` belum diulang. Frontend belum mengikuti kontrak baru (T-804..T-809).

## 2027-01-01 - T-803 - Admin menambah siswa (backend)

**Perubahan** - `POST /admin/students`, `auth.ValidateStudent`/`CreateStudentAccount`, `docs/api.md`.

**Lulus** - gofmt, golangci-lint (0 isu), `go test -p 1 ./...`.

## 2027-01-01 - T-804 - Sidebar siswa + BackLink

**Lulus** - typecheck, lint (1 warning lama), Vitest 67.

**Belum diverifikasi** - Playwright dan axe (menunggu stack dengan skema v7; dijalankan di T-810).

## 2027-01-01 - T-805/T-806 - UI admin bab, subbab, soal

**Lulus** - typecheck, lint (1 warning lama), Vitest 67, next build.

**Belum dikerjakan** - pembaruan admin/questions/bugs/premium spec dan Playwright (dikerjakan bersama T-810 setelah DB dev dimigrasi).

## 2027-01-01 - T-807/T-808/T-809 - UI siswa dan tambah siswa

**Lulus** - typecheck, lint (1 warning lama), Vitest 67, next build.

**Belum diverifikasi** - Playwright; spec E2E belum diperbarui.

## 2027-01-02 - T-804 s.d. T-810 - Verifikasi dan penutupan Fase 8

Menggantikan catatan "Belum diverifikasi" pada entri T-801 s.d. T-809 di atas.

**Perubahan**
- `QuizPlayer`: opsi nonaktif sampai hydration. Sebelumnya klik dini mencentang opsi tanpa menyimpan jawaban.
- `ChapterProgressList`: `aria-label` akurasi kini memuat judul subbab.
- E2E: `full-flow.spec.ts` ditulis ulang sesuai T-810; `subchapter-admin.spec.ts` dan `subchapter-student.spec.ts` baru.
- `docs/PLAN.md` (paragraf 1, 4.6, Lampiran A/B), panduan admin, ADR-016 s.d. ADR-022.

**Lulus**
- E2E penuh 3x berturut-turut, desktop dan mobile, DB baru per run (ADR-021): 76 lulus, 2 dilewati. Yang dilewati: `/dev/math`, hanya ada di build development.
- Setelah 3 run itu hanya ada tambahan assertion di `practice.spec.ts` dan `admin.spec.ts`; kedua file dijalankan ulang dan hijau.
- Backend: gofmt, go vet, golangci-lint (0 isu), `go test -p 1 ./...`, dan `-race` semua paket.
- Frontend: typecheck, lint (1 warning lama), Vitest 67, build produksi.
- CSP: build produksi (image Docker) tanpa pelanggaran di konsol pada halaman yang dibuka `a11y.spec.ts`.
- `database/upgrade/000006_ke_000007.sql` pada salinan DB v6 berisi data: versi 7, jumlah soal/attempt/jawaban/user tetap (773/146/766/174).
- `govulncheck`: 0 kerentanan terpanggil. `pnpm audit --prod`: 1 low (katex), temuan lama, ditunda (ADR-022).

**Catatan**
- Satu rangkaian 3 run sebelumnya dihentikan: klik "Ulangi latihan" sebelum hydration diabaikan. Test kini menunggu; perilaku tombol di aplikasi tidak diubah.
- Logout admin pernah gagal sekali di E2E awal dan tidak terulang; penyebab tidak diketahui.
- `make` tidak tersedia di mesin ini; perintah setara dijalankan langsung.

**Belum diverifikasi (pemilik)** - alur guru di HP nyata, video asli di subbab, pengelompokan ulang data lama.

**Deploy** - backup dulu, lalu rilis migrasi, backend, dan frontend bersamaan (`docs/DEPLOY.md`). Rollback ke v6 menghilangkan judul/deskripsi bab, urutan subbab, dan pengaturan latihan.

**`git diff --stat main...HEAD`** (sebelum commit entri ini)
```text
 AGENTS.md                                                         |    4 +-
 README.md                                                         |    4 +-
 backend/cmd/manage/seed_load.go                                   |   24 +-
 backend/internal/admin/create_student.go                          |   56 ++
 backend/internal/admin/handler.go                                 |   15 +-
 backend/internal/admin/student.go                                 |   37 +-
 backend/internal/auth/auth_test.go                                |   10 +-
 backend/internal/auth/students.go                                 |   28 +
 backend/internal/content/catalog_handler.go                       |  166 +++--
 backend/internal/content/chapters_admin.go                        |   14 +-
 backend/internal/content/chapters_read.go                         |   51 +-
 backend/internal/content/chapters_state.go                        |    2 +-
 backend/internal/content/chapters_write.go                        |   51 +-
 backend/internal/content/questions_admin.go                       |   31 +-
 backend/internal/content/questions_input.go                       |   16 +-
 backend/internal/content/questions_read.go                        |    8 +-
 backend/internal/content/questions_state.go                       |    6 +-
 backend/internal/content/questions_write.go                       |    4 +-
 backend/internal/content/subchapters_admin.go                     |  148 +++++
 backend/internal/content/subchapters_state.go                     |  137 ++++
 backend/internal/content/subchapters_write.go                     |  173 +++++
 backend/internal/db/practice_schema_test.go                       |   19 +-
 backend/internal/db/schema_test.go                                |    7 +-
 backend/internal/db/sqlcdb/admin.sql.go                           |   43 +-
 backend/internal/db/sqlcdb/catalog.sql.go                         |   94 ++-
 backend/internal/db/sqlcdb/chapters.sql.go                        |  108 ++--
 backend/internal/db/sqlcdb/models.go                              |   47 +-
 backend/internal/db/sqlcdb/practice.sql.go                        |  169 ++++-
 backend/internal/db/sqlcdb/progress.sql.go                        |  171 ++---
 backend/internal/db/sqlcdb/questions.sql.go                       |  104 +--
 backend/internal/db/sqlcdb/subchapters.sql.go                     |  295 +++++++++
 backend/internal/db/subchapters_schema_test.go                    |  102 +++
 backend/internal/practice/attempts.go                             |   21 +-
 backend/internal/practice/progress.go                             |   78 ++-
 backend/internal/practice/review.go                               |   19 +-
 backend/internal/practice/start.go                                |   63 +-
 backend/internal/practice/submit.go                               |   79 ++-
 backend/internal/seed/fixtures.go                                 |   35 +-
 backend/internal/seed/fixtures_grade7.go                          |   56 +-
 backend/internal/seed/fixtures_grade8.go                          |   54 +-
 backend/internal/seed/fixtures_grade9.go                          |   50 +-
 backend/internal/seed/seed.go                                     |   45 +-
 backend/internal/seed/seed_test.go                                |    4 +
 backend/internal/server/admin_test.go                             |   11 +-
 backend/internal/server/catalog_test.go                           |   66 +-
 backend/internal/server/chapters_test.go                          |   48 +-
 backend/internal/server/create_student_test.go                    |   61 ++
 backend/internal/server/docs_test.go                              |    5 +-
 backend/internal/server/practice_rules_test.go                    |  165 +++++
 backend/internal/server/practice_test.go                          |   36 +-
 backend/internal/server/premium_test.go                           |   16 +-
 backend/internal/server/questions_test.go                         |   29 +-
 backend/internal/server/security_test.go                          |   17 +-
 backend/internal/server/subchapters_test.go                       |   79 +++
 backend/internal/server/submit_test.go                            |   14 +-
 backend/migrations/000007_chapters_subchapters.down.sql           |   45 ++
 backend/migrations/000007_chapters_subchapters.up.sql             |   69 ++
 backend/queries/admin.sql                                         |   13 +-
 backend/queries/catalog.sql                                       |   29 +-
 backend/queries/chapters.sql                                      |   17 +-
 backend/queries/practice.sql                                      |   38 +-
 backend/queries/progress.sql                                      |   64 +-
 backend/queries/questions.sql                                     |   22 +-
 backend/queries/subchapters.sql                                   |   55 ++
 database/README.md                                                |    3 +-
 database/rollback.sql                                             |   53 +-
 database/schema.sql                                               |   78 ++-
 database/upgrade/000006_ke_000007.sql                             |  103 +++
 docs/ADMIN_GUIDE.md                                               |   26 +-
 docs/DECISIONS.md                                                 |   36 ++
 docs/PLAN-FASE-8.md                                               | 1185 +++++++++++++++++++++++++++++++++++
 docs/PLAN.md                                                      |   32 +-
 docs/PROGRESS.md                                                  |   39 ++
 docs/api.md                                                       |   68 +-
 frontend/src/app/(student)/belajar/bab/[chapterId]/page.tsx       |  144 ++---
 frontend/src/app/(student)/belajar/kelas/[grade]/page.tsx         |    7 +-
 frontend/src/app/(student)/belajar/subbab/[subchapterId]/page.tsx |  141 +++++
 frontend/src/app/(student)/latihan/[attemptId]/hasil/page.tsx     |   12 +-
 frontend/src/app/(student)/progres/page.tsx                       |   29 +-
 frontend/src/app/admin/(panel)/siswa/baru/page.tsx                |   21 +
 frontend/src/app/admin/(panel)/soal/baru/page.tsx                 |    4 +-
 frontend/src/app/admin/(panel)/subbab/[id]/page.tsx               |   25 +
 frontend/src/app/admin/(panel)/subbab/baru/page.tsx               |   26 +
 frontend/src/components/admin/ChapterForm.tsx                     |   96 +--
 frontend/src/components/admin/ChapterList.tsx                     |   10 +-
 frontend/src/components/admin/ChapterRow.tsx                      |   47 +-
 frontend/src/components/admin/Dashboard.tsx                       |    5 +-
 frontend/src/components/admin/QuestionFields.tsx                  |   48 +-
 frontend/src/components/admin/QuestionForm.tsx                    |   22 +-
 frontend/src/components/admin/QuestionList.tsx                    |   78 ++-
 frontend/src/components/admin/StudentCreateForm.tsx               |  129 ++++
 frontend/src/components/admin/StudentDetail.tsx                   |   20 +-
 frontend/src/components/admin/StudentHistory.tsx                  |   12 +-
 frontend/src/components/admin/StudentList.tsx                     |    9 +-
 frontend/src/components/admin/SubchapterForm.tsx                  |  210 +++++++
 frontend/src/components/admin/SubchapterList.tsx                  |  149 +++++
 frontend/src/components/admin/TemporaryPasswordDialog.tsx         |   37 ++
 frontend/src/components/admin/shared.tsx                          |   20 +-
 frontend/src/components/catalog/ChapterGrid.tsx                   |   23 +-
 frontend/src/components/layout/AdminShell.tsx                     |    3 +-
 frontend/src/components/layout/NavLink.tsx                        |    6 +-
 frontend/src/components/layout/StudentShell.tsx                   |  129 ++--
 frontend/src/components/layout/nav.test.tsx                       |   24 +
 frontend/src/components/progress/ChapterProgressList.tsx          |   12 +-
 frontend/src/components/quiz/QuizPlayer.tsx                       |   10 +-
 frontend/src/components/quiz/ResultSummary.tsx                    |   40 +-
 frontend/src/components/quiz/StartPracticeForm.tsx                |  103 ++-
 frontend/src/components/ui/BackLink.tsx                           |   14 +
 frontend/src/components/ui/index.ts                               |    1 +
 frontend/src/lib/api/errors.ts                                    |    2 +
 frontend/src/lib/api/practice.ts                                  |   20 +-
 frontend/src/lib/validation/auth.ts                               |   12 +
 frontend/src/lib/validation/content.ts                            |   27 +-
 frontend/tests/e2e/a11y.spec.ts                                   |   17 +-
 frontend/tests/e2e/admin.spec.ts                                  |   77 +--
 frontend/tests/e2e/bugs.spec.ts                                   |    3 +-
 frontend/tests/e2e/catalog.spec.ts                                |   19 +-
 frontend/tests/e2e/chapter.spec.ts                                |   55 +-
 frontend/tests/e2e/full-flow.spec.ts                              |  147 +++--
 frontend/tests/e2e/layout.spec.ts                                 |   42 ++
 frontend/tests/e2e/practice.helpers.ts                            |   41 +-
 frontend/tests/e2e/practice.spec.ts                               |   70 ++-
 frontend/tests/e2e/premium.spec.ts                                |   18 +-
 frontend/tests/e2e/questions.spec.ts                              |    9 +-
 frontend/tests/e2e/students.spec.ts                               |   59 +-
 frontend/tests/e2e/subchapter-admin.spec.ts                       |   99 +++
 frontend/tests/e2e/subchapter-student.spec.ts                     |   97 +++
 tests/load/practice.js                                            |    5 +-
 128 files changed, 6196 insertions(+), 1459 deletions(-)
```
