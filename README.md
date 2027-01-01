# MathSMP — Aplikasi Latihan Matematika SMP

Aplikasi web latihan soal matematika SMP kelas 7–9 (latihan bertahap, pembahasan, video singkat YouTube).
Fitur: latihan per subbab, pembahasan, progres, panel admin, premium. Rencana: [`docs/PLAN.md`](docs/PLAN.md), status: [`docs/PROGRESS.md`](docs/PROGRESS.md).
Panduan: [deploy](docs/DEPLOY.md) · [backup](docs/BACKUP.md) · [guru](docs/ADMIN_GUIDE.md).

```mermaid
flowchart LR
  B[Browser] --> C[Caddy - produksi] --> F[Next.js]
  C -->|/api| A[Go API]
  F --> A
  A --> P[(PostgreSQL)]
  A --> S[(SeaweedFS)]
```

| Lapisan | Teknologi |
|---|---|
| Frontend | Next.js 16.5 (App Router, TypeScript, Cache Components), Tailwind CSS v4 |
| Backend | Go 1.27, Gin, pgx v5, sqlc |
| Database | PostgreSQL 18 |
| Penyimpanan berkas | SeaweedFS (S3 API) |
| Video | YouTube embed |
| Kontainer | Docker Compose |

---

## 1. Prasyarat

**Opsi A — semua di Docker** (paling cepat, tanpa Go/Node di komputer):

- Docker Engine 24+ dengan Docker Compose v2 (`docker compose version`)
- `make` dan `bash` (Windows: gunakan **WSL2**)

**Opsi B — development lokal** (disarankan saat coding, ada hot reload):

| Tool | Versi | Cek |
|---|---|---|
| Docker + Compose v2 | 24+ | `docker compose version` |
| Go | 1.27.x | `go version` |
| Node.js | LTS ≥ 24 (minimal 20.9) | `node -v` |
| pnpm | 10.x (`corepack enable`) | `pnpm -v` |
| make, bash | — | `make -v` |
| sqlc *(opsional, saat menulis query)* | 1.31+ | `sqlc version` — instal: `brew install sqlc` atau lihat docs.sqlc.dev |
| golangci-lint *(opsional, untuk `make check`)* | v2 | `golangci-lint version` — instal binary resmi dari golangci-lint.run |

> Go 1.27 bisa diunduh otomatis: jika versi Go Anda lebih lama (≥ 1.21), perintah `go` akan
> mengunduh toolchain 1.27 sesuai `go.mod` (`GOTOOLCHAIN=auto`, default).

---

## 2. Menjalankan

### Opsi A — Semua di Docker

```bash
make env          # membuat .env dari .env.example → ganti password & kunci S3 bila perlu
make up           # build image, jalankan postgres + seaweedfs + migrasi + backend + frontend
make db-seed-dev  # (opsional) akun contoh: admin@mathsmp.test / AdminDev123!
```

Buka **http://localhost:3000**. Hentikan dengan `make down`.

### Opsi B — Development lokal

```bash
make env            # 1. buat .env (sekali)
make setup          # 2. go mod tidy + pnpm install (sekali, dan setiap dependensi berubah)
make infra-up       # 3. jalankan PostgreSQL + SeaweedFS di Docker
make migrate-up     # 4. jalankan migrasi database (atau pakai file SQL, lihat bagian 2b)
make db-seed-dev    #    (opsional) akun contoh untuk dicoba

make dev-backend    # 5. terminal 1 → Go API di http://localhost:8080
make dev-frontend   # 6. terminal 2 → Next.js di http://localhost:3000
```

Alur request saat development:

```
Browser ──► Next.js :3000 ──(rewrite /api/v1/*)──► Go API :8080 ──► PostgreSQL :5432
                │                                        └──────► SeaweedFS S3 :8333
                └── Server Component (SSR) ──────────────► Go API :8080
```

Browser selalu memanggil API lewat `/api/v1/...` di origin yang sama (port 3000), sehingga cookie
sesi bersifat first-party dan tidak perlu CORS.

### 2b. Menyiapkan database dengan file SQL (tanpa Go)

Folder [`database/`](database/README.md) berisi SQL siap jalan yang identik dengan hasil `make migrate-up`:

| Kondisi database Anda | Jalankan |
|---|---|
| Baru / kosong | `make db-apply FILE=database/schema.sql` |
| Sudah berisi versi lama | file `database/upgrade/` yang sesuai, berurutan |
| Ingin akun contoh | `make db-seed-dev` |

Dengan `psql` lokal: `psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f database/schema.sql`.
Setiap file memeriksa versi database dulu dan berhenti tanpa mengubah apa pun jika tidak cocok.

### 2c. Akun

| Peran | Cara membuat | Masuk di |
|---|---|---|
| Siswa | Daftar sendiri di http://localhost:3000/daftar | `/masuk` |
| Admin | `make admin-create NAME="Admin Sistem" EMAIL=admin@contoh.id` (password diminta) | `/admin/masuk` |
| Contoh (dev) | `make db-seed-dev` → `admin@mathsmp.test` / `AdminDev123!`, `siswa7@mathsmp.test` & `siswa8@mathsmp.test` / `SiswaDev123` | |

Tidak ada pendaftaran admin lewat web. Lupa password admin: `make admin-reset-password EMAIL=...`.

### 2d. Halaman yang tersedia

| URL | Isi |
|---|---|
| `/` | Landing page + contoh soal interaktif |
| `/daftar`, `/masuk`, `/privasi` | Registrasi siswa, login, kebijakan privasi (template) |
| `/belajar`, `/progres` | Halaman siswa (wajib login; pilih kelas & bab, latihan, progres) |
| `/admin/masuk`, `/admin` | Login & panel admin (bab, soal, siswa) |
| `/dev/ui`, `/dev/status` | Galeri komponen & status sistem (hanya development) |

---

## 3. Verifikasi setup

Jalankan setelah langkah di atas. Semua harus sesuai kolom "Hasil yang diharapkan".

| Perintah | Hasil yang diharapkan |
|---|---|
| `docker compose --env-file .env -f infra/docker-compose.yml ps` | `postgres` dan `seaweedfs` berstatus **healthy** |
| `curl -s localhost:8080/healthz` | `{"status":"ok"}` |
| `curl -s localhost:8080/readyz` | `{"checks":{"database":"ok","storage":"ok"},"status":"ready"}` |
| `curl -s localhost:3000/api/v1/tidak-ada` | `{"error":{"code":"NOT_FOUND",...},"request_id":"..."}` (lewat proxy Next.js) |
| `curl -s -X POST -H 'Origin: https://evil.example' localhost:3000/api/v1/x` | HTTP 403 `FORBIDDEN_ORIGIN` |
| `make migrate-status` | `versi database: 6`, semua migrasi `[x]` |
| Buka http://localhost:3000/dev/status | "Status sistem: **Siap**" dengan tiga ✓ (mode development) |
| Daftar di http://localhost:3000/daftar | Masuk otomatis ke `/belajar` dengan sapaan & badge kelas |
| Buka http://localhost:3000/admin tanpa login | Dialihkan ke `/admin/masuk?next=%2Fadmin` |
| `make check` | semua lint & test lulus (butuh `make infra-up` untuk test integrasi) |

---

## 4. Konfigurasi (`.env`)

Semua konfigurasi ada di satu file `.env` di root (dibaca backend, frontend, dan Docker Compose).
Contoh lengkap dan penjelasan ada di [`.env.example`](.env.example).

| Variabel | Default | Keterangan |
|---|---|---|
| `APP_ENV` | `development` | `development` \| `test` \| `production` |
| `POSTGRES_USER` / `POSTGRES_PASSWORD` / `POSTGRES_DB` | `mathsmp` / — / `mathsmp` | Akun & database container PostgreSQL |
| `POSTGRES_PORT` | `5432` | Port host PostgreSQL |
| `DATABASE_URL` | — | URL DB untuk proses di **host** (harus konsisten dengan 4 baris di atas) |
| `TEST_DATABASE_URL` | — | DB test integrasi; **nama wajib berakhiran `_test`** |
| `S3_ENDPOINT` | `127.0.0.1:8333` | host:port SeaweedFS S3 (tanpa `http://`) |
| `S3_ACCESS_KEY` / `S3_SECRET_KEY` | — | Kredensial S3 (min 8 / 16 karakter). Setelah diubah: `make infra-init && make infra-restart` |
| `S3_BUCKET` | `mathsmp-media` | Dibuat otomatis oleh backend saat start |
| `HTTP_ADDR` | `:8080` | Alamat listen Go API |
| `LOG_LEVEL` | `info` | `debug` \| `info` \| `warn` \| `error` |
| `SESSION_TTL` | `168h` | Masa berlaku sesi login (dipakai mulai T-102) |
| `COOKIE_SECURE` | `false` | **Wajib `true` di produksi** (backend menolak start jika tidak) |
| `ALLOWED_ORIGINS` | `http://localhost:3000` | Origin yang boleh POST/PUT/PATCH/DELETE |
| `TRUSTED_PROXIES` | `127.0.0.1,::1` | Proxy yang dipercaya untuk IP klien |
| `MAX_UPLOAD_BYTES` | `5242880` | Batas ukuran upload gambar (5 MiB) |
| `AUTH_RATE_LIMIT_PER_MINUTE` | `10` | Batas login+daftar per IP per menit. `.env.example` dev: 100. **Produksi: 10** |
| `BACKEND_INTERNAL_URL` | `http://127.0.0.1:8080` | Alamat Go API dari sisi server Next.js |
| `NEXT_PUBLIC_APP_NAME` | `MathSMP` | Nama aplikasi (di-inline saat build) |

Konfigurasi backend divalidasi saat start: jika ada yang salah, proses berhenti dan menampilkan
**semua** variabel yang bermasalah sekaligus.

### Port

| Layanan | Port host | Keterangan |
|---|---|---|
| Next.js | 3000 | `FRONTEND_PORT` (mode Docker) |
| Go API | 8080 | `BACKEND_PORT` (mode Docker) |
| PostgreSQL | 5432 | `POSTGRES_PORT` |
| SeaweedFS S3 | 8333 | `S3_PORT` |

Semua port hanya dibuka di `127.0.0.1` (tidak bisa diakses dari jaringan lain).
Master/filer SeaweedFS (9333/8888) tidak dibuka ke host.

---

## 5. Perintah harian

Jalankan `make help` untuk daftar lengkap.

| Perintah | Fungsi |
|---|---|
| `make infra-up` / `make infra-down` | Nyalakan / matikan PostgreSQL + SeaweedFS |
| `make up` / `make down` | Semua layanan di Docker |
| `make dev-backend` / `make dev-frontend` | Jalankan aplikasi di host |
| `make migrate-up` / `make migrate-down N=1` / `make migrate-status` | Migrasi database |
| `make migrate-new name=create_users` | Buat pasangan file migrasi baru |
| `make sqlc` | Generate kode Go dari `backend/queries/*.sql` |
| `make db-apply FILE=...` / `make db-seed-dev` / `make db-export` | Jalankan file SQL / akun contoh / buat ulang SQL dari migrasi |
| `make admin-create NAME=".." EMAIL=..` / `make admin-reset-password EMAIL=..` / `make admin-list` | Kelola akun admin |
| `make psql` | Konsol PostgreSQL |
| `make test-backend` | Test Go (unit + integrasi ke DB `_test`) |
| `make test-frontend` / `make e2e` | Vitest / Playwright |
| `make check` | Semua lint + test |
| `make infra-reset` | **Hapus semua data** lalu mulai dari kosong |

### Test E2E (Playwright)

```bash
pnpm --dir frontend exec playwright install --with-deps chromium   # sekali
make db-seed-dev   # akun admin contoh dipakai test (atau set E2E_ADMIN_EMAIL/E2E_ADMIN_PASSWORD)
make e2e           # stack harus sudah berjalan (Opsi A atau B)
```

---

## 6. Struktur proyek

```
.
├── backend/                 Go API
│   ├── cmd/api/             entrypoint HTTP server
│   ├── cmd/manage/          CLI: migrate (+export SQL), admin, healthcheck
│   ├── internal/
│   │   ├── auth/            sesi, register/login, middleware peran, rate limit
│   │   ├── config/          load & validasi env
│   │   ├── httpx/           format respons/error, binding JSON, middleware
│   │   ├── server/          perakitan router (/healthz, /readyz, /api/v1)
│   │   ├── db/              pgx pool, WithTx; sqlcdb/ = hasil generate sqlc
│   │   ├── migrate/         runner migrasi (format kompatibel golang-migrate)
│   │   ├── storage/         S3 (SeaweedFS) + implementasi in-memory untuk test
│   │   ├── logx/            logger slog
│   │   └── testutil/        harness database test
│   ├── migrations/          NNNNNN_nama.up.sql / .down.sql (di-embed ke binary)
│   ├── queries/             SQL untuk sqlc
│   └── Dockerfile
├── frontend/                Next.js
│   ├── src/app/             halaman (App Router)
│   ├── src/components/      komponen UI
│   ├── src/lib/api/         apiFetch (browser), serverFetch (server), ApiError
│   ├── tests/e2e/           Playwright
│   └── Dockerfile
├── infra/
│   ├── docker-compose.yml   postgres + seaweedfs (+ profile "app": migrate, backend, frontend)
│   ├── postgres/init/       membuat database *_test saat inisialisasi pertama
│   ├── seaweedfs/           s3.json (dibuat oleh make infra-init, di-gitignore)
│   └── scripts/
├── database/                SQL siap pakai: schema, upgrade, rollback, seed_dev (lihat database/README.md)
├── docs/                    PLAN, PROGRESS, DECISIONS, api, DEPLOY, BACKUP, ADMIN_GUIDE
├── .env.example
└── Makefile
```

---

## 7. Troubleshooting

| Gejala | Penyebab & solusi |
|---|---|
| `port is already allocated` (5432/8080/3000/8333) | Port dipakai aplikasi lain. Ubah `POSTGRES_PORT`/`BACKEND_PORT`/`FRONTEND_PORT`/`S3_PORT` di `.env`; untuk PostgreSQL sesuaikan juga `DATABASE_URL` & `TEST_DATABASE_URL`. |
| `missing go.sum entry` | Jalankan `make setup` (menjalankan `go mod tidy`). Commit `backend/go.sum` yang dihasilkan. |
| Backend: `object storage tidak siap` | SeaweedFS belum siap atau kunci S3 di `.env` tidak sama dengan `infra/seaweedfs/s3.json`. Jalankan `make infra-init && make infra-restart`. |
| Backend: `database tidak dapat dijangkau` | `make infra-up` belum dijalankan, atau `DATABASE_URL` tidak cocok dengan `POSTGRES_*`. |
| Test: `database "mathsmp_test" does not exist` | Script init hanya berjalan saat volume pertama kali dibuat. Buat manual: `make psql` lalu `CREATE DATABASE mathsmp_test;` — atau `make infra-reset` (menghapus data). |
| Login gagal terus dengan `RATE_LIMITED` saat development | Naikkan `AUTH_RATE_LIMIT_PER_MINUTE` di `.env` lalu restart backend. Batas 5 login gagal per email berlaku 15 menit. |
| `make db-apply`: `Database sudah berisi migrasi (versi N)` | `schema.sql` hanya untuk DB kosong. Pakai file di `database/upgrade/` yang sesuai versi Anda, atau `make migrate-up`. |
| Test: `TEST_DATABASE_URL harus menunjuk database berakhiran _test` | Pengaman agar test tidak menghapus DB development. Gunakan DB `*_test`. |
| `go: downloading go1.27...` | Normal: Go mengunduh toolchain sesuai `go.mod`. |
| Frontend: halaman "Belum siap" | Backend tidak berjalan / tidak bisa menjangkau DB atau storage. Cek `curl localhost:8080/readyz` dan log backend. |
| Build Next.js: error `cookies()` di luar `<Suspense>` | Cache Components aktif: komponen yang membaca cookies/data per-request wajib dibungkus `<Suspense>`. Baca `frontend/node_modules/next/dist/docs/app/guides/authentication-with-cache-components.md`. |
| Login berhasil tetapi langsung keluar (HTTP) | Cookie `Secure` tidak dikirim lewat HTTP. Dev: `COOKIE_SECURE=false`; produksi: wajib HTTPS. |
| `port 8333` bentrok | Ubah `S3_PORT` dan `S3_ENDPOINT` di `.env`. |
| PostgreSQL 18 gagal start setelah upgrade dari volume lama | Image 18 memakai path volume `/var/lib/postgresql`. Volume dari versi lama tidak kompatibel; jalankan `make infra-reset` (dev). |

---

## 8. Untuk AI agent / pengembang berikutnya

1. Baca [`docs/PLAN.md`](docs/PLAN.md) §4 dan §7.
2. Penyimpangan dari rencana dicatat di [`docs/DECISIONS.md`](docs/DECISIONS.md).
3. Frontend: baca `frontend/AGENTS.md`.

## Akun contoh (khusus development)

`make seed-dev` (atau `go run ./cmd/manage seed dev` di `backend`) membuat:

| Email | Kata sandi | Peran |
|---|---|---|
| admin@mathsmp.test | AdminDev123! | Admin |
| siswa7@mathsmp.test | SiswaDev123 | Siswa kelas 7 |
| siswa8@mathsmp.test | SiswaDev123 | Siswa kelas 8 |

Konten contoh: 5 bab berisi 7 subbab (kelas 7, 8, 9); satu subbab masih draf.
