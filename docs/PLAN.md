# Rencana Implementasi — Aplikasi Latihan Soal Matematika SMP

> **Dokumen kerja untuk AI agent.** Disusun dari riwayat diskusi perancangan (e-learning matematika SMP, Next.js + Tailwind CSS + Go + PostgreSQL + SeaweedFS + YouTube embed, 2 admin), lalu dilengkapi dan dikoreksi hasil review (lihat §2).
>
> Versi dokumen: 1.1 · 13 Desember 2026 · Nama kerja proyek: **MathSMP** (`mathsmp`), silakan ganti.
>
> **Perubahan v1.1 (setelah setup awal Fase 0):** runner migrasi internal menggantikan library golang-migrate (format & tabel tetap kompatibel), font dari paket npm, Cache Components Next.js 16.5 aktif, middleware `DrainBody`, profile Docker Compose `app` + Dockerfile sejak Fase 0. Rinciannya di `docs/DECISIONS.md` (ADR-001 s.d. ADR-006).

---

## Daftar Isi

1. [Ringkasan Produk](#1-ringkasan-produk)
2. [Penyesuaian terhadap Hasil Diskusi](#2-penyesuaian-terhadap-hasil-diskusi)
3. [Tech Stack](#3-tech-stack)
4. [Arsitektur & Keputusan Teknis (Mengikat)](#4-arsitektur--keputusan-teknis-mengikat)
5. [Struktur Repositori](#5-struktur-repositori)
6. [Setup Awal](#6-setup-awal)
7. [Aturan Kerja AI Agent & Definition of Done](#7-aturan-kerja-ai-agent--definition-of-done)
8. [Peta Fase & Checklist Ringkas](#8-peta-fase--checklist-ringkas)
9. [Detail Task](#9-detail-task)
10. [Lampiran](#10-lampiran)

---

## 1. Ringkasan Produk

| Aspek | Keputusan |
|---|---|
| Tujuan | Aplikasi web responsif (*mobile-first*) untuk **latihan soal matematika SMP kelas 7, 8, 9**. Fokus utama latihan soal dan pembahasan, didukung ringkasan konsep dan video singkat dari YouTube. |
| Model bisnis | B2C akademik, **freemium**. Pengguna: siswa SMP. Pembayar: orang tua. Di MVP, akses premium diaktifkan **manual oleh admin**. Payment gateway masuk backlog. |
| Peran | `STUDENT` (siswa) dan `ADMIN` (2 orang: admin sistem/operasional dan admin konten/guru). Kedua admin punya hak akses yang sama. |
| Alur belajar | Pilih kelas → pilih bab → pilih **subbab** → **Ringkasan kilat + video singkat** → **Latihan bertahap** (Mudah → Sedang → HOTS) → **Pembahasan instan + video pembahasan**, atau hanya jumlah benar/salah bila kunci disembunyikan → **Rekap progres per subbab** |
| Konten | Ditulis admin/guru dalam Markdown + LaTeX (dirender KaTeX). Gambar soal disimpan di SeaweedFS. Video di-*host* di YouTube (Unlisted) dan ditampilkan lewat *embed*. |
| Bahasa | Seluruh teks UI **Bahasa Indonesia**. Kode, identifier, nama tabel dan kolom dalam **bahasa Inggris**. |
| Zona waktu | Disimpan sebagai UTC (`TIMESTAMPTZ`), ditampilkan dalam **WIB (Asia/Jakarta)**. |

**Di dalam lingkup MVP:** autentikasi, katalog kelas/bab, ringkasan + video, latihan soal pilihan ganda (bertahap, timer opsional, autosave), penilaian di server, pembahasan, dasbor progres, panel admin (bab, bank soal, gambar, live preview rumus), manajemen siswa, akses premium manual, hardening, deployment, dan backup.

**Di luar lingkup MVP (backlog, §10.C):** payment gateway otomatis, login Google/SSO, verifikasi email dan lupa password via email, sertifikat, forum/Q&A, gamifikasi, tryout CBT nasional, laporan untuk orang tua, aplikasi mobile native/offline.

---

## 2. Penyesuaian terhadap Hasil Diskusi

Tabel 22 item kebutuhan di akhir diskusi tetap jadi dasar. Pemetaan lengkap item → task ada di §10.D. Penyesuaian berikut dibuat agar urutan dependensi benar, aman, dan siap produksi:

| # | Penyesuaian | Alasan |
|---|---|---|
| 1 | Ditambahkan **Fase 0: fondasi** (repo, Docker Compose, scaffold Go/Next.js, tooling migrasi, harness test). | Tidak ada di diskusi, padahal semua task lain bergantung padanya. |
| 2 | Tabel `user_chapter_progress` (item #20) **dipindah ke depan**, sebelum endpoint pembahasan & progres (item #18). | Di urutan asli, item #18 memperbarui tabel yang baru dibuat di item #20, jadi dependensinya terbalik. |
| 3 | Logging, validasi input, dan error handling (item #22) **dipindah ke fondasi** (T-004). Hardening tambahan ada di T-701. | Semua endpoint harus memakai format error dan validasi yang sama sejak endpoint pertama. Kalau ditaruh di akhir, semua endpoint harus di-*refactor*. |
| 4 | Ditambahkan tabel `sessions` (sesi berbasis token *opaque* yang disimpan di DB, cookie `HttpOnly`). | Diskusi menyebut "verifikasi token/sesi" tanpa skema. Sesi di DB membuat logout, nonaktifkan akun, dan reset password langsung efektif (bisa dicabut). |
| 5 | Akun admin dibuat lewat **CLI**, bukan registrasi publik. | Hanya ada 2 admin. Endpoint registrasi admin publik adalah celah keamanan. |
| 6 | `questions.image_url` diganti `image_asset_id` (FK ke `media_assets`), dan gambar disajikan lewat endpoint backend `/api/v1/media/{id}`. | SeaweedFS tidak perlu diekspos ke internet, URL tidak rusak jika domain/storage pindah, dan tipe file divalidasi di server. |
| 7 | Ditambahkan status konten `is_published` dan `archived_at` (*soft delete*) pada bab dan soal. | Soal draf tidak boleh terlihat siswa. Menghapus soal yang sudah pernah dikerjakan akan merusak riwayat latihan. |
| 8 | `user_chapter_progress` ditambah `last_score`, `total_correct`, `total_answered`. | Supaya `accuracy_pct` kumulatif bisa dihitung inkremental dengan benar, dan "topik yang perlu diulang" punya dasar yang jelas. |
| 9 | Format konten ditetapkan: **Markdown + LaTeX** (`$...$` / `$$...$$`), HTML mentah tidak dirender. | Diskusi hanya menyebut KaTeX. Format yang jelas dibutuhkan untuk editor, preview, dan pencegahan XSS. |
| 10 | YouTube memakai mode privasi `youtube-nocookie.com` + *facade* thumbnail, dengan `Referrer-Policy` yang kompatibel. | Pengguna adalah anak di bawah umur dan banyak memakai HP spesifikasi rendah. *Embed* YouTube bisa gagal jika referrer diblokir. |
| 11 | **Freemium + akses premium manual** (Fase 6). | Freemium adalah model bisnis yang dipilih di diskusi, tetapi tidak muncul di tabel kebutuhan. Payment gateway otomatis dijadikan backlog. |
| 12 | Manajemen siswa oleh admin (nonaktifkan, reset password, ubah kelas), statistik dasbor, siswa bisa ganti password/kelas. | Diskusi menyebut admin "mengelola akun/pengguna". Belum ada infrastruktur email, jadi reset password dilakukan admin. |
| 13 | Persetujuan orang tua/wali saat registrasi + halaman kebijakan privasi. | Siswa SMP tergolong anak. UU PDP (UU 27/2022) Pasal 25 mewajibkan persetujuan orang tua/wali untuk pemrosesan data pribadi anak. |
| 14 | Ditambahkan seeder data contoh, suite E2E, Docker produksi + Caddy (HTTPS), backup/restore, dan CI. | Dibutuhkan agar AI agent bisa menguji setiap task dan aplikasi benar-benar bisa dirilis. |
| 15 | Pilihan framework Go dikunci ke **Gin** (diskusi menyebut Gin/Echo/Fiber). Akses DB memakai **pgx + sqlc**, migrasi memakai runner internal berformat **golang-migrate** (ADR-001). | AI agent butuh satu keputusan pasti, bukan opsi. |

---

## 3. Tech Stack

> **Kebijakan versi:** saat instalasi pertama, *pin* versi persis (lockfile / `go.mod` / tag image Docker). Catat semua versi terpasang di `docs/DECISIONS.md`. Jangan memakai tag `latest` untuk image produksi.

| Lapisan | Teknologi | Versi target | Catatan / alasan |
|---|---|---|---|
| Frontend framework | **Next.js** (App Router) + React + TypeScript `strict` | Next.js 16.5.x, React 19.x | Next.js 16: file `middleware.ts` diganti **`proxy.ts`**. `params`, `searchParams`, dan `cookies()` bersifat async. **Cache Components aktif** (default 16.5): pembacaan `cookies()`/data per-request wajib di dalam `<Suspense>`. Dokumentasi versi terpasang: `node_modules/next/dist/docs/`. |
| Styling | **Tailwind CSS** | v4.x | Konfigurasi CSS-first (`@import "tailwindcss";` + `@theme`). |
| Render rumus | **KaTeX** + `react-markdown` + `remark-math` + `rehype-katex` + `remark-gfm` | KaTeX 0.16.x | Cepat dan bisa render di server. |
| Form & validasi FE | `react-hook-form` + `zod` | terbaru | Aturan validasi dicerminkan dari backend. |
| Utilitas FE | `clsx` + `tailwind-merge` | terbaru | Helper `cn()`. |
| Test FE | **Vitest** + Testing Library + jsdom; **Playwright** (E2E) + `@axe-core/playwright` | terbaru | Profil E2E: desktop Chromium + mobile (Pixel 7). |
| Backend | **Go** + **Gin** | Go 1.27.x, Gin v1 terbaru | Satu binary API + satu binary CLI (`manage`). |
| Driver & query DB | **pgx v5** + **sqlc** | pgx v5, sqlc v1.x | Query SQL eksplisit dengan kode Go *type-safe*. |
| Migrasi | Runner internal `internal/migrate` (format file & tabel `schema_migrations` kompatibel golang-migrate; file SQL di-*embed*) | — | Dijalankan lewat `manage migrate up/down/status/force/new`. Lihat ADR-001. |
| Validasi BE | `go-playground/validator` v10 (bawaan Gin binding) | v10 | Pesan error dipetakan ke Bahasa Indonesia. |
| Logging | `log/slog` (JSON di produksi, teks di dev) | stdlib | |
| Hash password | `golang.org/x/crypto/bcrypt` | cost 12 | |
| Rate limiting | `golang.org/x/time/rate` (in-memory) | | Cukup untuk 1 instance. |
| Klien object storage | **minio-go v7** (S3 API) | v7 | S3-compatible, jadi bisa pindah ke R2/MinIO tanpa ubah kode. |
| Database | **PostgreSQL** | **18.x** | Versi 19 baru rilis November 2026. Gunakan 18 yang sudah matang, upgrade nanti. |
| Object storage | **SeaweedFS** (`weed server -s3`) | rilis 4.x terbaru (pin tag) | Untuk gambar soal, grafik, dan bangun ruang. |
| Video | **YouTube embed** (`youtube-nocookie.com`) | — | Video *Unlisted* dengan opsi "izinkan penyematan" aktif. |
| Reverse proxy (prod) | **Caddy 2** | 2.x | HTTPS otomatis (Let's Encrypt), routing `/api/*` → Go. |
| Kontainer | Docker Engine + Docker Compose v2 | 24+ | |
| Runtime JS / package manager | Node.js LTS (≥ 24) + **pnpm** (via corepack) | pnpm 10.x | Next.js 16 mensyaratkan Node ≥ 20.9. |
| Lint & keamanan | golangci-lint v2, `govulncheck`, ESLint (flat config, CLI `eslint .`), Prettier, `pnpm audit` | | `next lint` tidak dipakai (sudah deprecated). |
| CI | GitHub Actions | | |
| Load test (opsional) | k6 | | Dipakai di T-701. |

---

## 4. Arsitektur & Keputusan Teknis (Mengikat)

> Bagian ini **wajib dipatuhi** semua task. Penyimpangan hanya boleh jika benar-benar terpaksa (misalnya API pustaka berubah), dan harus dicatat dengan alasannya di `docs/DECISIONS.md`.

### 4.1 Diagram Arsitektur

```
                 ┌──────────────────────────── Produksi ────────────────────────────┐
Browser (HP/PC)  │                                                                  │
   │ HTTPS       │   ┌────────┐  /api/*   ┌──────────────┐   SQL   ┌──────────────┐ │
   └────────────────►│ Caddy  │──────────►│ Go API (Gin) │────────►│ PostgreSQL 18│ │
                 │   │ :443   │           │ :8080        │         └──────────────┘ │
                 │   └───┬────┘           │              │  S3 API ┌──────────────┐ │
                 │       │ /* (lainnya)   │              │────────►│ SeaweedFS    │ │
                 │       ▼                └──────▲───────┘         │ (internal)   │ │
                 │   ┌──────────┐  SSR fetch     │                 └──────────────┘ │
                 │   │ Next.js  │────────────────┘ (jaringan internal Docker)       │
                 │   │ :3000    │                                                   │
                 │   └──────────┘                                                   │
                 └──────────────────────────────────────────────────────────────────┘
Browser ──iframe──► www.youtube-nocookie.com (langsung, setelah siswa klik thumbnail)

Development: browser → Next.js :3000 → (rewrites /api/v1/*) → Go :8080
             Go → PostgreSQL :5432 & SeaweedFS S3 :8333 (Docker Compose, bind 127.0.0.1)
```

- Browser **selalu** mengakses API secara *same-origin* (`/api/v1/...`), jadi cookie sesi bersifat first-party dan **tidak perlu CORS**.
- Server Components Next.js memanggil Go langsung via `BACKEND_INTERNAL_URL` dan meneruskan header `Cookie`.
- SeaweedFS **tidak pernah** diekspos ke publik. Gambar disajikan oleh Go di `/api/v1/media/{id}`.

### 4.2 Autentikasi & Sesi

| Item | Keputusan |
|---|---|
| Mekanisme | Sesi di server. Token acak 32 byte (`crypto/rand`) di-*encode* base64url dan dikirim sebagai cookie. Yang disimpan di DB **hanya SHA-256 token** (`sessions.token_hash`). |
| Cookie | Nama `msmp_session`; atribut `HttpOnly; Path=/; SameSite=Lax; Max-Age=SESSION_TTL`, dan `Secure` jika `COOKIE_SECURE=true` (wajib di produksi). |
| Masa berlaku | `SESSION_TTL` default `168h` (7 hari), absolut. Sesi kedaluwarsa dibersihkan oleh job per jam. |
| Password | bcrypt cost 12, panjang 8–72 **byte** (lebih dari 72 ditolak, bukan dipotong diam-diam). |
| Proteksi CSRF | `SameSite=Lax` + **cek header `Origin`** untuk POST/PUT/PATCH/DELETE: jika ada dan tidak termasuk `ALLOWED_ORIGINS`, tolak dengan 403. |
| Rate limit | `/auth/login` & `/auth/register`: 10 request/menit per IP. Login gagal: 5 kali per 15 menit per email. Keduanya → 429 + header `Retry-After`. |
| Otorisasi | Middleware `RequireAuth` (401) dan `RequireRole(...)` (403). Resource milik siswa lain dibalas **404** (bukan 403) agar keberadaannya tidak bocor. |
| Admin | Hanya dibuat lewat CLI `manage admin create`. Tidak ada endpoint publik pembuatan admin. |

### 4.3 Konvensi API

- Base path: `/api/v1`. JSON `snake_case`. ID berupa **UUID** string. Waktu dalam **RFC 3339 UTC**.
- Respons sukses: `{"data": <objek|array>}`. Untuk list berhalaman: `{"data": [...], "meta": {"page": 1, "page_size": 20, "total": 134}}`.
- Paginasi: `?page=1&page_size=20` (maks 100).
- Respons error (selalu JSON, termasuk 404/405/500):

```json
{
  "error": {
    "code": "VALIDATION_ERROR",
    "message": "Data yang dikirim tidak valid.",
    "details": [{ "field": "email", "message": "format email tidak valid" }]
  },
  "request_id": "0b9c2f0e-..."
}
```

- Setiap respons membawa header `X-Request-ID`. Body JSON dibatasi 1 MiB. Field tak dikenal ditolak (400).
- Status: 200 OK, 201 Created, 204 No Content, 400 JSON rusak, 401, 403, 404, 409 konflik state, 413, 415, **422 validasi**, 429, 500, 503.
- Setiap endpoint baru **wajib** didokumentasikan di `docs/api.md`.

### 4.4 Kode Error Standar

| Kode | HTTP | Kapan |
|---|---|---|
| `BAD_REQUEST` | 400 | JSON rusak / field tak dikenal |
| `UNAUTHENTICATED` | 401 | Belum login / sesi tidak valid |
| `INVALID_CREDENTIALS` | 401 | Email atau password salah |
| `FORBIDDEN` | 403 | Peran tidak berhak |
| `FORBIDDEN_ORIGIN` | 403 | Header `Origin` tidak diizinkan |
| `NOT_ADMIN` | 403 | Login di portal admin dengan akun non-admin |
| `ACCOUNT_DISABLED` | 403 | Akun dinonaktifkan |
| `PREMIUM_REQUIRED` | 403 | Bab premium, siswa belum punya akses premium (Fase 6) |
| `RETRY_NOT_ALLOWED` | 409 | Latihan subbab hanya sekali (Fase 8) |
| `ATTEMPT_IN_PROGRESS` | 409 | Masih ada attempt berjalan (Fase 8) |
| `NOT_FOUND` | 404 | Resource tidak ada / bukan milik pengguna |
| `METHOD_NOT_ALLOWED` | 405 | |
| `EMAIL_TAKEN` | 409 | Email sudah terdaftar |
| `NO_QUESTIONS_AVAILABLE` | 409 | Tidak ada soal terbit untuk kriteria latihan |
| `ATTEMPT_ALREADY_SUBMITTED` | 409 | Mengubah jawaban pada latihan yang sudah dikumpulkan |
| `ATTEMPT_EXPIRED` | 409 | Menyimpan jawaban setelah waktu habis |
| `ATTEMPT_NOT_SUBMITTED` | 409 | Meminta pembahasan sebelum dikumpulkan |
| `OPTION_IN_USE` | 409 | Menghapus opsi jawaban yang pernah dipilih siswa |
| `PAYLOAD_TOO_LARGE` | 413 | Body/berkas melebihi batas |
| `UNSUPPORTED_MEDIA_TYPE` | 415 | Berkas bukan PNG/JPEG/WEBP |
| `VALIDATION_ERROR` | 422 | Validasi field gagal |
| `PUBLISH_REQUIREMENTS_NOT_MET` | 422 | Syarat terbit bab/soal belum terpenuhi |
| `RATE_LIMITED` | 429 | Terlalu banyak request |
| `INTERNAL_ERROR` | 500 | Error tak terduga (detail hanya di log) |
| `SERVICE_UNAVAILABLE` | 503 | Dependensi (DB/storage) mati |

### 4.5 Format Konten

- Semua teks konten (ringkasan bab, soal, opsi, pembahasan) memakai **Markdown (GFM) + LaTeX**: inline `$...$`, blok `$$...$$`.
- **HTML mentah tidak dirender** (tanpa `rehype-raw`). KaTeX dijalankan dengan `trust: false`.
- Gambar di Markdown hanya dirender jika `src` diawali `/api/v1/media/`. Gambar utama soal disimpan di field `image_asset_id`.
- Simbol dolar sebagai mata uang ditulis `\$`. Rupiah tidak bermasalah.

### 4.6 Aturan Bisnis Inti

| Aturan | Nilai |
|---|---|
| Tingkat kesulitan | `EASY` = "Mudah", `MEDIUM` = "Sedang", `HOTS` = "HOTS" |
| Tipe soal (MVP) | Pilihan ganda **satu jawaban benar**, 2–5 opsi, label A–E sesuai urutan |
| Syarat terbit **subbab** | Judul 3–150 karakter, ringkasan ≥ 20 karakter. Bab tanpa subbab terbit tidak tampil ke siswa |
| Syarat terbit **soal** | Subbab tidak diarsipkan, tepat 1 kunci, 2–5 opsi, **pembahasan wajib diisi** |
| Visibilitas siswa | Hanya bab/subbab/soal `is_published = true` dan `archived_at IS NULL` |
| Hapus konten | Selalu **arsip** (*soft delete*), bisa dipulihkan sebagai draf |
| Sesi latihan | 5–20 soal (default 10). Mode `EASY`/`MEDIUM`/`HOTS`/`MIXED`. Mode `MIXED` ("Bertahap") mengurutkan soal Mudah → Sedang → HOTS, acak di dalam tiap tingkat. Jika soal tersedia lebih sedikit dari yang diminta, pakai semua yang ada. |
| Timer | Total waktu per subbab (`practice_time_limit_minutes`, 0 = tanpa waktu; ADR-018), toleransi simpan 10 detik setelah `expires_at`. Saat waktu habis, klien mengumpulkan otomatis. |
| Jawaban | Disimpan otomatis per soal (autosave). Kunci jawaban **hanya** dievaluasi di server dan tidak pernah dikirim sebelum latihan dikumpulkan. |
| Skor | `score = round(benar × 100 / total)` (pembulatan setengah ke atas). Soal tak dijawab dihitung salah. Contoh: 7/10 → 70, 2/3 → 67, 1/3 → 33. |
| Submit | Idempoten: submit kedua mengembalikan hasil yang sama, progres tidak dihitung ganda. |
| Kunci & pengulangan | `reveal_answers = true`: kunci dan pembahasan tampil setelah dikumpulkan, latihan hanya **sekali**. `false`: hanya jumlah benar/salah, **boleh mengulang** (ADR-019) |
| Progres per subbab | `best_score` = maks, `last_score` = terakhir, `accuracy_pct` = Σbenar / Σsoal × 100 (2 desimal, kumulatif) |
| Perlu diulang | `last_score < 70` (konstanta `MASTERY_THRESHOLD = 70`) |
| Edit soal setelah dipakai | Teks dan kunci boleh diubah. Skor historis **tidak** dihitung ulang (ditandai `key_changed` di pembahasan). Opsi yang pernah dipilih siswa tidak boleh dihapus (`OPTION_IN_USE`). |
| Premium (Fase 6) | Subbab bertanda `is_premium` hanya bisa dipakai latihan oleh siswa dengan *grant* premium aktif. Admin selalu punya akses. |

### 4.7 Konvensi Kode

- **Go:** layering `handler → service → repository (sqlc Queries)`. Dependensi eksternal (storage, clock) lewat interface agar mudah di-*fake* di test. Semua query diberi context timeout 5 detik. Error dibungkus dengan `fmt.Errorf("...: %w", err)`.
- **Next.js:** Server Components untuk fetch data awal (`serverFetch`). Client Components untuk interaksi (`apiFetch`). Tidak memakai Server Actions untuk mutasi API. Semua mutasi lewat `/api/v1` agar cek Origin dan sesi konsisten.
- **Migrasi DB:** jangan pernah mengubah file migrasi yang sudah di-commit. Buat migrasi baru. Setiap `.up.sql` wajib punya `.down.sql` yang benar.
- **Commit:** satu task = satu commit (atau beberapa commit dengan prefix sama), format `feat(T-xxx): ringkasan`.

---

## 5. Struktur Repositori

```
mathsmp/
├── backend/
│   ├── cmd/
│   │   ├── api/main.go              # server HTTP
│   │   └── manage/main.go           # CLI: migrate, admin, seed
│   ├── internal/
│   │   ├── config/                  # load & validasi env
│   │   ├── httpx/                   # respons, AppError, middleware umum
│   │   ├── db/                      # pool, WithTx; sqlcdb/ (hasil generate sqlc)
│   │   ├── auth/                    # sesi, register/login, middleware peran
│   │   ├── youtube/                 # normalisasi video ID
│   │   ├── storage/                 # interface + implementasi S3 (minio-go)
│   │   ├── media/                   # upload & penyajian gambar
│   │   ├── content/                 # bab & soal (admin + katalog siswa)
│   │   ├── practice/                # sesi latihan, penilaian, pembahasan
│   │   ├── progress/                # progres & riwayat
│   │   ├── admin/                   # statistik & manajemen siswa
│   │   ├── premium/                 # akses premium (Fase 6)
│   │   └── testutil/                # harness DB test
│   ├── migrations/                  # 000001_init.up.sql / .down.sql, ... (+ embed.go)
│   ├── queries/                     # *.sql untuk sqlc
│   ├── sqlc.yaml
│   ├── .golangci.yml
│   ├── Dockerfile
│   └── go.mod
├── frontend/
│   ├── src/
│   │   ├── app/
│   │   │   ├── (public)/            # /, /masuk, /daftar, /privasi, /premium
│   │   │   ├── (student)/           # /belajar/..., /latihan/..., /progres, /akun
│   │   │   ├── admin/masuk/
│   │   │   └── admin/(panel)/       # /admin, /admin/bab, /admin/soal, /admin/siswa
│   │   ├── components/{ui,content,quiz,admin,layout}/
│   │   ├── lib/{api,auth,youtube.ts,format.ts,cn.ts}
│   │   └── proxy.ts                 # route guard optimistik (Next.js 16)
│   ├── tests/{unit,e2e}/
│   ├── next.config.ts
│   ├── playwright.config.ts
│   ├── vitest.config.ts
│   └── Dockerfile
├── infra/
│   ├── docker-compose.yml           # dev: postgres + seaweedfs
│   ├── docker-compose.prod.yml
│   ├── postgres/init/01-create-test-db.sh
│   ├── seaweedfs/s3.json.tmpl       # s3.json (hasil render) di-gitignore
│   ├── caddy/Caddyfile
│   └── scripts/{render-s3-config.sh,backup.sh,restore.sh}
├── testdata/youtube_cases.json      # fixture bersama Go & TypeScript
├── docs/{PLAN.md,PROGRESS.md,DECISIONS.md,api.md,DEPLOY.md,BACKUP.md,ADMIN_GUIDE.md}
├── .github/workflows/ci.yml
├── .env.example
├── Makefile
└── README.md
```

---

## 6. Setup Awal

### 6.1 Prasyarat Mesin Pengembangan

| Tool | Versi | Cek |
|---|---|---|
| Git | 2.40+ | `git --version` |
| Docker Engine + Compose v2 | 24+ | `docker compose version` |
| Go | 1.27.x | `go version` |
| Node.js | LTS ≥ 24 | `node -v` |
| pnpm | 10.x (`corepack enable`) | `pnpm -v` |
| make | apa saja | `make -v` |
| sqlc | v1.x (`go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest`) | `sqlc version` |
| golangci-lint | v2.x (instal binary sesuai dokumentasi resmi) | `golangci-lint version` |
| govulncheck | terbaru (`go install golang.org/x/vuln/cmd/govulncheck@latest`) | `govulncheck -version` |
| Browser Playwright | — (`pnpm --dir frontend exec playwright install --with-deps chromium`) | — |
| psql client (opsional) | 18 | `psql --version` |
| k6 (opsional, T-701) | terbaru | `k6 version` |

### 6.2 Variabel Lingkungan (`.env.example` di root)

Satu file `.env` di root dipakai backend, frontend, dan Docker Compose (di-`source` oleh Makefile).

```dotenv
# ===== Umum =====
APP_ENV=development                 # development | test | production

# ===== PostgreSQL (docker compose) =====
POSTGRES_USER=mathsmp
POSTGRES_PASSWORD=ganti_password_dev
POSTGRES_DB=mathsmp
DATABASE_URL=postgres://mathsmp:ganti_password_dev@127.0.0.1:5432/mathsmp?sslmode=disable
TEST_DATABASE_URL=postgres://mathsmp:ganti_password_dev@127.0.0.1:5432/mathsmp_test?sslmode=disable

# ===== SeaweedFS (S3 gateway) =====
S3_ENDPOINT=127.0.0.1:8333
S3_ACCESS_KEY=dev_access_key_ganti
S3_SECRET_KEY=dev_secret_key_ganti_minimal_32_karakter
S3_BUCKET=mathsmp-media
S3_USE_SSL=false

# ===== Backend =====
HTTP_ADDR=:8080
LOG_LEVEL=debug                     # debug | info | warn | error
SESSION_TTL=168h
COOKIE_SECURE=false                 # true di produksi
ALLOWED_ORIGINS=http://localhost:3000
TRUSTED_PROXIES=127.0.0.1,::1
MAX_UPLOAD_BYTES=5242880            # 5 MiB

# ===== Frontend =====
BACKEND_INTERNAL_URL=http://127.0.0.1:8080
NEXT_PUBLIC_APP_NAME=MathSMP
NEXT_PUBLIC_CONTACT_URL=https://wa.me/62xxxxxxxxxx   # dipakai di Fase 6
```

### 6.3 Langkah Pertama Kali

Perintah berikut berlaku penuh setelah task yang disebut di komentar selesai.

```bash
cp .env.example .env              # isi password/secret sendiri
make infra-init                   # render infra/seaweedfs/s3.json dari .env     (T-002)
make infra-up                     # jalankan postgres + seaweedfs                 (T-002)
make migrate-up                   # jalankan migrasi                              (T-005)
make sqlc                         # generate kode query                           (T-005)
ADMIN_PASSWORD='...' make admin-create NAME="Admin Sistem" EMAIL=admin1@contoh.id   # (T-103)
make seed-dev                     # data contoh (khusus development)              (T-207)
make dev-backend                  # terminal 1 → http://localhost:8080            (T-003)
make dev-frontend                 # terminal 2 → http://localhost:3000            (T-006)
```

### 6.4 Target Makefile (dibuat bertahap)

| Target | Fungsi | Dibuat di |
|---|---|---|
| `help` | Daftar target | T-001 |
| `infra-init`, `infra-up`, `infra-down`, `infra-logs`, `infra-reset` | Infrastruktur dev | T-002 |
| `dev-backend` | `go run ./cmd/api` dengan env dari `.env` | T-003 |
| `migrate-up`, `migrate-down`, `migrate-new name=x`, `sqlc`, `test-backend`, `lint-backend` | DB & backend | T-005 |
| `dev-frontend`, `test-frontend`, `lint-frontend`, `e2e` | Frontend | T-006 |
| `admin-create`, `admin-reset-password` | Akun admin | T-103 |
| `seed-dev`, `e2e-reset` | Data contoh | T-207 / T-702 |
| `check` | lint + typecheck + test backend & frontend (wajib hijau di setiap task) | T-006 (diperbarui terus) |
| `backup`, `restore` | Operasional | T-704 |

---

## 7. Aturan Kerja AI Agent & Definition of Done

### 7.1 Aturan Kerja

1. **Kerjakan task berurutan** sesuai nomor. Jangan mulai task yang dependensinya belum dicentang `[x]`.
2. Sebelum mulai, baca §4. Keputusan di sana **mengikat**.
3. **Jangan mengubah migrasi yang sudah di-commit.** Buat migrasi baru.
4. Setiap endpoint baru wajib punya **test integrasi** dan entri di `docs/api.md`.
5. **Jangan melemahkan keamanan demi membuat test lulus** (mematikan cek Origin, mengirim kunci jawaban ke klien, menonaktifkan validasi, dan sejenisnya).
6. Test otomatis **tidak boleh bergantung pada internet**. Di Playwright, request ke `i.ytimg.com` dan `youtube-nocookie.com` di-*route* ke placeholder lokal. Pengecekan video asli ditandai sebagai *manual*.
7. Jangan menambah dependensi besar di luar §3 tanpa mencatatnya di `docs/DECISIONS.md`.
8. Data contoh soal **harus benar secara matematis**.
9. Jangan pernah commit `.env`, `infra/seaweedfs/s3.json`, atau kredensial apa pun.
10. Jika sebuah test gagal dan tidak bisa diperbaiki setelah **3 pendekatan berbeda**, berhenti. Catat blocker di `docs/PROGRESS.md` dan jangan lanjut ke task berikutnya.
11. Semua halaman UI diuji minimal pada lebar **360 px** (HP) dan **1280 px** (desktop).

### 7.2 Definition of Done (berlaku untuk setiap task)

- [ ] Semua butir **"Ekspektasi hasil saat testing"** pada task tersebut terverifikasi.
- [ ] `make check` hijau (lint, typecheck, unit test, dan integration test backend + frontend) sebagai **uji regresi**.
- [ ] Migrasi baru bisa `up → down → up` tanpa error (untuk task bertipe DB).
- [ ] `docs/api.md` diperbarui (untuk task bertipe Backend).
- [ ] Entri baru di `docs/PROGRESS.md`: tanggal, ID task, ringkasan perubahan, perintah test yang dijalankan beserta hasilnya, dan catatan.
- [ ] Checklist di `docs/PLAN.md` dicentang, lalu commit `feat(T-xxx): ...`.

---

## 8. Peta Fase & Checklist Ringkas

```
Fase 0 Fondasi ─► Fase 1 Auth ─► Fase 2 Data & API Konten ─► Fase 3 Admin UI Konten
                                        │
                                        └─► Fase 4 Katalog Siswa ─► Fase 5 Latihan & Progres
                                                                          │
                                       Fase 6 Admin Ops & Freemium ◄──────┘
                                                  │
                                                  └─► Fase 7 Hardening, E2E, Deploy, Backup, CI
```

| ID | Tipe | Task | Dependensi |
|---|---|---|---|
| **Fase 0: Fondasi** — *sudah diimplementasikan di paket setup awal; selesaikan butir verifikasi di `docs/PROGRESS.md` lalu centang* | | | |
| [ ] T-001 | Setup | Inisialisasi repositori & dokumen kerja | — |
| [ ] T-002 | Infra | Docker Compose dev: PostgreSQL 18 + SeaweedFS | T-001 |
| [ ] T-003 | Backend | Scaffold Go API: config, server, health check, storage client | T-002 |
| [ ] T-004 | Backend | Fondasi lintas-fitur: respons, error, validasi, logging, middleware | T-003 |
| [ ] T-005 | DB | Tooling migrasi, sqlc & harness test database | T-003 |
| [ ] T-006 | UI | Scaffold Next.js 16 + Tailwind v4 + API client + tooling test | T-001, T-004 |
| **Fase 1: Autentikasi** | | | |
| [x] T-101 | DB | Tabel `users` & `sessions` | T-005 |
| [x] T-102 | Backend | Register, login, logout, me + middleware sesi & peran + rate limit | T-004, T-101 |
| [x] T-103 | Backend | CLI manajemen akun admin | T-102 |
| [x] T-104 | UI | Komponen UI dasar, layout & landing page | T-006 |
| [x] T-105 | UI | Halaman login & registrasi siswa | T-102, T-104 |
| [x] T-106 | UI | Login admin, route guard & navigasi akun/logout | T-103, T-105 |
| **Fase 2: Data & API Konten** | | | |
| [x] T-201 | DB | Tabel `grades` & `chapters` | T-101 |
| [x] T-202 | DB | Tabel `media_assets`, `questions`, `question_options` | T-201 |
| [x] T-203 | Backend | Normalisasi YouTube video ID + fixture bersama | T-004 |
| [x] T-204 | Backend | Integrasi SeaweedFS: unggah & sajikan gambar | T-102, T-202 |
| [x] T-205 | Backend | CRUD admin bab | T-102, T-202, T-203 |
| [x] T-206 | Backend | CRUD admin soal & opsi jawaban | T-204, T-205 |
| [x] T-207 | Backend | Seeder data contoh (development) | T-103, T-206 |
| **Fase 3: Admin UI Konten** | | | |
| [x] T-301 | UI | Renderer Markdown + KaTeX + gambar | T-104, T-204 |
| [x] T-302 | UI | Komponen YouTube embed + normalisasi sisi klien | T-104, T-203 |
| [x] T-303 | UI | Panel admin: dasbor dasar & manajemen bab | T-106, T-205, T-301, T-302 |
| [x] T-304 | UI | Panel admin: bank soal, form soal, unggah gambar | T-206, T-207, T-303 |
| [x] T-305 | UI | Live preview soal/materi + toolbar rumus | T-304 |
| **Fase 4: Katalog Siswa** | | | |
| [x] T-401 | Backend | Endpoint katalog kelas, bab & materi | T-102, T-206, T-207 |
| [x] T-402 | UI | Pemilihan kelas & bab | T-106, T-401 |
| [x] T-403 | UI | Halaman bab: ringkasan konsep & video singkat | T-301, T-302, T-402 |
| **Fase 5: Latihan, Penilaian & Progres** | | | |
| [x] T-501 | DB | Tabel `quiz_attempts`, `attempt_answers`, `user_chapter_progress` | T-202 |
| [x] T-502 | Backend | Sesi latihan: mulai, ambil, simpan jawaban | T-401, T-501 |
| [x] T-503 | Backend | Submit, penilaian otomatis & pembaruan progres | T-206, T-502 |
| [x] T-504 | Backend | Pembahasan, rekap progres & riwayat | T-503 |
| [x] T-505 | UI | Mulai latihan & player soal interaktif | T-305, T-403, T-503 |
| [x] T-506 | UI | Hasil, pembahasan instan & video pembahasan | T-504, T-505 |
| [x] T-507 | UI | Dasbor progres & akurasi per bab | T-402, T-504 |
| **Fase 6: Operasional Admin & Freemium (tambahan)** | | | |
| [x] T-601 | Backend | Statistik admin, manajemen siswa, akun mandiri siswa | T-504 |
| [x] T-602 | UI | Dasbor statistik, halaman siswa (admin), halaman akun (siswa) | T-303, T-601 |
| [x] T-603 | DB+Backend | Bab premium & akses premium manual | T-601 |
| [x] T-604 | UI | Tampilan terkunci, halaman premium, kelola premium | T-507, T-602, T-603 |
| **Fase 7: Hardening & Rilis** | | | |
| [ ] T-701 | Backend+UI | Hardening keamanan, aksesibilitas & kinerja | T-604 |
| [x] T-702 | Test | Suite E2E alur lengkap (regresi) | T-701 |
| [ ] T-703 | Ops | Docker produksi, Caddy (HTTPS) & compose produksi | T-702 |
| [ ] T-704 | Ops | Backup & restore (PostgreSQL + SeaweedFS) | T-703 |
| [ ] T-705 | Ops | CI pipeline & dokumentasi akhir | T-704 |

---

Fase 8 (bab → subbab, aturan latihan baru, tambah siswa): lihat [PLAN-FASE-8.md](PLAN-FASE-8.md). Dokumen itu menggantikan alur belajar, aturan latihan, skema, dan endpoint di dokumen ini bila berbeda.

## 9. Detail Task

> Format setiap task: **Dependensi**, **Asal** (nomor item diskusi), **Deskripsi**, **Spesifikasi**, **Ekspektasi hasil saat testing** (checklist yang harus dibuktikan), dan **Artefak**.

---

## FASE 0 — FONDASI

### [ ] T-001 · Setup · Inisialisasi repositori & dokumen kerja

**Dependensi:** —  ·  **Asal:** tambahan

**Deskripsi:** Menyiapkan monorepo dengan struktur §5 beserta dokumen kerja yang dipakai agent untuk mencatat progres dan keputusan.

**Spesifikasi:**
- `git init`. Buat folder kosong sesuai §5 (diisi bertahap oleh task berikutnya; boleh berisi `.gitkeep`).
- `.gitignore`: `node_modules/`, `.next/`, `out/`, `coverage/`, `playwright-report/`, `test-results/`, `bin/`, `*.log`, `.env`, `.env.*`, lalu pola negasi `!.env.example` dan `!.env.production.example` agar kedua template tetap ter-commit, `infra/seaweedfs/s3.json`, `backups/`.
- `.editorconfig`: UTF-8, LF, indent 2 spasi (Go memakai tab).
- `README.md`: deskripsi singkat dan tautan ke `docs/PLAN.md` §6.
- `docs/PLAN.md`: salinan dokumen ini (sumber checklist yang dicentang agent).
- `docs/PROGRESS.md`: template entri (`## YYYY-MM-DD · T-xxx · judul`, lalu Perubahan / Test / Catatan).
- `docs/DECISIONS.md`: template ADR singkat (Konteks, Keputusan, Konsekuensi) + tabel "Versi terpasang".
- `docs/api.md`: kerangka berisi konvensi §4.3, kode error §4.4, dan tabel endpoint yang masih kosong.
- `Makefile` dengan target `help` (mencetak target yang punya komentar `## deskripsi`).
- `.env.example` sesuai §6.2.

**Ekspektasi hasil saat testing:**
- [ ] `make help` menampilkan daftar target beserta deskripsinya.
- [ ] `git check-ignore -v .env infra/seaweedfs/s3.json` mengembalikan aturan yang cocok untuk kedua path.
- [ ] `git check-ignore .env.example` **tidak** mengembalikan apa pun (file ikut ter-commit).
- [ ] Commit awal berhasil dan `git status` bersih.

**Artefak:** `.gitignore`, `.editorconfig`, `README.md`, `Makefile`, `.env.example`, `docs/*.md`

---

### [x] T-002 · Infra · Docker Compose dev: PostgreSQL 18 + SeaweedFS

**Dependensi:** T-001  ·  **Asal:** tambahan (diskusi: "Docker di VPS")

**Deskripsi:** Menyediakan database dan object storage lokal yang identik konfigurasinya dengan produksi.

**Spesifikasi:**
- `infra/docker-compose.yml` (project name `mathsmp`). *(v1.1: ditambah profile `app` — migrate, backend, frontend — lihat ADR-005.)*
  - **postgres:** image `postgres:18` (pin minor, misalnya `18.7`). Env dari `.env`. Port `127.0.0.1:5432:5432`. Volume `pg_data:/var/lib/postgresql` (image PostgreSQL 18 memakai path ini; verifikasi di dokumentasi image jika container gagal start). Healthcheck `pg_isready -U $POSTGRES_USER`. Mount `infra/postgres/init/` ke `/docker-entrypoint-initdb.d/` untuk membuat database `${POSTGRES_DB}_test`.
  - **seaweedfs:** image `chrislusf/seaweedfs:<tag rilis terbaru>` (pin, jangan `latest`). Command: `server -dir=/data -ip.bind=0.0.0.0 -s3 -s3.config=/etc/seaweedfs/s3.json -master.volumeSizeLimitMB=1024`. Volume `seaweed_data:/data` dan `./seaweedfs/s3.json:/etc/seaweedfs/s3.json:ro`. Port yang dibuka hanya `127.0.0.1:8333:8333` (S3); master/filer tetap internal. Healthcheck ke master `http://localhost:9333/cluster/status`.
- `infra/seaweedfs/s3.json.tmpl`: satu identity `app` dengan `accessKey=${S3_ACCESS_KEY}`, `secretKey=${S3_SECRET_KEY}`, actions `["Admin","Read","Write","List","Tagging"]` (khusus dev; produksi dipersempit di T-703).
- `infra/scripts/render-s3-config.sh`: `envsubst` dari template ke `s3.json`. Gagal jika variabel kosong.
- Target Makefile: `infra-init`, `infra-up` (`docker compose --env-file .env -f infra/docker-compose.yml up -d --wait`), `infra-down`, `infra-logs`, `infra-reset` (`down -v`, dengan prompt konfirmasi).

**Ekspektasi hasil saat testing:**
- [x] `make infra-init && make infra-up` selesai tanpa error, dan `docker compose ps` menunjukkan kedua service *healthy*/*running* dalam ≤ 60 detik.
- [x] `docker compose exec postgres psql -U mathsmp -d mathsmp -c 'select version();'` mencetak `PostgreSQL 18.x`.
- [x] `docker compose exec postgres psql -U mathsmp -lqt` memuat database `mathsmp` **dan** `mathsmp_test`.
- [x] `curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8333/` mengembalikan kode HTTP (bukan *connection refused*). Akses anonim ditolak (4xx), yang membuktikan gateway S3 hidup dan autentikasi aktif. Uji kredensial penuh ada di T-003.
- [x] Port 9333/8888 **tidak** bisa diakses dari host (`nc -z 127.0.0.1 9333` gagal).
- [x] `make infra-down && make infra-up`: data tetap ada (tabel uji yang dibuat manual masih ada).
- [x] `S3_SECRET_KEY` kosong menyebabkan `make infra-init` gagal dengan pesan jelas.

**Artefak:** `infra/docker-compose.yml`, `infra/postgres/init/01-create-test-db.sh`, `infra/seaweedfs/s3.json.tmpl`, `infra/scripts/render-s3-config.sh`, `Makefile`

---

### [x] T-003 · Backend · Scaffold Go API: config, server, health check, storage client

**Dependensi:** T-002  ·  **Asal:** tambahan (diskusi: "Application & API Layer")

**Deskripsi:** Kerangka server Go yang bisa start/stop dengan aman, membaca konfigurasi, dan memverifikasi koneksi ke PostgreSQL dan SeaweedFS.

**Spesifikasi:**
- `backend/go.mod` (module `mathsmp/backend`, `go 1.27`).
- `internal/config`: struct konfigurasi dari env (§6.2) dengan default. Fail-fast jika variabel wajib kosong, dengan pesan yang menyebut nama variabelnya. Parsing `SESSION_TTL` (duration), `ALLOWED_ORIGINS`/`TRUSTED_PROXIES` (dipisah koma), dan boolean.
- `internal/storage`: interface `ObjectStorage { Put(ctx, key string, r io.Reader, size int64, contentType string) error; Get(ctx, key string) (io.ReadCloser, ObjectInfo, error); Delete(ctx, key string) error; Ping(ctx) error }`. Implementasi memakai minio-go v7 (path-style). `EnsureBucket` saat startup: jika bucket ada → OK; jika tidak → buat.
- `cmd/api/main.go`: init slog (JSON jika `APP_ENV=production`, teks jika tidak; level dari `LOG_LEVEL`), `pgxpool` (MaxConns 10), storage + EnsureBucket, Gin (`ReleaseMode` kecuali development), `http.Server` dengan `ReadHeaderTimeout 5s`, `ReadTimeout 15s`, `WriteTimeout 30s`, `IdleTimeout 60s`. **Graceful shutdown** saat SIGINT/SIGTERM (timeout 10 detik).
- Endpoint:
  - `GET /healthz` → `200 {"status":"ok"}` (liveness, tanpa cek dependensi).
  - `GET /readyz` → cek DB (`Ping`) dan storage (`BucketExists`), masing-masing timeout 2 detik. Jika semua OK → `200 {"status":"ready","checks":{"database":"ok","storage":"ok"}}`. Jika ada yang gagal → `503` dengan nilai check `"error"` (tanpa membocorkan detail error).
- Target `make dev-backend` (memuat `.env` lalu `go run ./cmd/api`).

**Ekspektasi hasil saat testing:**
- [x] `go build ./... && go vet ./...` lulus.
- [x] Unit test config: `DATABASE_URL` kosong → error yang memuat teks `DATABASE_URL`; `SESSION_TTL=abc` → error parsing.
- [x] `curl -i localhost:8080/healthz` → `200`.
- [x] `curl localhost:8080/readyz` → `200` dengan `database:ok`, `storage:ok`.
- [x] `docker compose stop seaweedfs` → `/readyz` mengembalikan `503` dengan `storage:"error"`. Setelah `start` kembali → `200` **tanpa** restart API.
- [x] Start pertama membuat bucket `mathsmp-media` otomatis (log `bucket ready`). Start kedua tidak error.
- [x] Ctrl+C → log `shutdown complete`, exit code 0.

**Artefak:** `backend/go.mod`, `backend/cmd/api/main.go`, `backend/internal/config/*`, `backend/internal/storage/*`

---

### [x] T-004 · Backend · Fondasi lintas-fitur: respons, error, validasi, logging, middleware

**Dependensi:** T-003  ·  **Asal:** item diskusi **#22** (dipindah ke awal)

**Deskripsi:** Semua endpoint berikutnya memakai format respons, penanganan error, validasi, dan logging yang seragam sesuai §4.3–4.4.

**Spesifikasi:**
- Paket `internal/httpx`:
  - `OK(c, status, data)`, `Page(c, items, meta)`, `NoContent(c)`.
  - `AppError{Status int; Code, Message string; Details []FieldError}` + konstruktor (`BadRequest`, `Validation`, `Unauthenticated`, `Forbidden`, `NotFound`, `Conflict(code, msg)`, ...).
  - **Error middleware terpusat:** handler mengembalikan error lewat `c.Error(err)`. `AppError` dipetakan ke JSON §4.3. Error lain → `500 INTERNAL_ERROR` dengan pesan generik, sementara detail dan stack dicatat di log, **tidak** dikirim ke klien.
  - **Binding JSON:** decoder dengan `DisallowUnknownFields` dan `http.MaxBytesReader` 1 MiB. JSON rusak atau field tak dikenal → 400. Melebihi batas → 413. Error validator → 422 dengan `details[].field` memakai nama tag JSON dan pesan Bahasa Indonesia (`required` → "wajib diisi", `email` → "format email tidak valid", `min`/`max` → "minimal/maksimal N karakter", `oneof` → "nilai tidak valid", dan seterusnya).
- Middleware global (urutan): `RequestID` (terima `X-Request-ID` masuk jika valid, jika tidak buat UUID baru, lalu set di header respons) → `AccessLog` → `DrainBody` (buang sisa body ≤ `MAX_UPLOAD_BYTES`+1 MiB setelah handler agar proxy tidak EPIPE; ADR-004) → `Recovery` (panic → 500 + log stack) → `ErrorHandler` → … ; detail `AccessLog` (method, path, status, latency_ms, request_id, user_id jika ada; **jangan** mencatat body, header `Cookie`, atau `Authorization`) → `SecurityHeaders` (`X-Content-Type-Options: nosniff`, `Referrer-Policy: strict-origin-when-cross-origin`, `X-Frame-Options: DENY`) → `OriginCheck` (POST/PUT/PATCH/DELETE: jika `Origin` ada dan tidak termasuk `ALLOWED_ORIGINS` → 403 `FORBIDDEN_ORIGIN`; jika tidak ada `Origin` → lolos).
- `NoRoute` → 404 JSON `NOT_FOUND`. `NoMethod` → 405 JSON (aktifkan `HandleMethodNotAllowed`).
- `router.SetTrustedProxies(TRUSTED_PROXIES)`.
- Isi bagian konvensi di `docs/api.md`.

**Ekspektasi hasil saat testing** (unit test dengan `httptest` dan route khusus test, **tanpa** route debug di binary produksi):
- [x] Handler yang mengembalikan `NotFound` → status 404, body `{"error":{"code":"NOT_FOUND",...},"request_id":"<id>"}`, dan header `X-Request-ID` sama dengan `request_id` di body.
- [x] Handler yang `panic` → 500 `INTERNAL_ERROR`, server tetap hidup, dan log memuat stack trace.
- [x] Error biasa `errors.New("db password=xyz")` → body 500 **tidak** memuat `password=xyz`.
- [x] JSON rusak → 400 `BAD_REQUEST`. Field tak dikenal → 400. Field wajib kosong → 422 dengan `details:[{"field":"email","message":"wajib diisi"}]`.
- [x] Body 1,5 MiB → 413 `PAYLOAD_TOO_LARGE`.
- [x] POST dengan `Origin: https://evil.example` → 403 `FORBIDDEN_ORIGIN`. Dengan `Origin: http://localhost:3000` → lolos. Tanpa `Origin` → lolos. GET dengan origin asing → lolos.
- [x] Route tak dikenal → 404 JSON (bukan HTML). Method salah → 405 JSON.
- [x] Baris access log memuat `request_id`, `status`, `latency_ms` dan tidak memuat isi body.

**Artefak:** `backend/internal/httpx/*`, `docs/api.md`

---

### [x] T-005 · DB · Tooling migrasi, sqlc & harness test database

**Dependensi:** T-003  ·  **Asal:** tambahan

**Deskripsi:** Alat bantu agar semua task DB bisa membuat migrasi yang bisa dibalik, menghasilkan kode query *type-safe*, dan menjalankan test integrasi terhadap database terisolasi.

**Spesifikasi:**
- `backend/migrations/`: format golang-migrate `NNNNNN_nama.up.sql` / `.down.sql`, di-*embed* lewat `embed.FS` (`migrations/embed.go`).
- `cmd/manage` (paket `flag` stdlib, subcommand): `migrate up`, `migrate down [N=1]`, `migrate status`, `migrate force V`, `migrate new NAMA`, `healthcheck`. Memakai runner internal `internal/migrate` (advisory lock, satu transaksi per migrasi; ADR-001).
- Migrasi pertama `000001_init`: fungsi trigger `set_updated_at()` (`NEW.updated_at = now()`). File down menghapus fungsi tersebut. (`gen_random_uuid()` sudah bawaan PostgreSQL, tidak perlu extension.)
- `sqlc.yaml` v2: engine `postgresql`, schema `migrations/` (sqlc mengabaikan `.down.sql`), queries `queries/`, output `internal/db/sqlcdb`, `sql_package: pgx/v5`, `emit_pointers_for_null_types: true`. Override `uuid` → `github.com/google/uuid.UUID` (nullable → `uuid.NullUUID`) dan `timestamptz` → `time.Time`.
- `internal/db`: `NewPool(ctx, url)`, `WithTx(ctx, pool, func(q *sqlcdb.Queries) error) error` (rollback saat error/panic, commit saat sukses).
- `internal/testutil`: `NewTestDB(t)` memakai `TEST_DATABASE_URL`. Test **gagal** dengan pesan jelas jika variabel kosong (jangan diam-diam di-skip). Sekali per proses test: `DROP SCHEMA public CASCADE; CREATE SCHEMA public;` lalu migrate up. Sediakan `TruncateAll(t)` yang mengosongkan semua tabel kecuali `schema_migrations` dan tabel referensi (`grades`).
- Target Makefile: `migrate-up`, `migrate-down`, `migrate-new name=...` (membuat pasangan file dengan nomor berikutnya), `sqlc`, `test-backend` (`go test -p 1 -race ./...`; `-p 1` karena semua paket berbagi satu DB test), `lint-backend`.
- `.golangci.yml` (v2): govet, staticcheck, errcheck, ineffassign, unused, gosec, bodyclose, misspell.
- Query contoh sementara `queries/health.sql`: `-- name: Ping :one SELECT 1;`

**Ekspektasi hasil saat testing:**
- [x] `make migrate-up` → `migrate version` = 1. `make migrate-down` → tidak ada versi. `make migrate-up` lagi → sukses (migrasi bisa dibalik).
- [x] `make sqlc` sukses dan menghasilkan `internal/db/sqlcdb/*.go`. `go build ./...` lulus.
- [x] Test integrasi contoh (`Ping` via testutil) lulus. `make test-backend` dijalankan **dua kali berturut-turut** tetap hijau (harness idempoten).
- [x] `TEST_DATABASE_URL` dikosongkan → test gagal dengan pesan yang menyebut variabel tersebut.
- [x] `make lint-backend` → 0 issue.
- [x] `make migrate-new name=contoh` membuat `000002_contoh.up.sql` dan `.down.sql` (hapus kembali sebelum commit).

**Artefak:** `backend/migrations/*`, `backend/cmd/manage/*`, `backend/sqlc.yaml`, `backend/internal/db/*`, `backend/internal/testutil/*`, `backend/.golangci.yml`

---

### [x] T-006 · UI · Scaffold Next.js 16 + Tailwind v4 + API client + tooling test

**Dependensi:** T-001, T-004  ·  **Asal:** tambahan (diskusi: "Client Layer")

**Deskripsi:** Kerangka frontend dengan proxy API same-origin, klien API bertipe, design token dasar, serta tooling lint/test/E2E.

**Spesifikasi:**
- `pnpm create next-app@latest frontend` dengan opsi: TypeScript, App Router, folder `src/`, Tailwind, ESLint, alias `@/*`. Verifikasi Next 16.x dan React 19.x, lalu catat versinya di `DECISIONS.md`.
- `tsconfig.json`: `strict: true`, `noUncheckedIndexedAccess: true`.
- Prettier + `prettier-plugin-tailwindcss`. Script `package.json`: `dev`, `build`, `start`, `lint` (`eslint .`), `typecheck` (`tsc --noEmit`), `test` (`vitest run`), `test:watch`, `e2e` (`playwright test`), `format`.
- `next.config.ts`: `rewrites()` untuk `/api/v1/:path*` → `${BACKEND_INTERNAL_URL}/api/v1/:path*`; `output: 'standalone'`; `poweredByHeader: false`.
- `src/app/globals.css`: `@import "tailwindcss";` + `@theme` (warna `primary` biru, `success`, `danger`, `warning`, skala `neutral`; `--font-sans` *Plus Jakarta Sans* dari paket `@fontsource-variable/plus-jakarta-sans` — ADR-002). Root layout `<html lang="id">`, metadata dari `NEXT_PUBLIC_APP_NAME`.
- `src/lib/api/`:
  - `types.ts`: `ApiErrorBody`, `Paginated<T>`, `PageMeta`.
  - `errors.ts`: kelas `ApiError(status, code, message, details, requestId)` dan `friendlyMessage(code)` yang memetakan kode ke pesan Indonesia.
  - `client.ts` (browser): `apiFetch<T>(path, { method, body, signal })` memanggil `/api/v1...` relatif, mem-*parse* envelope, mengembalikan `data` atau melempar `ApiError`. Gagal jaringan → `ApiError` dengan code `NETWORK_ERROR`.
  - `server.ts` (`import 'server-only'`): `serverFetch<T>(path)` memanggil `${BACKEND_INTERNAL_URL}/api/v1...`, meneruskan header Cookie dari `await cookies()`, dengan `cache: 'no-store'`.
- Vitest (jsdom, setup `@testing-library/jest-dom`). Playwright: `baseURL` dari `E2E_BASE_URL` (default `http://localhost:3000`), project `chromium-desktop` dan `mobile` (device Pixel 7), *trace on first retry*. Request ke `i.ytimg.com` dan `*.youtube-nocookie.com` di-*route* ke respons placeholder.
- Target Makefile: `dev-frontend`, `test-frontend`, `lint-frontend` (lint + typecheck), `e2e`. Target `check` = `lint-backend test-backend lint-frontend test-frontend`.

**Ekspektasi hasil saat testing:**
- [x] `pnpm build`, `pnpm lint`, `pnpm typecheck`, dan `pnpm test` semuanya hijau.
- [x] Unit test `apiFetch`: mock respons 404 `{"error":{"code":"NOT_FOUND",...}}` → melempar `ApiError` dengan `code === 'NOT_FOUND'` dan `status === 404`. Mock 200 `{"data":{"x":1}}` → mengembalikan `{x:1}`. `fetch` melempar → `NETWORK_ERROR`.
- [x] Dengan backend berjalan: `curl -i localhost:3000/api/v1/tidak-ada` → 404 dengan body JSON dari Go (`"code":"NOT_FOUND"`) dan header `X-Request-ID` (membuktikan rewrite berfungsi).
- [x] `curl -i -X POST -H 'Origin: http://localhost:3000' localhost:3000/api/v1/tidak-ada` → 404 (bukan 403), yang membuktikan header Origin melewati proxy dengan benar.
- [x] `pnpm e2e` (smoke test membuka `/`) lulus di kedua project.
- [x] `make check` hijau.

**Artefak:** `frontend/*` (scaffold), `frontend/src/lib/api/*`, konfigurasi Vitest/Playwright, `Makefile`

---

## FASE 1 — AUTENTIKASI

### [x] T-101 · DB · Tabel `users` & `sessions`

**Dependensi:** T-005  ·  **Asal:** item diskusi **#1** (+ tabel `sessions`)

**Deskripsi:** Fondasi penyimpanan akun siswa dan admin beserta sesi login yang bisa dicabut.

**Spesifikasi** (migrasi `000002_users_sessions`):

```sql
CREATE TABLE users (
  id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name                TEXT NOT NULL CHECK (char_length(name) BETWEEN 2 AND 100),
  email               TEXT NOT NULL UNIQUE CHECK (email = lower(email)),
  password_hash       TEXT NOT NULL,
  role                TEXT NOT NULL CHECK (role IN ('STUDENT','ADMIN')),
  grade_level         SMALLINT NULL CHECK (grade_level IN (7,8,9)),
  is_active           BOOLEAN NOT NULL DEFAULT TRUE,
  guardian_consent_at TIMESTAMPTZ NULL,
  last_login_at       TIMESTAMPTZ NULL,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT users_student_grade_chk CHECK (role <> 'STUDENT' OR grade_level IS NOT NULL)
);
CREATE TRIGGER users_set_updated_at BEFORE UPDATE ON users
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE sessions (
  id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash   BYTEA NOT NULL UNIQUE,
  expires_at   TIMESTAMPTZ NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
  last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  user_agent   TEXT NULL,
  ip_address   INET NULL
);
CREATE INDEX sessions_user_id_idx ON sessions(user_id);
CREATE INDEX sessions_expires_at_idx ON sessions(expires_at);
```

- Query sqlc (`queries/users.sql`, `queries/sessions.sql`): `CreateUser`, `GetUserByEmail`, `GetUserByID`, `UpdateUserLastLogin`, `CreateSession`, `GetSessionUserByTokenHash` (JOIN users, syarat `expires_at > now()`), `DeleteSessionByTokenHash`, `DeleteSessionsByUserID`, `DeleteOtherSessions(user_id, keep_token_hash)`, `DeleteExpiredSessions`.

**Ekspektasi hasil saat testing** (test integrasi via `testutil`):
- [ ] Migrasi `up → down → up` sukses.
- [ ] Insert email duplikat → error `23505` (unique violation).
- [ ] Insert email huruf besar `Budi@Mail.com` → error `23514` (check violation). Normalisasi dilakukan di aplikasi.
- [ ] `role='GURU'` → check violation. `STUDENT` tanpa `grade_level` → check violation. `ADMIN` dengan `grade_level NULL` → sukses.
- [ ] Menghapus user ikut menghapus sesinya (cascade).
- [ ] `UPDATE users SET name=...` mengubah `updated_at` (trigger aktif).
- [ ] `GetSessionUserByTokenHash` tidak mengembalikan sesi yang `expires_at`-nya sudah lewat.
- [ ] `make sqlc && go build ./...` lulus.

**Artefak:** `migrations/000002_users_sessions.*.sql`, `queries/users.sql`, `queries/sessions.sql`

---

### [x] T-102 · Backend · Register, login, logout, me + middleware sesi & peran + rate limit

**Dependensi:** T-004, T-101  ·  **Asal:** item diskusi **#2**

**Deskripsi:** Autentikasi aman berbasis sesi dan pembatasan endpoint berdasarkan peran (`STUDENT`/`ADMIN`), sesuai §4.2.

**Spesifikasi:**
- `POST /api/v1/auth/register` dengan body `{name, email, password, grade_level, guardian_consent}`:
  - `name` di-trim (2–100), `email` di-trim dan di-lowercase lalu divalidasi, `password` 8–72 byte, `grade_level` ∈ {7,8,9}, `guardian_consent` **harus `true`** (jika tidak → 422 dengan field `guardian_consent`).
  - Membuat user `STUDENT` dengan `guardian_consent_at = now()`, membuat sesi, dan set cookie. Respons `201 {data:{user}}`.
  - Email sudah ada → 409 `EMAIL_TAKEN`.
- `POST /api/v1/auth/login` dengan body `{email, password, portal?: "student"|"admin"}`:
  - Email tidak ada **atau** password salah → 401 `INVALID_CREDENTIALS` dengan pesan identik. Jika email tidak ada, tetap lakukan bcrypt compare terhadap hash *dummy* agar waktu respons setara.
  - Password benar tetapi akun nonaktif → 403 `ACCOUNT_DISABLED`.
  - `portal="admin"` dan role bukan ADMIN → 403 `NOT_ADMIN`, **tanpa** membuat sesi.
  - Sukses → buat sesi, update `last_login_at`, set cookie. Respons `200 {data:{user}}`.
- `POST /api/v1/auth/logout` → hapus sesi jika cookie ada, hapus cookie (`Max-Age=-1`). Selalu `204` (idempoten).
- `GET /api/v1/auth/me` → `200 {data:{user}}` atau 401 `UNAUTHENTICATED`.
- DTO user: `{id, name, email, role, grade_level, created_at}`. **Tidak pernah** menyertakan `password_hash`.
- Middleware: `LoadSession` (global di grup `/api/v1`; token tidak valid atau kedaluwarsa → lanjut sebagai anonim dan hapus cookie; user nonaktif → anonim), `RequireAuth`, `RequireRole(roles...)`.
- Grup `/api/v1/admin` memakai `RequireAuth + RequireRole(ADMIN)`. Sediakan `GET /api/v1/admin/ping` → `200 {data:{ok:true}}`.
- Rate limit sesuai §4.2 (map limiter per key, entri idle > 30 menit dibersihkan).
- Job latar per jam: `DeleteExpiredSessions` (log jumlah baris yang dihapus).
- Dokumentasikan semua endpoint di `docs/api.md`.

**Ekspektasi hasil saat testing** (integrasi `httptest` + DB test):
- [ ] Register valid → 201. Header `Set-Cookie: msmp_session=...; HttpOnly; SameSite=Lax`. Ada 1 baris di `sessions`. `password_hash` diawali `$2a$12$`.
- [ ] Register `budi@mail.com` lalu `Budi@Mail.com` → kedua kalinya 409 `EMAIL_TAKEN`.
- [ ] `grade_level: 10` → 422. Password 7 karakter → 422. Password 73 byte → 422. `guardian_consent: false` → 422 dengan field `guardian_consent`.
- [ ] Login dengan password salah dan login dengan email tak dikenal → keduanya 401 dengan body `error.message` identik.
- [ ] Login benar → 200. `GET /auth/me` dengan cookie → 200 berisi user. Tanpa cookie → 401.
- [ ] Logout → 204. Cookie lama dipakai ke `/auth/me` → 401, dan baris sesi terhapus.
- [ ] `expires_at` sesi diubah ke masa lalu (via SQL) → `/auth/me` 401.
- [ ] `/admin/ping`: anonim → 401, siswa → 403 `FORBIDDEN`, admin (dibuat via SQL di test) → 200.
- [ ] Login `portal:"admin"` dengan akun siswa → 403 `NOT_ADMIN`, dan jumlah baris `sessions` tidak bertambah.
- [ ] Request login ke-11 dalam 1 menit dari IP yang sama → 429 `RATE_LIMITED` dengan header `Retry-After`.
- [ ] User dinonaktifkan via SQL → sesi lamanya ke `/auth/me` → 401. Login dengan password benar → 403 `ACCOUNT_DISABLED`.
- [ ] Tidak ada respons auth yang memuat substring `password`.

**Artefak:** `internal/auth/*`, route di `cmd/api`, `docs/api.md`

---

### [x] T-103 · Backend · CLI manajemen akun admin

**Dependensi:** T-102  ·  **Asal:** tambahan (diskusi: "2 admin")

**Deskripsi:** Pembuatan dan pemulihan akun admin hanya lewat CLI di server.

**Spesifikasi:**
- `manage admin create --name "..." --email ...`: password dibaca dari env `ADMIN_PASSWORD` jika ada. Jika tidak, diminta lewat prompt tersembunyi (`golang.org/x/term`) dan dikonfirmasi dua kali. Validasi sama dengan registrasi. Role `ADMIN`, `grade_level NULL`. Memakai paket hashing yang sama dengan T-102.
- `manage admin reset-password --email ...`: ganti password dan hapus **semua** sesi admin tersebut.
- `manage admin list`: tabel `email | name | is_active | last_login_at`.
- Exit code 0 jika sukses, 1 jika gagal, dengan pesan Bahasa Indonesia yang jelas. Password tidak pernah dicetak.
- Target Makefile: `admin-create`, `admin-reset-password`.

**Ekspektasi hasil saat testing:**
- [ ] `ADMIN_PASSWORD='RahasiaKuat123' go run ./cmd/manage admin create --name "Admin Sistem" --email admin1@contoh.id` → exit 0.
- [ ] `curl -X POST localhost:8080/api/v1/auth/login -H 'Content-Type: application/json' -d '{"email":"admin1@contoh.id","password":"RahasiaKuat123","portal":"admin"}'` → 200 dengan `role:"ADMIN"`.
- [ ] Perintah create yang sama diulang → exit 1 dengan pesan "email sudah terdaftar".
- [ ] Password 7 karakter → exit 1 dengan pesan validasi.
- [ ] `reset-password` → password lama 401, password baru 200, dan sesi lama tidak berlaku lagi.
- [ ] `admin list` menampilkan 2 admin setelah admin kedua dibuat.

**Artefak:** `cmd/manage/admin.go`, `Makefile`

---

### [x] T-104 · UI · Komponen UI dasar, layout & landing page

**Dependensi:** T-006  ·  **Asal:** tambahan

**Deskripsi:** Pustaka komponen konsisten, mudah diakses, dan nyaman disentuh di HP, dipakai oleh semua halaman berikutnya.

**Spesifikasi:**
- `src/components/ui/`: `Button` (varian primary/secondary/ghost/danger, ukuran sm/md/lg, `loading`, `disabled`), `Input`, `PasswordInput` (tombol tampil/sembunyi), `Textarea`, `Select`, `Checkbox`, `RadioCard`, `Label`, `FieldError`, `FormField` (menghubungkan `id`, `aria-invalid`, `aria-describedby`), `Card`, `Badge`, `Alert` (info/success/warning/error), `Spinner`, `Skeleton`, `EmptyState`, `ConfirmDialog` (elemen `<dialog>` native, fokus kembali ke pemicu), `Toast` (context + hook), `Pagination`.
- Aksesibilitas: target sentuh minimal 44×44 px, ring `focus-visible`, kontras warna AA.
- `src/lib/cn.ts` (`clsx` + `tailwind-merge`). `src/lib/format.ts`: `formatDateTime(iso)` dan `formatDate(iso)` dengan locale `id-ID` dan `timeZone: 'Asia/Jakarta'`.
- Layout: `PublicShell` (logo + tautan Masuk/Daftar), `StudentShell` dan `AdminShell` (slot header; sidebar di desktop, drawer di mobile). Isi header dibuat di T-106.
- Landing page `/`: hero (judul, deskripsi latihan matematika kelas 7–9), CTA "Daftar Gratis" (→ `/daftar`) dan "Masuk" (→ `/masuk`), serta 3 keunggulan (latihan bertahap, pembahasan langkah demi langkah, video singkat).
- Halaman `/dev/ui` (galeri komponen) hanya tersedia di development (`notFound()` di produksi).

**Ekspektasi hasil saat testing:**
- [ ] Vitest: `Button loading` → `disabled` dan menampilkan spinner. `FormField` dengan error → input punya `aria-invalid="true"` dan `aria-describedby` menunjuk ke teks error. `ConfirmDialog` memanggil `onConfirm` saat dikonfirmasi dan `onCancel` saat Esc ditekan.
- [ ] Vitest: `formatDateTime('2026-12-13T09:00:00Z')` memuat `16.00` (WIB).
- [ ] Playwright (mobile): di `/`, `document.documentElement.scrollWidth <= window.innerWidth` (tidak ada scroll horizontal). Tombol CTA mengarah ke `/daftar` dan `/masuk`.
- [ ] Setelah `pnpm build && pnpm start`, `/dev/ui` mengembalikan 404.

**Artefak:** `src/components/ui/*`, `src/components/layout/*`, `src/lib/{cn,format}.ts`, `src/app/(public)/page.tsx`

---

### [x] T-105 · UI · Halaman login & registrasi siswa

**Dependensi:** T-102, T-104  ·  **Asal:** item diskusi **#3**

**Deskripsi:** Siswa bisa mendaftar (dengan memilih kelas 7/8/9) dan masuk, dengan validasi yang jelas dan pesan error yang ramah.

**Spesifikasi:**
- `/daftar`: field Nama lengkap, Email (`type=email`, `autocomplete=email`), Kata sandi + Konfirmasi (`autocomplete=new-password`), Kelas (pilihan tombol 7/8/9), dan checkbox wajib **"Saya sudah mendapat izin orang tua/wali untuk menggunakan aplikasi ini"** dengan tautan ke `/privasi`. Skema `zod` mencerminkan aturan backend.
  - Sukses → `router.replace('/belajar')` lalu `router.refresh()`.
  - `EMAIL_TAKEN` → error di bawah field email: "Email sudah terdaftar. Silakan masuk."
  - `VALIDATION_ERROR` → `details` dipetakan ke field masing-masing. `RATE_LIMITED`/`NETWORK_ERROR` → `Alert` di atas form.
- `/masuk`: Email + Kata sandi (`autocomplete=current-password`) dan dukungan `?next=` (hanya path relatif: diawali `/`, tidak diawali `//`). Sukses → jika ADMIN ke `/admin`, jika tidak ke `next` atau `/belajar`. `INVALID_CREDENTIALS` → "Email atau kata sandi salah." `ACCOUNT_DISABLED` → "Akun dinonaktifkan. Hubungi admin."
- Tombol submit dinonaktifkan saat request berjalan (mencegah submit ganda).
- `/privasi`: halaman statis kebijakan privasi singkat (data yang dikumpulkan, tujuannya, cara meminta penghapusan). Ditandai sebagai *template* yang harus ditinjau pemilik.
- `/belajar` sementara: menampilkan "Halo, {nama}" dari `serverFetch('/auth/me')`. Diganti di T-402.

**Ekspektasi hasil saat testing:**
- [ ] Vitest (skema zod): email tidak valid, password < 8, konfirmasi tidak sama, kelas kosong, dan persetujuan tidak dicentang masing-masing menghasilkan pesan Indonesia yang sesuai.
- [ ] Playwright: daftar siswa baru (email unik berbasis timestamp) kelas 8 → mendarat di `/belajar` dengan nama tampil.
- [ ] Playwright: hapus cookie, login dengan kredensial yang sama → `/belajar`.
- [ ] Playwright: login dengan password salah → alert "Email atau kata sandi salah." dan tetap di `/masuk`.
- [ ] Playwright: daftar dengan email yang sama → error tampil di bawah field email.
- [ ] Playwright: klik submit dua kali cepat → hanya 1 request register yang terkirim (dicek lewat `page.on('request')`).
- [ ] Mobile 360 px: form bisa dipakai penuh tanpa scroll horizontal.

**Artefak:** `src/app/(public)/{daftar,masuk,privasi}/page.tsx`, `src/lib/validation/auth.ts`

---

### [x] T-106 · UI · Login admin, route guard & navigasi akun/logout

**Dependensi:** T-103, T-105  ·  **Asal:** item diskusi **#4**

**Deskripsi:** Rute admin terlindungi dari siswa dan tamu, status sesi terkelola di semua halaman, dan header memuat navigasi serta tombol logout.

**Spesifikasi:**
- `src/proxy.ts` (konvensi Next.js 16, pengganti `middleware.ts`): matcher `/belajar/:path*`, `/latihan/:path*`, `/progres/:path*`, `/akun/:path*`, `/admin/:path*`. Jika cookie `msmp_session` **tidak ada**: rute `/admin/*` (kecuali `/admin/masuk`) diarahkan ke `/admin/masuk?next=...`, rute lain ke `/masuk?next=...`. Proxy hanya melakukan pengecekan optimistik.
- Pengecekan otoritatif di server (`src/lib/auth/session.ts`): `getCurrentUser()` (dibungkus React `cache()`, 401 → `null`), `requireUser()`, `requireAdmin()`.
  - `app/(student)/layout.tsx`: tanpa user → `redirect('/masuk')`.
  - `app/admin/(panel)/layout.tsx`: tanpa user → `/admin/masuk`; user STUDENT → `/belajar`.
  - `/masuk`, `/daftar`, `/admin/masuk`: jika sudah login, arahkan ke beranda sesuai peran.
- `/admin/masuk`: login dengan `portal:"admin"`. `NOT_ADMIN` → "Akun ini bukan akun admin." Sukses → `/admin` (placeholder "Panel Admin").
- **Header siswa:** logo (→ `/belajar`), menu Belajar dan Progres (halaman Progres sementara placeholder), menu pengguna berisi nama, badge "Kelas 8", dan Keluar. Di mobile berbentuk drawer.
- **Header admin:** Dasbor, Bab, Soal, Siswa (placeholder "Segera hadir" sampai task terkait selesai), nama admin, dan Keluar.
- Logout: `POST /auth/logout` → `router.replace` ke halaman login yang sesuai, lalu `router.refresh()`.
- Hook `useApi`/wrapper `apiFetch`: jika menerima 401 `UNAUTHENTICATED` (kecuali di endpoint auth) → arahkan ke login dengan `next` = path saat ini.

**Ekspektasi hasil saat testing (Playwright):**
- [ ] Tamu membuka `/belajar` → diarahkan ke `/masuk?next=%2Fbelajar`. Setelah login → kembali ke `/belajar`.
- [ ] Tamu membuka `/admin/bab` → diarahkan ke `/admin/masuk?next=%2Fadmin%2Fbab`.
- [ ] Siswa yang sudah login membuka `/admin` → diarahkan ke `/belajar`, dan konten admin tidak pernah tampil (tidak ada teks "Panel Admin" di HTML respons).
- [ ] Siswa login lewat `/admin/masuk` → pesan "bukan akun admin" dan tetap di halaman tersebut.
- [ ] Admin login lewat `/admin/masuk` → `/admin` dengan nama admin di header. Logout → `/admin/masuk`. Tombol Back ke `/admin` → diarahkan ke login lagi.
- [ ] Cookie diganti nilai acak → membuka `/belajar` diarahkan ke `/masuk` (guard server bekerja walaupun cookie ada).
- [ ] `/masuk?next=//evil.com` → setelah login, mendarat di `/belajar`.
- [ ] Siswa yang sudah login membuka `/masuk` → diarahkan ke `/belajar`.
- [ ] Sesi dihapus dari DB saat halaman terbuka → aksi berikutnya yang memanggil API mengarahkan ke `/masuk?next=...`.

**Artefak:** `src/proxy.ts`, `src/lib/auth/*`, layout `(student)` & `admin/(panel)`, `src/app/admin/masuk/page.tsx`, komponen header

---

## FASE 2 — DATA & API KONTEN

### [x] T-201 · DB · Tabel `grades` & `chapters`

**Dependensi:** T-101  ·  **Asal:** item diskusi **#5**

**Deskripsi:** Struktur kurikulum kelas dan bab, lengkap dengan urutan tampil, ringkasan konsep, dan video singkat.

**Spesifikasi** (migrasi `000003_grades_chapters`):

```sql
CREATE TABLE grades (
  id         SMALLINT PRIMARY KEY CHECK (id IN (7,8,9)),
  name       TEXT NOT NULL,
  sort_order SMALLINT NOT NULL
);
INSERT INTO grades (id, name, sort_order) VALUES (7,'Kelas 7',1),(8,'Kelas 8',2),(9,'Kelas 9',3);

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
```

- File down: hapus `chapters`, constraint `users_grade_fk`, lalu `grades`.
- Query sqlc: `ListGrades`; admin: `ListChaptersAdmin` (filter grade, status, pencarian `ILIKE`), `GetChapterByID`, `CreateChapter`, `UpdateChapter`, `SetChapterPublished`, `ArchiveChapter`, `RestoreChapter`, `UpdateChapterSortOrder`, `MaxChapterSortOrder(grade)`, `ListActiveChapterIDsByGrade`.

**Ekspektasi hasil saat testing:**
- [ ] `up → down → up` sukses. `SELECT * FROM grades` berisi tepat 3 baris (7, 8, 9).
- [ ] Insert chapter dengan `grade_id=10` → FK violation.
- [ ] `youtube_video_id='abc'` → check violation. `'dQw4w9WgXcQ'` → sukses.
- [ ] `UPDATE users SET grade_level=6` → violation (check/FK).
- [ ] Mengubah chapter memperbarui `updated_at`.

**Artefak:** `migrations/000003_*`, `queries/chapters.sql`

---

### [x] T-202 · DB · Tabel `media_assets`, `questions`, `question_options`

**Dependensi:** T-201  ·  **Asal:** item diskusi **#6** (disesuaikan: `image_asset_id`, status konten)

**Deskripsi:** Penyimpanan terstruktur untuk butir soal, opsi jawaban, pembahasan teks/video, dan metadata gambar.

**Spesifikasi** (migrasi `000004_media_questions`):

```sql
CREATE TABLE media_assets (
  id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  storage_key       TEXT NOT NULL UNIQUE,
  original_filename TEXT NOT NULL CHECK (char_length(original_filename) <= 255),
  mime_type         TEXT NOT NULL CHECK (mime_type IN ('image/png','image/jpeg','image/webp')),
  size_bytes        INT NOT NULL CHECK (size_bytes > 0 AND size_bytes <= 5242880),
  width             INT NULL,
  height            INT NULL,
  sha256            TEXT NOT NULL,
  uploaded_by       UUID NULL REFERENCES users(id) ON DELETE SET NULL,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE questions (
  id                     UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  chapter_id             UUID NOT NULL REFERENCES chapters(id) ON DELETE RESTRICT,
  difficulty             TEXT NOT NULL CHECK (difficulty IN ('EASY','MEDIUM','HOTS')),
  question_md            TEXT NOT NULL CHECK (char_length(question_md) BETWEEN 1 AND 10000),
  image_asset_id         UUID NULL REFERENCES media_assets(id) ON DELETE SET NULL,
  explanation_md         TEXT NOT NULL DEFAULT '' CHECK (char_length(explanation_md) <= 20000),
  explanation_youtube_id TEXT NULL CHECK (explanation_youtube_id ~ '^[A-Za-z0-9_-]{11}$'),
  sort_order             INT NOT NULL DEFAULT 0,
  is_published           BOOLEAN NOT NULL DEFAULT FALSE,
  archived_at            TIMESTAMPTZ NULL,
  created_by             UUID NULL REFERENCES users(id) ON DELETE SET NULL,
  created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at             TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX questions_chapter_idx ON questions(chapter_id, difficulty);
CREATE INDEX questions_active_idx ON questions(chapter_id, difficulty)
  WHERE is_published AND archived_at IS NULL;
CREATE TRIGGER questions_set_updated_at BEFORE UPDATE ON questions
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE question_options (
  id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  question_id UUID NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
  position    SMALLINT NOT NULL CHECK (position BETWEEN 1 AND 5),
  content_md  TEXT NOT NULL CHECK (char_length(content_md) BETWEEN 1 AND 2000),
  is_correct  BOOLEAN NOT NULL DEFAULT FALSE,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT question_options_position_uq UNIQUE (question_id, position) DEFERRABLE INITIALLY DEFERRED
);
CREATE UNIQUE INDEX question_options_one_correct_uq ON question_options(question_id) WHERE is_correct;
CREATE TRIGGER question_options_set_updated_at BEFORE UPDATE ON question_options
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();
```

- Label opsi (A–E) **diturunkan** dari `position`, tidak disimpan.
- Query sqlc: `CreateMediaAsset`, `GetMediaAsset`; `ListQuestionsAdmin` (filter + paginasi + total), `GetQuestionByID`, `ListOptionsByQuestion`, `CreateQuestion`, `UpdateQuestion`, `SetQuestionPublished`, `ArchiveQuestion`, `RestoreQuestion`, `InsertOption`, `UpdateOption`, `ClearCorrectFlags(question_id)`, `DeleteOption`, `CountQuestionsByChapter` (total/published per tingkat).

**Ekspektasi hasil saat testing:**
- [ ] `up → down → up` sukses.
- [ ] Dua opsi `is_correct=true` pada soal yang sama → unique violation.
- [ ] `position=6` → check violation.
- [ ] Menukar posisi dua opsi (1↔2) dalam satu transaksi → sukses (constraint *deferred*).
- [ ] Hapus soal → opsinya ikut terhapus. Hapus media → `questions.image_asset_id` menjadi NULL.
- [ ] `mime_type='image/svg+xml'` → violation. `size_bytes=6000000` → violation.
- [ ] Hapus chapter yang masih punya soal → FK violation (RESTRICT; aplikasi memakai arsip).

**Artefak:** `migrations/000004_*`, `queries/questions.sql`, `queries/media.sql`

---

### [x] T-203 · Backend · Normalisasi YouTube video ID + fixture bersama

**Dependensi:** T-004  ·  **Asal:** item diskusi **#8** (bagian normalisasi)

**Deskripsi:** Mengekstrak `youtube_video_id` yang bersih dari berbagai format URL, sehingga tidak ada *broken link* karena format URL berbeda. Fixture dipakai bersama oleh Go dan TypeScript agar hasilnya identik.

**Spesifikasi:**
- `testdata/youtube_cases.json` (root repo) berisi array `{ "input": "...", "expected": "<id>|null|\"INVALID\"", "note": "..." }`, minimal 25 kasus.
- `internal/youtube.Normalize(input string) (id string, err error)`:
  - String kosong/spasi → `("", nil)` (artinya "kosongkan video").
  - ID mentah 11 karakter `[A-Za-z0-9_-]` → ID itu sendiri.
  - URL di-*parse* dengan `net/url` (tambahkan `https://` jika tanpa skema). **Allowlist host persis:** `youtube.com`, `www.youtube.com`, `m.youtube.com`, `youtu.be`, `youtube-nocookie.com`, `www.youtube-nocookie.com`.
  - Pola yang didukung: `/watch?v=ID` (abaikan `t`, `list`, `si`, dll.), `youtu.be/ID`, `/embed/ID`, `/shorts/ID`, `/live/ID`, `/v/ID`.
  - Ditolak (`ErrInvalidYouTube`): URL playlist saja, URL channel/@handle, domain lain (`vimeo.com`, `youtube.com.evil.com`, `evil.com/youtube.com/...`), ID bukan 11 karakter, karakter ilegal, skema `javascript:`/`data:`.
- Helper handler: memetakan `ErrInvalidYouTube` ke 422 dengan pesan field "Link atau ID video YouTube tidak valid".

**Ekspektasi hasil saat testing:**
- [ ] Test *table-driven* yang membaca `testdata/youtube_cases.json` → 100% lulus. Kasus minimal: `dQw4w9WgXcQ`; `https://www.youtube.com/watch?v=dQw4w9WgXcQ&t=30s`; `youtube.com/watch?v=dQw4w9WgXcQ`; `https://m.youtube.com/watch?v=dQw4w9WgXcQ`; `https://youtu.be/dQw4w9WgXcQ?si=abc`; `https://www.youtube.com/embed/dQw4w9WgXcQ`; `https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ`; `https://www.youtube.com/shorts/dQw4w9WgXcQ`; `https://www.youtube.com/live/dQw4w9WgXcQ`. Yang harus ditolak: `https://www.youtube.com/playlist?list=PL123`, `https://vimeo.com/123`, `https://youtube.com.evil.com/watch?v=dQw4w9WgXcQ`, `javascript:alert(1)`, `dQw4w9WgXc` (10 karakter).
- [ ] `go test -fuzz=FuzzNormalize -fuzztime=30s ./internal/youtube` berjalan tanpa panic, dan setiap ID yang dikembalikan cocok dengan regex `^[A-Za-z0-9_-]{11}$`.

**Artefak:** `testdata/youtube_cases.json`, `internal/youtube/*`

---

### [x] T-204 · Backend · Integrasi SeaweedFS: unggah & sajikan gambar

**Dependensi:** T-102, T-202  ·  **Asal:** item diskusi **#7**

**Deskripsi:** Admin mengunggah gambar soal (grafik, bangun ruang) ke SeaweedFS. Gambar disajikan lewat URL backend yang stabil dan aman.

**Spesifikasi:**
- `POST /api/v1/admin/media` (ADMIN, `multipart/form-data`, field `file`):
  - Body dibatasi `MAX_UPLOAD_BYTES` + 64 KiB overhead. Lebih dari itu → 413.
  - Tipe dideteksi dari isi berkas (`http.DetectContentType` pada 512 byte pertama), **bukan** dari ekstensi atau header klien. Hanya PNG/JPEG/WEBP yang diterima; selain itu → 415. SVG ditolak.
  - `image.DecodeConfig` (png, jpeg, dan `golang.org/x/image/webp`): dimensi > 4000×4000 → 422 (perlindungan *decompression bomb*).
  - **Hapus metadata EXIF/GPS:** JPEG di-*re-encode* (kualitas 90), PNG di-*re-encode*. WEBP disimpan apa adanya (encoder WEBP tidak tersedia di Go standar; dicatat sebagai keterbatasan).
  - `storage_key = questions/{yyyy}/{mm}/{uuid}.{ext}`. Simpan ke S3 dengan `Content-Type` yang benar, hitung `sha256` dari byte yang disimpan, lalu insert `media_assets`. Jika insert DB gagal → hapus object di S3 (kompensasi).
  - `original_filename` disanitasi (basename, hapus karakter kontrol, maks 255).
  - Respons `201 {data:{id, url:"/api/v1/media/{id}", mime_type, size_bytes, width, height, original_filename}}`.
- `GET /api/v1/media/{id}` (publik, tanpa login): stream dari S3 dengan header `Content-Type`, `Content-Length`, `Cache-Control: public, max-age=31536000, immutable`, `ETag: "<sha256>"`, `X-Content-Type-Options: nosniff`, dan `Content-Disposition: inline`. `If-None-Match` yang cocok → 304. ID tidak valid atau tidak ditemukan → 404.

**Ekspektasi hasil saat testing:**
- [ ] Upload PNG 200 KB sebagai admin → 201. `GET` URL hasilnya → 200, `Content-Type: image/png`, dan gambar ter-*decode* dengan dimensi yang sama.
- [ ] Upload JPEG fixture yang berisi EXIF GPS → berkas yang diunduh tidak lagi memuat marker `Exif`.
- [ ] Berkas teks yang diberi nama `.png` → 415. SVG → 415. Berkas 6 MB → 413. PNG 5000×5000 → 422.
- [ ] Siswa → 403. Anonim → 401.
- [ ] `GET /media/{id}` anonim → 200 dengan `Cache-Control` immutable. Diulang dengan `If-None-Match` → 304. UUID acak → 404. `abc` → 404.
- [ ] Unit test dengan *fake* repo yang gagal insert → object di *fake* storage terhapus.
- [ ] `curl -b cookie.txt -H 'Origin: http://localhost:3000' -F file=@grafik.png localhost:3000/api/v1/admin/media` → 201 (upload multipart melewati rewrite Next.js).

**Artefak:** `internal/media/*`, `docs/api.md`, fixture gambar di `internal/media/testdata/`

---

### [x] T-205 · Backend · CRUD admin bab

**Dependensi:** T-102, T-202, T-203  ·  **Asal:** item diskusi **#8** (bagian bab)

**Deskripsi:** Admin mengelola bab per kelas: membuat, mengubah, mengurutkan, menerbitkan, mengarsipkan, dan memulihkan.

**Spesifikasi** (semua di bawah `/api/v1/admin`, ADMIN):

| Method & Path | Keterangan |
|---|---|
| `GET /chapters?grade_id=&q=&status=active\|published\|draft\|archived` | Default `active` (tidak diarsipkan). Urut `grade_id`, `sort_order`. |
| `POST /chapters` | `{grade_id, title, summary_md, youtube_input?}` → `sort_order = max+1` di kelas itu, status draf, `created_by` = admin. 201. |
| `GET /chapters/{id}` | Detail. |
| `PUT /chapters/{id}` | `{grade_id, title, summary_md, youtube_input}`. `youtube_input` kosong/null → video dihapus. Pindah kelas → `sort_order` = akhir di kelas baru. |
| `PATCH /chapters/{id}/publish` | `{is_published}`. Terbit hanya jika memenuhi syarat §4.6, jika tidak → 422 `PUBLISH_REQUIREMENTS_NOT_MET` + `details`. |
| `PUT /chapters/reorder` | `{grade_id, chapter_ids:[...]}` harus berisi **tepat** semua bab aktif di kelas itu (jika tidak → 422). Diperbarui ke 1..n dalam satu transaksi. |
| `DELETE /chapters/{id}` | Arsipkan (`archived_at=now()`, `is_published=false`). 204. |
| `POST /chapters/{id}/restore` | Pulihkan sebagai draf, `sort_order` = akhir. |

- DTO admin: `{id, grade_id, title, summary_md, youtube_video_id, sort_order, is_published, archived_at, question_counts:{total, published, by_difficulty:{EASY,MEDIUM,HOTS}}, created_at, updated_at}`. `by_difficulty` hanya menghitung soal terbit.
- Validasi: `grade_id` ∈ {7,8,9}, `title` 3–150, `summary_md` ≤ 20000.

**Ekspektasi hasil saat testing:**
- [ ] Create dengan `youtube_input: "https://youtu.be/dQw4w9WgXcQ?si=abc"` → `youtube_video_id: "dQw4w9WgXcQ"`.
- [ ] `youtube_input` tidak valid → 422 dengan field `youtube_input`.
- [ ] Membuat 3 bab di kelas 7 → `sort_order` 1, 2, 3. Reorder `[c3, c1, c2]` → GET mengikuti urutan itu. Reorder dengan ID yang kurang atau berlebih → 422.
- [ ] Terbitkan bab dengan ringkasan < 20 karakter → 422 `PUBLISH_REQUIREMENTS_NOT_MET`. Setelah diisi → 200, `is_published: true`.
- [ ] DELETE → 204. Tidak muncul di list default, muncul di `status=archived`. Restore → kembali sebagai draf.
- [ ] Siswa → 403 di semua endpoint. ID tidak dikenal → 404.

**Artefak:** `internal/content/chapters_*.go`, `docs/api.md`

---

### [x] T-206 · Backend · CRUD admin soal & opsi jawaban

**Dependensi:** T-204, T-205  ·  **Asal:** item diskusi **#8** (bagian soal & pembahasan)

**Deskripsi:** Admin mengelola bank soal pilihan ganda beserta opsi, kunci, gambar, dan pembahasan teks/video.

**Spesifikasi** (`/api/v1/admin`, ADMIN):

| Method & Path | Keterangan |
|---|---|
| `GET /questions?chapter_id=&grade_id=&difficulty=&status=&q=&page=&page_size=` | Paginasi. Item: `{id, chapter_id, chapter_title, grade_id, difficulty, question_excerpt (120 karakter pertama), has_image, is_published, archived_at, updated_at}`. Urut: bab, tingkat, `sort_order`, `created_at`. |
| `POST /questions` | Body di bawah. 201 + detail. |
| `GET /questions/{id}` | Detail lengkap: opsi `{id, position, label, content_md, is_correct}`, `image {id,url}\|null`, `explanation_md`, `explanation_youtube_id`. |
| `PUT /questions/{id}` | Body sama. Opsi yang membawa `id` diperbarui, opsi tanpa `id` ditambahkan, opsi lama yang tidak dikirim dihapus. Urutan array menentukan `position`. |
| `PATCH /questions/{id}/publish` | Syarat §4.6. Jika gagal → 422 `PUBLISH_REQUIREMENTS_NOT_MET`. |
| `DELETE /questions/{id}` / `POST /questions/{id}/restore` | Arsip / pulihkan. |

- Body create/update: `{chapter_id, difficulty, question_md, image_asset_id?, explanation_md, explanation_youtube_input?, options:[{id?, content_md, is_correct}]}`.
- Validasi saat simpan (termasuk draf): bab ada dan tidak diarsipkan; `difficulty` sesuai enum; `question_md` 1–10000; **2–5 opsi**, tiap opsi 1–2000 karakter; **tepat satu `is_correct`**; `image_asset_id` (jika ada) harus terdaftar; video dinormalisasi lewat T-203.
- Update dalam satu transaksi: update soal → `ClearCorrectFlags` → upsert opsi → hapus opsi yang dibuang → set kunci baru. Urutan ini mencegah bentrok dengan index unik kunci.

**Ekspektasi hasil saat testing:**
- [ ] Create dengan 4 opsi, kunci di opsi ke-3 → 201. Detail menampilkan `position` 1–4, `label` A–D, dan `is_correct` di C.
- [ ] 0 kunci → 422. 2 kunci → 422. 1 opsi → 422. 6 opsi → 422. `chapter_id` tidak dikenal → 422 dengan field `chapter_id`. Bab diarsipkan → 422.
- [ ] Update: kunci dipindah dari A ke C → 200 tanpa error unique. Opsi D dibuang dan opsi baru ditambahkan → `position` tetap berurutan 1..4.
- [ ] Terbitkan soal tanpa pembahasan → 422 dengan `details` memuat `explanation_md`. Setelah diisi → 200.
- [ ] Filter `difficulty=HOTS` hanya mengembalikan soal HOTS. `q` mencari tanpa peka huruf besar/kecil. `meta.total` benar.
- [ ] `image_asset_id` acak → 422. Siswa → 403.

**Artefak:** `internal/content/questions_*.go`, `docs/api.md`

---

### [x] T-207 · Backend · Seeder data contoh (development)

**Dependensi:** T-103, T-206  ·  **Asal:** tambahan

**Deskripsi:** Data contoh yang realistis dan benar secara matematis, supaya semua task UI dan E2E bisa diuji tanpa input manual.

**Spesifikasi:**
- `manage seed dev` (target `make seed-dev`). **Menolak** berjalan jika `APP_ENV=production` (exit 1). Idempoten: memakai UUID tetap dan upsert, jadi aman dijalankan berulang.
- Akun dev (didokumentasikan di README, khusus lokal):
  - `admin@mathsmp.test` / `AdminDev123!` (ADMIN)
  - `siswa7@mathsmp.test` / `SiswaDev123` (kelas 7)
  - `siswa8@mathsmp.test` / `SiswaDev123` (kelas 8)
- Konten: 2 bab per kelas (terbit), dengan ringkasan memakai LaTeX:
  - Kelas 7: *Bilangan Bulat*, *Bentuk Aljabar*
  - Kelas 8: *Teorema Pythagoras*, *Sistem Persamaan Linear Dua Variabel*
  - Kelas 9: *Perpangkatan dan Bentuk Akar*, *Persamaan Kuadrat*
- Satu bab per kelas diberi video contoh dengan ID `M7lc1UVf-VE` (video contoh dari dokumentasi YouTube IFrame API, nanti diganti guru). Ditambah 1 bab **draf** di kelas 7 (*Himpunan*).
- Per bab terbit: **6 soal terbit** (2 Mudah, 2 Sedang, 2 HOTS) + **1 soal draf**. Satu soal memakai gambar: generate PNG sederhana (misalnya segitiga siku-siku) dengan pustaka `image` Go lalu unggah lewat service media.
- Format contoh soal (wajib benar):
  - *Kelas 8 · Sedang:* "Sebuah segitiga siku-siku memiliki sisi siku-siku $6\text{ cm}$ dan $8\text{ cm}$. Panjang sisi miringnya adalah ..." Opsi: A $7\text{ cm}$, **B $10\text{ cm}$** (kunci), C $12\text{ cm}$, D $14\text{ cm}$. Pembahasan: $$c^2 = 6^2 + 8^2 = 36 + 64 = 100 \Rightarrow c = \sqrt{100} = 10\text{ cm}$$
  - *Kelas 9 · HOTS:* "Akar-akar persamaan $x^2 - 5x + 6 = 0$ adalah $p$ dan $q$. Nilai $p^2 + q^2$ adalah ..." Opsi: A $11$, **B $13$** (kunci), C $25$, D $37$. Pembahasan: $p+q=5$, $pq=6$, sehingga $p^2+q^2=(p+q)^2-2pq=25-12=13$.
- Ekspor `internal/seed/fixtures.go` (ID soal dan kuncinya) agar test E2E bisa menjawab dengan benar atau salah secara deterministik.

**Ekspektasi hasil saat testing:**
- [ ] `make seed-dev` dijalankan dua kali → jumlah baris tidak bertambah pada run kedua (`SELECT count(*) FROM questions` = 6 bab × 7 soal = **42**, dengan 36 terbit dan 6 draf).
- [ ] Login `siswa8@mathsmp.test` → 200. Login admin dev lewat portal admin → 200.
- [ ] `APP_ENV=production make seed-dev` → exit 1 dengan pesan penolakan.
- [ ] Tiap soal terbit punya tepat 1 kunci dan pembahasan tidak kosong (dicek dengan query SQL).
- [ ] Gambar contoh bisa diakses lewat `/api/v1/media/{id}`.

**Artefak:** `cmd/manage/seed.go`, `internal/seed/*`, README (bagian akun dev)

---

## FASE 3 — ADMIN UI KONTEN

### [x] T-301 · UI · Renderer Markdown + KaTeX + gambar

**Dependensi:** T-104, T-204  ·  **Asal:** item diskusi **#9**

**Deskripsi:** Komponen tunggal untuk merender teks konten (pecahan, akar, pangkat, persamaan) dan gambar dari SeaweedFS secara tajam dan aman di HP maupun desktop.

**Spesifikasi:**
- Paket: `katex`, `react-markdown`, `remark-math`, `rehype-katex`, `remark-gfm`. Import `katex/dist/katex.min.css` di root layout.
- `<MathContent source variant="summary|question|option|explanation" />`:
  - `remarkPlugins=[remarkGfm, remarkMath]`, `rehypePlugins=[[rehypeKatex, {throwOnError:false, strict:'ignore', trust:false, output:'htmlAndMathml'}]]`. **Tanpa** `rehype-raw`.
  - Override `img`: render `<MediaImage>` hanya jika `src` diawali `/api/v1/media/`. Selain itu tidak dirender (di mode preview admin tampilkan peringatan kecil).
  - Override `a`: hanya `http`/`https`, dengan `target="_blank" rel="noopener noreferrer"`.
  - `.katex-display` dibungkus kontainer `overflow-x-auto`, sehingga persamaan panjang di-scroll di dalam kotaknya, bukan melebarkan halaman.
  - `variant="option"`: tanpa pembungkus `<p>` (inline).
- `lib/math.ts`: `findMathErrors(md): {snippet, message}[]`, yaitu mengekstrak segmen `$..$`/`$$..$$` lalu `katex.renderToString(…, {throwOnError:true})` per segmen. Dipakai di T-305.
- `<MediaImage src alt />`: `<img loading="lazy" decoding="async">`, `max-w-full h-auto`, ketuk untuk memperbesar (modal). `alt` wajib (default "Gambar soal").

**Ekspektasi hasil saat testing (Vitest):**
- [ ] `$\frac{1}{2}$` → ada elemen `.katex`, dan MathML memuat `<mfrac>`.
- [ ] `$$x^2 + y^2 = z^2$$` → ada `.katex-display`.
- [ ] `$\frac{1}{$` → tidak melempar error, menampilkan teks error KaTeX, dan `findMathErrors` mengembalikan 1 item.
- [ ] `<script>alert(1)</script>` → tidak ada elemen `<script>` di DOM.
- [ ] `[x](javascript:alert(1))` → tidak ada `href` berawalan `javascript:`.
- [ ] `![a](https://evil.com/x.png)` → tidak ada `<img>`. `![a](/api/v1/media/<uuid>)` → `<img>` dirender.
- [ ] `$\href{javascript:alert(1)}{x}$` → tidak ada anchor (`trust:false`).
- [ ] Playwright (mobile 360 px): halaman uji dengan persamaan panjang tidak menimbulkan scroll horizontal pada `documentElement`.

**Artefak:** `src/components/content/{MathContent,MediaImage}.tsx`, `src/lib/math.ts`

---

### [x] T-302 · UI · Komponen YouTube embed + normalisasi sisi klien

**Dependensi:** T-104, T-203  ·  **Asal:** item diskusi **#14** & **#19** (komponen bersama)

**Deskripsi:** Player YouTube yang ringan untuk HP, menghormati privasi anak, dan memakai aturan normalisasi yang sama dengan backend.

**Spesifikasi:**
- `src/lib/youtube.ts`: `normalizeYouTube(input) → {ok:true, id:string|null} | {ok:false}`, mencerminkan aturan Go di T-203.
- `<YouTubeEmbed videoId title />` dengan pola **facade**:
  - Awalnya menampilkan thumbnail `https://i.ytimg.com/vi/{id}/hqdefault.jpg` (rasio 16:9, `aspect-video`) dengan tombol play (`<button>` + `aria-label="Putar video: {title}"`).
  - Setelah diklik → `<iframe src="https://www.youtube-nocookie.com/embed/{id}?autoplay=1&rel=0&playsinline=1" title={title} allow="accelerometer; autoplay; clipboard-write; encrypted-media; gyroscope; picture-in-picture; web-share" allowFullScreen referrerPolicy="strict-origin-when-cross-origin" loading="lazy">`.
  - ID tidak valid → komponen mengembalikan `null`.
  - Keterangan kecil di bawahnya: "Video diputar dari YouTube".

**Ekspektasi hasil saat testing:**
- [ ] Vitest membaca `../testdata/youtube_cases.json` → **semua** kasus menghasilkan nilai yang sama dengan `expected` (paritas dengan Go).
- [ ] Render awal tidak memuat `<iframe>`. Setelah tombol diklik → ada iframe dengan `src` diawali `https://www.youtube-nocookie.com/embed/` dan atribut `referrerpolicy="strict-origin-when-cross-origin"`.
- [ ] `videoId="abc"` → tidak merender apa pun.
- [ ] **Manual** (butuh internet): di browser, video contoh benar-benar bisa diputar.

**Artefak:** `src/lib/youtube.ts`, `src/components/content/YouTubeEmbed.tsx`

---

### [x] T-303 · UI · Panel admin: dasbor dasar & manajemen bab

**Dependensi:** T-106, T-205, T-301, T-302  ·  **Asal:** item diskusi **#10** (bagian bab)

**Deskripsi:** Admin konten bisa menyusun struktur bab per kelas dengan cepat dari HP maupun laptop.

**Spesifikasi:**
- `/admin`: kartu ringkas per kelas (jumlah bab terbit/draf dan soal terbit/draf, dihitung dari endpoint list) serta tombol cepat "Tambah Bab" dan "Tambah Soal". Diganti statistik penuh di T-602.
- `/admin/bab`: tab Kelas 7/8/9 (`?kelas=7`), filter status, dan pencarian. Setiap baris menampilkan nomor urut, judul, badge status (Terbit/Draf/Diarsipkan), jumlah soal per tingkat, serta aksi Edit, Terbitkan/Batalkan, Arsipkan (dengan `ConfirmDialog`), dan Pulihkan (di filter arsip).
- Pengurutan: tombol ▲/▼ per baris (mudah di mobile dan aksesibel), lalu tombol "Simpan urutan" yang memanggil `PUT /reorder`. Drag-and-drop bersifat opsional.
- `/admin/bab/baru` & `/admin/bab/[id]`: field Kelas, Judul, Ringkasan konsep (textarea monospace, Markdown + LaTeX), dan Link/ID video (umpan balik langsung "ID terdeteksi: xxxx" atau pesan error, memakai `normalizeYouTube`). Tombol "Simpan draf" dan "Simpan & terbitkan". Pratinjau sederhana di bawah form (pratinjau penuh di T-305).
- Peringatan perubahan belum disimpan (`beforeunload`).
- Error validasi server dipetakan ke field. Toast untuk aksi yang sukses.

**Ekspektasi hasil saat testing (Playwright, admin dev + seed):**
- [ ] Buat bab Kelas 9 "Uji Bab" dengan link `https://youtu.be/dQw4w9WgXcQ` → muncul di urutan terakhir dengan badge Draf. Halaman edit menampilkan ID `dQw4w9WgXcQ`.
- [ ] Terbitkan → badge Terbit. Batalkan → Draf.
- [ ] Bab terakhir dinaikkan 2 kali lalu "Simpan urutan" → setelah reload, urutan tetap.
- [ ] Arsipkan (konfirmasi) → hilang dari daftar default, muncul di filter "Diarsipkan". Pulihkan berhasil.
- [ ] Link video tidak valid → pesan error tampil dan submit dicegah.
- [ ] Terbitkan dengan ringkasan pendek → pesan `PUBLISH_REQUIREMENTS_NOT_MET` tampil dengan jelas.
- [ ] Mobile 360 px: semua aksi bisa dijangkau tanpa scroll horizontal.

**Artefak:** `src/app/admin/(panel)/{page.tsx,bab/**}`, `src/components/admin/*`

---

### [x] T-304 · UI · Panel admin: bank soal, form soal, unggah gambar

**Dependensi:** T-206, T-207, T-303  ·  **Asal:** item diskusi **#10**

**Deskripsi:** Admin bisa menambah dan memperbarui soal, opsi, kunci, pembahasan, link video, dan gambar dengan cepat, termasuk alur input soal beruntun.

**Spesifikasi:**
- `/admin/soal`: filter Kelas → Bab (select bertingkat), Tingkat, Status, dan pencarian. State filter disimpan di query param. Tabel di desktop, kartu di mobile. Kolom: cuplikan soal, bab, badge tingkat, ikon gambar, status, waktu diperbarui. Aksi: Edit, Terbitkan/Batalkan, Arsipkan/Pulihkan. Ada paginasi.
- `/admin/soal/baru?bab=<id>` & `/admin/soal/[id]`:
  - Bab (select dikelompokkan per kelas), Tingkat (Mudah/Sedang/HOTS), Teks soal (textarea).
  - **Gambar soal:** pilih berkas (`accept="image/png,image/jpeg,image/webp"`, cek ≤ 5 MB di klien) → `POST /admin/media` dengan indikator unggah, lalu tampilkan thumbnail dengan tombol Ganti/Hapus.
  - **Opsi jawaban:** 2–5 baris berlabel A–E. Tiap baris punya textarea, radio "Kunci", tombol ▲/▼, dan Hapus. Tombol "Tambah opsi" dinonaktifkan di 5 opsi. Hapus dinonaktifkan di 2 opsi.
  - Pembahasan (textarea) dan Link video pembahasan (opsional, dengan umpan balik normalisasi).
  - Tombol: "Simpan draf", "Simpan & terbitkan", dan **"Simpan & buat soal baru"** (form di-reset tetapi bab dan tingkat dipertahankan).
  - zod mencerminkan aturan backend ("Pilih satu kunci jawaban", dan sebagainya).
- Error `415` → "Format gambar tidak didukung (gunakan PNG, JPG, atau WEBP)". Error `413` → "Ukuran gambar maksimal 5 MB".

**Ekspektasi hasil saat testing (Playwright):**
- [ ] Buat soal HOTS dengan LaTeX, unggah PNG fixture, 4 opsi, kunci C → muncul di daftar dengan ikon gambar dan status Draf. Halaman edit memuat nilai yang sama dan C terpilih sebagai kunci.
- [ ] Simpan tanpa memilih kunci → pesan "Pilih satu kunci jawaban" dan tidak ada request terkirim.
- [ ] Kurangi opsi sampai 2 → tombol Hapus nonaktif. Tambah sampai 5 → tombol Tambah nonaktif.
- [ ] Terbitkan tanpa pembahasan → error tampil. Setelah diisi → Terbit.
- [ ] "Simpan & buat soal baru" → form kosong, tetapi bab dan tingkat tetap terpilih.
- [ ] Berkas 6 MB → error di klien tanpa request. Berkas `.txt` yang diganti nama ke `.png` → pesan 415.
- [ ] Filter HOTS + bab tertentu → hanya baris yang cocok. Reload → filter tetap (dari query param).

**Artefak:** `src/app/admin/(panel)/soal/**`, `src/components/admin/{QuestionForm,OptionsEditor,ImageUploader}.tsx`

---

### [x] T-305 · UI · Live preview soal/materi + toolbar rumus

**Dependensi:** T-304  ·  **Asal:** item diskusi **#11** (+ toolbar rumus)

**Deskripsi:** Pratinjau langsung hasil render rumus, gambar, dan video **persis seperti yang akan dilihat siswa**, sehingga kesalahan simbol matematika tercegah sebelum soal terbit. Toolbar membantu guru yang belum terbiasa menulis LaTeX.

**Spesifikasi:**
- Komponen bersama **`<QuestionView>`** (`components/content/QuestionView.tsx`), yang juga akan dipakai player (T-505) dan pembahasan (T-506). Props: `{question_md, image_url?, options:[{id,label,content_md}], mode:'preview'|'answer'|'review', selectedOptionId?, correctOptionId?, explanation_md?, explanation_video_id?, onSelect?}`. Di task ini implementasikan mode `preview` (menampilkan soal, opsi, penanda kunci, dan bagian pembahasan).
- Tata letak: di layar ≥ 1024 px, form di kiri dan pratinjau di kanan (*sticky*). Di mobile, tab "Edit" dan "Pratinjau". Pratinjau di-*debounce* 250 ms.
- **Panel error rumus:** daftar segmen bermasalah dari `findMathErrors`. Jika ada error, tombol "Simpan & terbitkan" dinonaktifkan dengan keterangan. "Simpan draf" tetap bisa dengan peringatan.
- **Toolbar rumus** di atas setiap textarea konten. Tombol menyisipkan snippet di posisi kursor (jika kursor di luar `$…$`, snippet dibungkus `$`): Pecahan `\frac{a}{b}`, Akar `\sqrt{x}`, Akar ke-n `\sqrt[n]{x}`, Pangkat `x^{2}`, Indeks `x_{1}`, `\times`, `\div`, `\pm`, `\le`, `\ge`, `\neq`, `\pi`, derajat `^\circ`, `\angle`, `\triangle`, Inline `$…$`, Blok `$$…$$`.
- Tombol **"Panduan rumus"** membuka modal berisi tabel contoh (tulisan → hasil render), termasuk cara menulis `\$` untuk mata uang dolar.
- Form bab (T-303) juga memakai pratinjau penuh (ringkasan + video facade).

**Ekspektasi hasil saat testing:**
- [ ] Vitest: menyisipkan `\frac{a}{b}` di tengah teks pada posisi kursor (`selectionStart`) menghasilkan string yang diharapkan dan dibungkus `$`. Jika kursor sudah di dalam `$…$`, tidak ada `$` tambahan.
- [ ] Playwright: mengetik `$\frac{3}{4}$` → pecahan terender di pratinjau dalam ≤ 1 detik.
- [ ] Playwright: mengetik `$\frac{3}{$` → panel error tampil dan "Simpan & terbitkan" nonaktif. Setelah diperbaiki → aktif lagi.
- [ ] Gambar yang diunggah dan link video yang valid (thumbnail facade) langsung tampil di pratinjau.
- [ ] Mobile 360 px: tab Edit/Pratinjau bisa berpindah dan isi form tetap tersimpan.

**Artefak:** `src/components/content/QuestionView.tsx`, `src/components/admin/{LivePreview,MathToolbar,MathGuideModal}.tsx`

---

## FASE 4 — KATALOG SISWA

### [x] T-401 · Backend · Endpoint katalog kelas, bab & materi

**Dependensi:** T-102, T-206, T-207  ·  **Asal:** item diskusi **#12**

**Deskripsi:** Siswa mengambil daftar kelas, bab, ringkasan konsep, dan ID video dengan cepat dan konsisten. Hanya konten terbit yang dikirim.

**Spesifikasi** (login wajib, STUDENT atau ADMIN):

| Endpoint | Respons `data` |
|---|---|
| `GET /api/v1/grades` | `[{id, name, chapter_count}]` (bab terbit dan tidak diarsipkan) |
| `GET /api/v1/grades/{gradeId}/chapters` | `[{id, title, sort_order, has_video, question_counts:{EASY,MEDIUM,HOTS,total}}]`. Hanya bab terbit, dan hitungan hanya soal terbit. `gradeId` di luar 7–9 → 404. |
| `GET /api/v1/chapters/{id}` | `{id, grade_id, grade_name, title, summary_md, youtube_video_id, question_counts, prev_chapter:{id,title}\|null, next_chapter:{id,title}\|null}`. Bab draf atau diarsipkan → 404. |

- Hitungan diambil dalam satu query agregat (`COUNT(*) FILTER (WHERE …)`), tanpa N+1.
- Respons **tidak** memuat data soal apa pun (apalagi kunci jawaban).

**Ekspektasi hasil saat testing:**
- [ ] Dengan seed: `/grades` → 3 item, `chapter_count` kelas 7 = 2 (bab draf *Himpunan* tidak dihitung).
- [ ] `/grades/7/chapters` → urut sesuai `sort_order`, dengan `question_counts` = `{EASY:2, MEDIUM:2, HOTS:2, total:6}` (soal draf tidak dihitung).
- [ ] `/chapters/{id bab draf}` → 404. Bab diarsipkan → 404. `/grades/10/chapters` → 404.
- [ ] Anonim → 401.
- [ ] Waktu respons lokal < 100 ms (log `latency_ms`).

**Artefak:** `internal/content/catalog_*.go`, `docs/api.md`

---

### [x] T-402 · UI · Pemilihan kelas & bab

**Dependensi:** T-106, T-401  ·  **Asal:** item diskusi **#13**

**Deskripsi:** Siswa mudah menemukan dan memilih bab yang ingin dipelajari.

**Spesifikasi:**
- `/belajar`: kartu Kelas 7/8/9. Kelas milik siswa ditandai "Kelasmu" dan ditaruh paling depan. Tiap kartu menampilkan jumlah bab dan mengarah ke `/belajar/kelas/[grade]`.
- `/belajar/kelas/[grade]`: grid responsif (1 kolom di mobile, 2 di tablet, 3 di desktop). Tiap kartu bab berisi nomor, judul, badge jumlah soal per tingkat, dan ikon video. Tersedia pencarian judul dan filter "Punya video" di sisi klien, *empty state*, serta `grade` tidak valid → `notFound()`.
- Server Components + `serverFetch`, dengan `loading.tsx` (skeleton) dan `error.tsx` (tombol coba lagi).

**Ekspektasi hasil saat testing (Playwright, `siswa8`):**
- [ ] `/belajar` → 3 kartu, dengan Kelas 8 bertanda "Kelasmu" di posisi pertama.
- [ ] Klik Kelas 7 → bab tampil sesuai urutan dengan badge "Mudah 2 · Sedang 2 · HOTS 2".
- [ ] Pencarian "aljabar" → hanya *Bentuk Aljabar* yang tampil.
- [ ] `/belajar/kelas/10` → halaman 404.
- [ ] Mobile 360 px: satu kolom tanpa scroll horizontal.

**Artefak:** `src/app/(student)/belajar/**`, `src/components/catalog/*`

---

### [x] T-403 · UI · Halaman bab: ringkasan konsep & video singkat

**Dependensi:** T-301, T-302, T-402  ·  **Asal:** item diskusi **#14**

**Deskripsi:** Siswa memahami konsep dasar lewat ringkasan kilat dan video singkat langsung di aplikasi sebelum berlatih.

**Spesifikasi:**
- `/belajar/bab/[chapterId]`: breadcrumb (Belajar › Kelas 7 › Judul bab), judul, bagian **"Ringkasan Kilat"** (`MathContent`), bagian **"Video Singkat"** (`YouTubeEmbed`, disembunyikan jika tidak ada video), dan bagian **"Latihan Soal"** berisi jumlah soal per tingkat serta area kosong untuk form mulai latihan (diisi di T-505). Ada navigasi bab sebelumnya/berikutnya.
- Bab draf atau tidak dikenal → `notFound()`.

**Ekspektasi hasil saat testing (Playwright):**
- [ ] Bab seed dengan ringkasan LaTeX → ada elemen `.katex`.
- [ ] Bab dengan video → thumbnail facade tampil. Klik → iframe `youtube-nocookie`. Bab tanpa video → bagian video tidak ada.
- [ ] Tautan sebelumnya/berikutnya menuju bab yang benar sesuai urutan.
- [ ] Membuka URL bab draf langsung → halaman 404.
- [ ] Mobile: persamaan blok panjang hanya di-scroll di dalam kontainernya.

**Artefak:** `src/app/(student)/belajar/bab/[chapterId]/page.tsx`

---

## FASE 5 — LATIHAN, PENILAIAN & PROGRES

### [x] T-501 · DB · Tabel `quiz_attempts`, `attempt_answers`, `user_chapter_progress`

**Dependensi:** T-202  ·  **Asal:** item diskusi **#15** + **#20** (dipindah lebih awal)

**Deskripsi:** Setiap sesi latihan dan jawaban per butir soal terekam lengkap, dan rekap per bab bisa dibaca cepat tanpa menghitung ulang seluruh riwayat.

**Spesifikasi** (migrasi `000005_practice`):

```sql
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
```

- Query upsert progres (dipakai di T-503):

```sql
-- name: UpsertChapterProgress :exec
INSERT INTO user_chapter_progress
  (user_id, chapter_id, best_score, last_score, attempts_count, total_correct, total_answered, accuracy_pct, last_attempt_at)
VALUES ($1, $2, $3, $3, 1, $4, $5, round($4 * 100.0 / $5, 2), $6)
ON CONFLICT (user_id, chapter_id) DO UPDATE SET
  best_score      = GREATEST(user_chapter_progress.best_score, EXCLUDED.best_score),
  last_score      = EXCLUDED.last_score,
  attempts_count  = user_chapter_progress.attempts_count + 1,
  total_correct   = user_chapter_progress.total_correct + EXCLUDED.total_correct,
  total_answered  = user_chapter_progress.total_answered + EXCLUDED.total_answered,
  accuracy_pct    = round((user_chapter_progress.total_correct + EXCLUDED.total_correct) * 100.0
                          / (user_chapter_progress.total_answered + EXCLUDED.total_answered), 2),
  last_attempt_at = EXCLUDED.last_attempt_at,
  updated_at      = now();
```

- Query lain: `CreateAttempt`, `InsertAttemptAnswer`, `GetAttemptForUser`, `ListAttemptItems` (JOIN soal + opsi, urut `position`), `SaveAnswer`, `LockAttemptForUpdate` (`SELECT … FOR UPDATE`), `GradeAttemptAnswers` (`UPDATE … FROM question_options`), `FinalizeAttempt`, `PickQuestions(chapter, difficulty|null, limit)` (`ORDER BY random()`), `GetActiveAttempt(user, chapter)`, `ListProgressForUser`, `ListSubmittedAttempts` (paginasi).

**Ekspektasi hasil saat testing:**
- [ ] `up → down → up` sukses.
- [ ] `status='SUBMITTED'` tanpa `score` → check violation.
- [ ] Soal yang sama dua kali dalam satu attempt → PK violation.
- [ ] Menghapus `question_option` yang direferensikan `attempt_answers` → FK violation `23503`.
- [ ] Upsert progres dua kali dengan (score 80, 8/10) lalu (score 60, 6/10) → `best_score=80`, `last_score=60`, `attempts_count=2`, `total_correct=14`, `total_answered=20`, `accuracy_pct=70.00`.
- [ ] Menghapus user ikut menghapus attempt, jawaban, dan progresnya.

**Artefak:** `migrations/000005_*`, `queries/practice.sql`, `queries/progress.sql`

---

### [x] T-502 · Backend · Sesi latihan: mulai, ambil, simpan jawaban

**Dependensi:** T-401, T-501  ·  **Asal:** item diskusi **#16** (bagian 1)

**Deskripsi:** Siswa memulai sesi latihan bertahap/per tingkat, menerima soal **tanpa kunci**, dan jawabannya tersimpan otomatis.

**Spesifikasi** (login wajib, STUDENT atau ADMIN):
- `POST /api/v1/attempts` dengan body `{chapter_id, difficulty_mode: "EASY"|"MEDIUM"|"HOTS"|"MIXED", question_count: 5..20 (default 10), timed: bool (default false)}`:
  - Bab harus terbit dan aktif, jika tidak → 404.
  - Pemilihan soal: hanya soal terbit dan aktif. Mode spesifik → acak N dari tingkat itu. `MIXED` → acak N dari semua, lalu diurutkan Mudah → Sedang → HOTS (acak di dalam tiap tingkat).
  - Soal tersedia < N → pakai semua. 0 soal → 409 `NO_QUESTIONS_AVAILABLE`.
  - `timed` → `time_limit_seconds = n × 90`, `expires_at = now() + limit`.
  - Satu transaksi: insert attempt dan baris `attempt_answers` (posisi 1..n). Respons 201 berisi payload attempt.
- `GET /api/v1/attempts/{id}` (hanya pemilik, selain itu 404) → `{id, chapter:{id,title,grade_id}, difficulty_mode, status, total_questions, time_limit_seconds, started_at, expires_at, server_time, questions:[{id, position, difficulty, question_md, image_url, options:[{id,label,content_md}], selected_option_id}], result: null | {score, correct_count, completed_at}}`. **Tidak pernah** memuat `is_correct`, `explanation_md`, atau `explanation_youtube_id`.
- `PUT /api/v1/attempts/{id}/answers/{questionId}` dengan body `{selected_option_id: uuid|null}`:
  - Bukan pemilik → 404. Status SUBMITTED → 409 `ATTEMPT_ALREADY_SUBMITTED`. Soal tidak ada di attempt → 404.
  - Opsi bukan milik soal itu → 422.
  - `now() > expires_at + 10s` → 409 `ATTEMPT_EXPIRED`.
  - Set `answered_at`. Respons `200 {data:{question_id, selected_option_id}}`.
- `GET /api/v1/me/attempts/active?chapter_id=` → attempt `IN_PROGRESS` terbaru yang belum kedaluwarsa untuk bab tersebut, atau `null` (untuk fitur "Lanjutkan latihan").

**Ekspektasi hasil saat testing:**
- [ ] Mulai `EASY` 5 soal di bab seed (tersedia 2 soal EASY) → 201 dengan 2 soal.
- [ ] Mulai `MIXED` 10 → 6 soal dengan urutan tingkat `EASY, EASY, MEDIUM, MEDIUM, HOTS, HOTS`.
- [ ] Dijalankan 20 kali → ID soal draf **tidak pernah** muncul.
- [ ] Body mentah `GET /attempts/{id}` tidak memuat substring `is_correct` maupun `explanation`.
- [ ] Siswa lain → 404. Anonim → 401.
- [ ] Simpan jawaban dengan opsi milik soal lain → 422. `questionId` di luar attempt → 404. `null` → jawaban terhapus.
- [ ] Attempt bertimer dengan `expires_at` di-set ke masa lalu (via SQL) → simpan jawaban → 409 `ATTEMPT_EXPIRED`.
- [ ] Bab draf → 404. Bab tanpa soal terbit → 409 `NO_QUESTIONS_AVAILABLE`.
- [ ] `question_count: 3` → 422. `25` → 422.
- [ ] `/me/attempts/active` mengembalikan attempt yang baru dibuat. Setelah kedaluwarsa → `null`.

**Artefak:** `internal/practice/*`, `docs/api.md`

---

### [x] T-503 · Backend · Submit, penilaian otomatis & pembaruan progres

**Dependensi:** T-206, T-502  ·  **Asal:** item diskusi **#16** (bagian 2) + **#18** (bagian pembaruan progres)

**Deskripsi:** Penilaian akurat dan aman karena kunci hanya diproses di backend. Progres per bab diperbarui atomik dalam transaksi yang sama.

**Spesifikasi:**
- `POST /api/v1/attempts/{id}/submit` (pemilik), dalam satu transaksi:
  1. `LockAttemptForUpdate`. Jika sudah `SUBMITTED` → kembalikan hasil yang ada (200, idempoten).
  2. `GradeAttemptAnswers`: `is_correct = (opsi terpilih is_correct)`. Jawaban kosong → `false`.
  3. Hitung `correct_count` dan `score = round(benar×100/total)`, lalu set `completed_at`, status `SUBMITTED`.
  4. `UpsertChapterProgress`.
  - Respons: `200 {data:{attempt_id, score, correct_count, total_questions, duration_seconds, progress:{best_score, last_score, accuracy_pct, attempts_count}}}`.
- Submit diizinkan kapan saja, termasuk setelah waktu habis. Jawaban yang tersimpan sebelum batas waktu tetap dinilai.
- **Proteksi opsi terpakai (memperbarui T-206):** pada `PUT /admin/questions/{id}`, FK violation `23503` saat menghapus opsi dipetakan ke 409 `OPTION_IN_USE` dengan pesan "Opsi ini sudah pernah dipilih siswa sehingga tidak dapat dihapus. Ubah teksnya atau arsipkan soal." Seluruh transaksi di-rollback.

**Ekspektasi hasil saat testing:**
- [ ] 10 soal dengan 7 benar → `score=70`. 2/3 → 67. 1/3 → 33. Tidak ada yang dijawab → 0.
- [ ] Submit dua kali → hasil identik, dan `attempts_count` progres hanya bertambah 1.
- [ ] 5 goroutine submit bersamaan → tidak ada error 500, dan `attempts_count` bertambah tepat 1.
- [ ] Dua attempt (80 lalu 60) di bab yang sama → `best=80`, `last=60`, akurasi kumulatif benar.
- [ ] Setelah submit, simpan jawaban → 409 `ATTEMPT_ALREADY_SUBMITTED`.
- [ ] Pengguna lain submit → 404.
- [ ] Admin menghapus opsi yang pernah dipilih → 409 `OPTION_IN_USE` dan soal tidak berubah. Menghapus opsi yang belum pernah dipilih → 200.
- [ ] Body submit dengan field tambahan (misalnya `{"score":100}`) → 400 (field tak dikenal ditolak).

**Artefak:** `internal/practice/submit.go`, perubahan `internal/content/questions_*.go`

---

### [x] T-504 · Backend · Pembahasan, rekap progres & riwayat

**Dependensi:** T-503  ·  **Asal:** item diskusi **#18**

**Deskripsi:** Setelah latihan selesai, siswa memperoleh kunci, pembahasan teks dan video, serta data progres yang akurat.

**Spesifikasi:**
- `GET /api/v1/attempts/{id}/review` (pemilik; hanya `SUBMITTED`, jika belum → 409 `ATTEMPT_NOT_SUBMITTED`):
  `{attempt:{id, score, correct_count, total_questions, difficulty_mode, started_at, completed_at, duration_seconds}, chapter:{id, title, grade_id, youtube_video_id}, items:[{position, question_id, difficulty, question_md, image_url, options:[{id,label,content_md,is_correct}], selected_option_id, is_correct, key_changed, explanation_md, explanation_youtube_id}]}`
  - `is_correct` diambil dari nilai tersimpan saat submit (historis).
  - `key_changed = true` jika `is_correct` historis berbeda dengan evaluasi terhadap kunci saat ini.
- `GET /api/v1/me/progress` →
  `{summary:{chapters_attempted, total_attempts, avg_best_score, overall_accuracy_pct}, chapters:[{chapter_id, chapter_title, grade_id, best_score, last_score, accuracy_pct, attempts_count, last_attempt_at, needs_review}], needs_review:[…subset, urut last_score naik], not_started:[{chapter_id, title}]}`
  - `needs_review = last_score < 70`. `not_started` = bab terbit di **kelas siswa** yang belum pernah dikerjakan. Bab draf atau diarsipkan dikecualikan dari semua daftar.
- `GET /api/v1/me/attempts?chapter_id=&page=&page_size=` → riwayat attempt `SUBMITTED` (terbaru dulu): `{id, chapter_id, chapter_title, difficulty_mode, score, correct_count, total_questions, completed_at}`.

**Ekspektasi hasil saat testing:**
- [ ] Review sebelum submit → 409. Setelah submit → jumlah `items` = `total_questions`, tiap item punya `explanation_md` yang tidak kosong, dan jumlah item `is_correct=true` = `correct_count`.
- [ ] Review attempt milik pengguna lain → 404.
- [ ] Skenario: bab A skor 50 → masuk `needs_review`. Lalu skor 90 → keluar dari `needs_review` dengan `best=90`.
- [ ] `not_started` memuat bab kelas siswa yang belum dikerjakan, dan tidak memuat bab kelas lain.
- [ ] Riwayat berhalaman, terbaru dulu, tanpa attempt `IN_PROGRESS`.
- [ ] Admin mengubah kunci setelah attempt → item terkait punya `key_changed: true`.

**Artefak:** `internal/practice/review.go`, `internal/progress/*`, `docs/api.md`

---

### [x] T-505 · UI · Mulai latihan & player soal interaktif

**Dependensi:** T-305, T-403, T-503  ·  **Asal:** item diskusi **#17**

**Deskripsi:** Siswa mengerjakan soal satu per satu dengan navigasi nomor, timer opsional, dan autosave, lalu mengumpulkan jawaban tanpa kendala UI.

**Spesifikasi:**
- **Form "Mulai Latihan"** di halaman bab (mengisi area dari T-403):
  - Pilihan mode: **Bertahap** (MIXED, default), Mudah, Sedang, HOTS. Mode dengan 0 soal dinonaktifkan, dan tiap mode menampilkan jumlah soal tersedia.
  - Jumlah soal (5/10/15/20, dibatasi jumlah tersedia, dengan teks "tersedia n soal").
  - Toggle "Pakai timer" (menampilkan estimasi n × 1,5 menit).
  - Jika ada attempt aktif → banner "Kamu punya latihan yang belum selesai" + tombol **Lanjutkan**.
  - Submit → `POST /attempts` → `router.push('/latihan/{id}')`.
- **Player `/latihan/[attemptId]`** (Client Component dengan data awal dari server). Jika status `SUBMITTED` → redirect ke `/hasil`.
  - Header berisi judul bab, "Soal 3 dari 10", dan timer (hitung mundur dari `expires_at`, dikoreksi selisih jam dengan `server_time`; berubah merah jika < 60 detik).
  - Progress bar menunjukkan jumlah soal terjawab.
  - `QuestionView mode="answer"`: opsi berupa kartu radio besar yang mudah diketuk (A–E).
  - **Autosave:** saat opsi dipilih → `PUT answer` (optimistik) dengan indikator "Menyimpan…" / "Tersimpan" / "Gagal menyimpan" + tombol **Coba lagi** (retry otomatis 3× dengan backoff).
  - Navigasi: tombol Sebelumnya/Berikutnya dan grid nomor soal (terjawab = terisi, saat ini = ring, belum = outline; dapat dilipat di mobile).
  - Tombol **Kumpulkan** membuka `ConfirmDialog` ("Masih ada 2 soal belum dijawab. Kumpulkan sekarang?") → `POST submit` → `/latihan/{id}/hasil`.
  - Timer mencapai 0 → submit otomatis **sekali**, dengan pemberitahuan.
  - Pintasan keyboard (desktop): `1`–`5` / `A`–`E` memilih opsi, `←`/`→` berpindah soal.
  - Banner "Koneksi terputus" saat offline (`navigator.onLine` / event).
  - Reload halaman → jawaban dipulihkan dari server.

**Ekspektasi hasil saat testing (Playwright, `siswa8`):**
- [ ] Mulai mode Bertahap 5 soal tanpa timer → player menampilkan "Soal 1 dari 5". Jawab 3 soal lalu reload → 3 jawaban masih terpilih.
- [ ] Klik nomor 5 di grid → pindah ke soal 5.
- [ ] Kumpulkan dengan 2 soal kosong → dialog menyebut "2 soal belum dijawab". Konfirmasi → mendarat di `/hasil`.
- [ ] Attempt bertimer: jam dimajukan dengan `page.clock` melewati batas → submit otomatis dan mendarat di `/hasil`.
- [ ] Membuka `/latihan/{id}` milik siswa lain → halaman 404.
- [ ] Setelah submit, kembali ke `/latihan/{id}` → diarahkan ke `/hasil`.
- [ ] Request `PUT` diblokir (`page.route(...).abort()`) → indikator "Gagal menyimpan" muncul. Setelah blokir dilepas → "Coba lagi" berhasil.
- [ ] Ada attempt aktif → halaman bab menampilkan banner "Lanjutkan" yang menuju attempt yang sama.
- [ ] Mobile 360 px: opsi selebar layar dengan tinggi ≥ 44 px, dan LaTeX panjang tidak membuat halaman bisa digeser horizontal.

**Artefak:** `src/app/(student)/latihan/[attemptId]/page.tsx`, `src/components/quiz/{StartPracticeForm,QuizPlayer,QuestionNav,Timer,SaveIndicator}.tsx`

---

### [x] T-506 · UI · Hasil, pembahasan instan & video pembahasan

**Dependensi:** T-504, T-505  ·  **Asal:** item diskusi **#19**

**Deskripsi:** Siswa langsung memahami cara menyelesaikan soal, baik yang salah maupun yang benar.

**Spesifikasi:**
- `/latihan/[attemptId]/hasil`:
  - Kartu skor: skor besar, "7 dari 10 benar", durasi, dan pesan sesuai rentang skor (≥ 85 "Mantap! 🎉", 70–84 "Bagus, sedikit lagi!", < 70 "Yuk pelajari pembahasan lalu coba lagi"). Tampilkan juga skor terbaik bab.
  - Tombol: **Ulangi latihan** (pengaturan sama → attempt baru), **Kembali ke bab**, **Lihat progres**.
  - Daftar pembahasan dengan tab filter **Semua / Salah / Benar / Tidak dijawab**. Tiap item memakai `QuestionView mode="review"`:
    - Jawaban siswa ditandai ikon ✗ + label "Jawabanmu" (merah) jika salah, atau ✓ (hijau) jika benar. Opsi kunci ditandai "Kunci" (hijau).
    - Pembahasan (`MathContent`) dan video pembahasan (`YouTubeEmbed`) jika ada.
    - Jika `key_changed` → catatan "Kunci jawaban soal ini telah diperbarui guru".
  - Di mobile, item dapat dilipat, dan item salah pertama terbuka otomatis.
  - Tautan "Tonton ulang video materi" jika bab punya video.
- Attempt `IN_PROGRESS` → redirect ke player.

**Ekspektasi hasil saat testing (Playwright, memakai fixture kunci dari T-207):**
- [ ] Jawab 6 soal dengan tepat 1 salah → kartu menampilkan "5 dari 6 benar" dan skor 83.
- [ ] Tab "Salah" menampilkan tepat 1 item, dengan pembahasan berisi `.katex` dan opsi kunci bertanda "Kunci".
- [ ] "Ulangi latihan" membuat attempt baru dengan mode dan jumlah yang sama.
- [ ] Membuka `/hasil` untuk attempt yang belum dikumpulkan → diarahkan ke player.
- [ ] Status benar/salah tidak hanya dibedakan lewat warna (ada ikon dan teks), dicek dengan assert teks "Jawabanmu" dan "Kunci".

**Artefak:** `src/app/(student)/latihan/[attemptId]/hasil/page.tsx`, `src/components/quiz/{ResultSummary,ReviewList}.tsx`, mode `review` pada `QuestionView`

---

### [x] T-507 · UI · Dasbor progres & akurasi per bab

**Dependensi:** T-402, T-504  ·  **Asal:** item diskusi **#21**

**Deskripsi:** Siswa memantau perkembangan dan fokus memperbaiki bab yang masih lemah.

**Spesifikasi:**
- `/progres`:
  - Kartu ringkasan: bab dicoba, total latihan, rata-rata skor terbaik, dan akurasi keseluruhan.
  - Bagian **"Perlu diulang"** (urut skor terakhir terendah), masing-masing dengan CTA "Latihan lagi" (→ halaman bab).
  - Bagian **"Belum dicoba"** (bab di kelas siswa).
  - Bagian **"Semua bab"**: filter kelas, berisi skor terbaik, skor terakhir, bar akurasi, jumlah latihan, dan tanggal terakhir (WIB).
  - Bagian **"Riwayat terbaru"** (`/me/attempts`) dengan tautan ke halaman hasil.
  - *Empty state* untuk siswa baru: "Belum ada latihan. Mulai dari bab pertama Kelas 8" + tombol.
- Kartu bab di T-402 diperkaya dengan badge skor terbaik (data dari `/me/progress`).

**Ekspektasi hasil saat testing (Playwright):**
- [ ] Siswa baru → *empty state* tampil, dan "Belum dicoba" berisi bab kelasnya.
- [ ] Dua latihan di satu bab (skor 50 lalu 90) → terbaik 90, terakhir 90, akurasi kumulatif sesuai hitungan, dan bab tidak ada di "Perlu diulang".
- [ ] Bab dengan skor terakhir 50 → muncul di "Perlu diulang" dengan CTA menuju halaman bab.
- [ ] Kartu bab di `/belajar/kelas/[grade]` menampilkan badge skor terbaik.
- [ ] Tanggal tampil dalam format Indonesia/WIB (misalnya `13 Des 2026, 16.00`).

**Artefak:** `src/app/(student)/progres/page.tsx`, `src/components/progress/*`

---

## FASE 6 — OPERASIONAL ADMIN & FREEMIUM (TAMBAHAN HASIL REVIEW)

### [x] T-601 · Backend · Statistik admin, manajemen siswa, akun mandiri siswa

**Dependensi:** T-504  ·  **Asal:** tambahan (diskusi: "Peran Anda: mengelola akun/pengguna", "Analitik performa")

**Deskripsi:** Admin sistem bisa memantau penggunaan dan mengelola akun siswa tanpa infrastruktur email. Siswa bisa mengubah profil dan password sendiri.

**Spesifikasi:**
- `GET /api/v1/admin/stats` → `{students_total, students_active_7d, attempts_7d, chapters:{published, draft}, questions:{published, draft, by_grade:{7,8,9}}, hardest_questions:[{question_id, excerpt, chapter_title, answers, correct_rate}]}`. `hardest_questions` = 5 soal terbit dengan ≥ 5 jawaban dan tingkat benar terendah (bahan evaluasi guru).
- `GET /api/v1/admin/students?q=&grade=&status=active|inactive&page=` → `{id, name, email, grade_level, is_active, created_at, last_login_at, attempts_count}`.
- `GET /api/v1/admin/students/{id}` → profil, daftar progres, dan 20 attempt terakhir.
- `PATCH /api/v1/admin/students/{id}` dengan body `{is_active?, grade_level?}`. Menonaktifkan akun langsung menghapus semua sesinya.
- `POST /api/v1/admin/students/{id}/reset-password` → buat password sementara 12 karakter (alfabet tanpa karakter ambigu), simpan hash, hapus sesi, lalu kembalikan `{temporary_password}` **sekali**. Password ini **tidak** dicatat di log.
- Target harus ber-role STUDENT. ID admin → 404.
- Akun mandiri:
  - `PATCH /api/v1/me` dengan body `{name?, grade_level?}` (grade hanya untuk STUDENT).
  - `PUT /api/v1/me/password` dengan body `{current_password, new_password}`. Password lama salah → 422 dengan field `current_password`. Sukses → hapus sesi lain dan pertahankan sesi saat ini.

**Ekspektasi hasil saat testing:**
- [ ] Angka `/admin/stats` cocok dengan hasil query SQL manual pada data seed dan skenario test.
- [ ] Siswa dinonaktifkan → sesi aktifnya ke `/auth/me` → 401. Login → 403 `ACCOUNT_DISABLED`.
- [ ] Reset password → password lama 401, password sementara 200, dan output log tidak memuat password sementara (`grep`).
- [ ] Siswa mengganti password dengan password lama salah → 422. Dengan password benar → 200, sesi lain (dari browser kedua) → 401, sesi saat ini tetap valid.
- [ ] `PATCH /me` mengubah kelas → `/auth/me` menampilkan kelas baru.
- [ ] Endpoint admin dengan target ID admin → 404. Siswa mengakses `/admin/students` → 403.
- [ ] Pencarian dan paginasi siswa bekerja (`meta.total` benar).

**Artefak:** `internal/admin/*`, perubahan `internal/auth/*`, `docs/api.md`

---

### [x] T-602 · UI · Dasbor statistik, halaman siswa (admin), halaman akun (siswa)

**Dependensi:** T-303, T-601  ·  **Asal:** tambahan

**Spesifikasi:**
- `/admin`: kartu statistik (siswa total/aktif 7 hari, latihan 7 hari, konten terbit/draf) dan daftar **"Soal tersulit"** dengan tautan ke halaman edit soal.
- `/admin/siswa`: pencarian, filter kelas dan status, serta paginasi.
- `/admin/siswa/[id]`: profil, toggle Aktif/Nonaktif (konfirmasi), ubah kelas, **Reset password** (modal menampilkan password sementara **sekali** + tombol salin + peringatan "Catat dan berikan ke siswa; tidak akan ditampilkan lagi"), tabel progres, dan riwayat latihan.
- `/akun` (siswa): ubah nama dan kelas, serta ganti kata sandi.

**Ekspektasi hasil saat testing (Playwright):**
- [ ] Dasbor menampilkan angka yang sama dengan respons `/admin/stats`.
- [ ] Admin menonaktifkan siswa (dengan sesi siswa terbuka di context browser lain) → navigasi berikutnya pada sesi siswa diarahkan ke `/masuk`.
- [ ] Reset password → modal menampilkan password. Setelah modal ditutup, password tidak bisa ditampilkan lagi. Siswa bisa login dengan password tersebut.
- [ ] Siswa mengganti kelas di `/akun` → header menampilkan kelas baru, dan `/belajar` menandai kelas baru sebagai "Kelasmu".
- [ ] Ganti password dengan password lama salah → error tampil di field yang tepat.

**Artefak:** `src/app/admin/(panel)/{page.tsx,siswa/**}`, `src/app/(student)/akun/page.tsx`

---

### [x] T-603 · DB+Backend · Bab premium & akses premium manual

**Dependensi:** T-601  ·  **Asal:** tambahan (model bisnis **freemium** dari diskusi)

**Deskripsi:** Sebagian bab dikunci untuk pengguna premium. Admin mengaktifkan akses premium secara manual setelah orang tua membayar di luar aplikasi (misalnya transfer). Payment gateway otomatis masuk backlog.

**Spesifikasi** (migrasi `000006_premium`):

```sql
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
```

- `HasPremium(user)`: bernilai benar jika role ADMIN **atau** ada grant dengan `revoked_at IS NULL AND now() BETWEEN starts_at AND ends_at`.
- Perubahan endpoint:
  - CRUD bab admin menerima dan mengembalikan `is_premium`.
  - `GET /grades/{id}/chapters` menambahkan `is_premium` dan `locked`.
  - `GET /chapters/{id}` untuk bab terkunci → 200 dengan `locked:true`, sementara `summary_md` dan `youtube_video_id` bernilai `null` (judul dan jumlah soal tetap tampil).
  - `POST /attempts` di bab terkunci → 403 `PREMIUM_REQUIRED`. Attempt yang sudah berjalan tetap boleh disubmit, dan pembahasan riwayat tetap bisa dibuka.
  - `/auth/me` menambahkan `premium:{active, ends_at|null}`.
- Admin:
  - `POST /api/v1/admin/students/{id}/premium` dengan body `{months: 1..12, note}` → grant baru. Jika masih ada grant aktif, `starts_at` = `ends_at` terbesar yang aktif (masa premium menumpuk).
  - `DELETE /api/v1/admin/students/{id}/premium/{grantId}` → isi `revoked_at`.
  - Detail siswa memuat riwayat grant.

**Ekspektasi hasil saat testing:**
- [ ] Bab ditandai premium → siswa gratis melihat `locked:true`, detail tanpa ringkasan, dan `POST /attempts` → 403 `PREMIUM_REQUIRED`.
- [ ] Grant 1 bulan → `locked:false` dan bisa mulai latihan. Cabut → terkunci lagi.
- [ ] Grant dengan `ends_at` di masa lalu (via SQL) → terkunci.
- [ ] Dua kali grant 1 bulan → `ends_at` sekitar now + 2 bulan (toleransi ±1 menit).
- [ ] Admin selalu `locked:false`.
- [ ] Attempt yang dimulai sebelum bab dikunci tetap bisa disubmit dan direview.
- [ ] Migrasi `up → down → up` sukses.

**Artefak:** `migrations/000006_*`, `internal/premium/*`, perubahan `internal/content/*`, `internal/practice/*`, `internal/auth/*`

---

### [x] T-604 · UI · Tampilan terkunci, halaman premium, kelola premium

**Dependensi:** T-507, T-602, T-603  ·  **Asal:** tambahan

**Spesifikasi:**
- **Siswa:**
  - Badge 🔒 "Premium" di kartu bab yang terkunci.
  - Halaman bab terkunci menampilkan cuplikan (judul dan jumlah soal) + CTA **"Buka akses Premium"** → `/premium`.
  - `/premium`: daftar manfaat, status ("Premium aktif s.d. 13 Jan 2027" / "Belum premium"), dan tombol hubungi admin (`NEXT_PUBLIC_CONTACT_URL`, misalnya WhatsApp).
  - Badge "Premium" di header jika aktif.
- **Admin:**
  - Toggle "Bab premium" di form bab dan badge di daftar bab.
  - Bagian Premium di detail siswa: status, form "Aktifkan Premium" (1/3/6/12 bulan + catatan pembayaran), dan riwayat grant dengan tombol **Cabut** (konfirmasi).

**Ekspektasi hasil saat testing (Playwright):**
- [ ] Siswa gratis melihat badge kunci, halaman bab berupa cuplikan, dan tidak ada form mulai latihan.
- [ ] Admin mengaktifkan premium 1 bulan → setelah siswa reload, bab terbuka dan latihan bisa dimulai. `/premium` menampilkan tanggal berakhir yang benar (WIB).
- [ ] Admin mencabut → setelah siswa reload, bab terkunci lagi.
- [ ] Toggle premium di form bab tersimpan dan tampil di daftar.

**Artefak:** `src/app/(public)/premium/page.tsx`, perubahan komponen katalog/bab/header dan halaman admin siswa & bab

---

## FASE 7 — HARDENING & RILIS

### [ ] T-701 · Backend+UI · Hardening keamanan, aksesibilitas & kinerja

**Dependensi:** T-604  ·  **Asal:** item diskusi **#22** (lanjutan)

**Spesifikasi:**
- **Header Next.js** (hanya di produksi, via `headers()` di `next.config.ts`):
  - `Content-Security-Policy: default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob: https://i.ytimg.com; font-src 'self' data:; frame-src https://www.youtube-nocookie.com; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'`
  - `Referrer-Policy: strict-origin-when-cross-origin` (**jangan** `no-referrer`, karena embed YouTube membutuhkan referrer)
  - `X-Content-Type-Options: nosniff`, `Permissions-Policy: camera=(), microphone=(), geolocation=()`
  - Catatan: `'unsafe-inline'` untuk script adalah kompromi MVP. CSP berbasis nonce masuk backlog.
- **Backend:** pastikan semua query memakai context timeout dan semua handler memakai batas body. Jalankan `EXPLAIN ANALYZE` untuk query utama (katalog, mulai attempt, submit, progres, list soal admin) pada data sintetis besar; tidak boleh ada *Seq Scan* di tabel besar untuk query yang sering dipakai.
- **Data beban:** `manage seed load` (khusus dev) membuat 5.000 soal, 500 siswa, dan 20.000 attempt. Skrip k6 `tests/load/practice.js` mensimulasikan alur siswa (katalog → mulai → jawab → submit), 50 VU selama 2 menit.
- **Uji regresi keamanan otomatis (Go):**
  - Matriks IDOR: setiap endpoint ber-ID dicoba dengan akun lain → 404/403.
  - Pemindaian respons semua endpoint GET siswa (kecuali `/review`): tidak memuat `is_correct`/`explanation`.
  - Log tidak memuat password, nilai cookie `msmp_session`, atau password sementara.
- `govulncheck ./...` dan `pnpm audit --prod`.
- **Aksesibilitas:** `@axe-core/playwright` pada halaman utama (landing, masuk, daftar, belajar, bab, player, hasil, progres, admin soal form).

**Ekspektasi hasil saat testing:**
- [ ] `curl -I` ke build produksi lokal menampilkan semua header di atas. Video facade tetap bisa diputar (manual), dan tidak ada pelanggaran CSP di konsol browser saat menjelajah halaman utama.
- [ ] k6: p95 < 300 ms untuk semua request dan error rate < 1% di mesin dev (hasil dicatat di PROGRESS).
- [ ] Tidak ada *Seq Scan* pada query utama di data sintetis (output EXPLAIN dilampirkan di PROGRESS).
- [ ] Test IDOR, kebocoran kunci, dan kebersihan log semuanya hijau.
- [ ] `govulncheck` tanpa kerentanan yang terpanggil. `pnpm audit --prod` tanpa high/critical (atau dicatat beserta mitigasinya di DECISIONS).
- [ ] axe: 0 pelanggaran *serious*/*critical* di halaman yang diuji.

**Artefak:** `next.config.ts`, `tests/load/*`, `internal/**/security_test.go`, `tests/e2e/a11y.spec.ts`, `cmd/manage/seed_load.go`

---

### [x] T-702 · Test · Suite E2E alur lengkap (regresi)

**Dependensi:** T-701  ·  **Asal:** tambahan

**Spesifikasi:**
- `make e2e-reset`: `TruncateAll` pada DB dev + `seed-dev` (khusus non-produksi).
- `tests/e2e/full-flow.spec.ts` (serial):
  1. Admin login → buat bab Kelas 7 (ringkasan LaTeX + link video) → buat 3 soal (Mudah/Sedang/HOTS, satu bergambar) → terbitkan semuanya → logout.
  2. Siswa daftar (kelas 7, dengan persetujuan) → buka bab → klik facade video (iframe muncul) → mulai latihan Bertahap → jawab 2 benar, 1 salah → kumpulkan → hasil skor **67** → tab "Salah" menampilkan pembahasan.
  3. `/progres` → bab ada di "Perlu diulang". Ulangi latihan dengan semua benar → skor 100 dan bab keluar dari "Perlu diulang".
  4. Admin menandai bab premium → siswa melihat kunci → admin mengaktifkan premium 1 bulan → siswa bisa berlatih lagi.
- Dijalankan di project `chromium-desktop` dan `mobile`.

**Ekspektasi hasil saat testing:**
- [ ] `make e2e-reset && make e2e` hijau **3 kali berturut-turut** (cek flakiness).
- [ ] Saat gagal, *trace* dan *screenshot* tersimpan di `playwright-report/`.
- [ ] Durasi suite lengkap < 10 menit di mesin dev.

**Artefak:** `tests/e2e/full-flow.spec.ts`, target `e2e-reset`

---

### [x] T-703 · Ops · Docker produksi, Caddy (HTTPS) & compose produksi

**Dependensi:** T-702  ·  **Asal:** diskusi ("Docker di VPS / Cloud PaaS")

**Spesifikasi:**
- `backend/Dockerfile`: multi-stage `golang:1.27` (`CGO_ENABLED=0 go build -trimpath -ldflags "-s -w"` untuk `api` dan `manage`) → image distroless static `:nonroot` (verifikasi tag terbaru), `EXPOSE 8080`, `USER nonroot`.
- `frontend/Dockerfile`: `node:<LTS>-alpine` → `pnpm install --frozen-lockfile` → `pnpm build` → runner yang berisi `.next/standalone`, `.next/static`, `public`, lalu `USER node` dan `CMD ["node","server.js"]`.
- `infra/docker-compose.prod.yml`:
  - Service: `caddy` (80/443, volume `caddy_data`/`caddy_config`), `frontend`, `backend`, `migrate` (one-off `manage migrate up`, dengan `backend` `depends_on: migrate: condition: service_completed_successfully`), `postgres` dan `seaweedfs` (**tanpa** port publik).
  - Semua service `restart: unless-stopped` dengan healthcheck.
  - Env dari `.env.production` (tidak di-commit; sediakan `.env.production.example`).
- `infra/caddy/Caddyfile`:

```caddyfile
{$APP_DOMAIN} {
    encode zstd gzip
    @upload path /api/v1/admin/media
    handle @upload {
        request_body { max_size 6MB }
        reverse_proxy backend:8080
    }
    handle /api/* {
        request_body { max_size 1MB }
        reverse_proxy backend:8080
    }
    handle {
        reverse_proxy frontend:3000
    }
    header -Server
}
```

- Konfigurasi produksi: `APP_ENV=production`, `COOKIE_SECURE=true`, `ALLOWED_ORIGINS=https://<domain>`, dan `TRUSTED_PROXIES=<subnet jaringan Docker>`.
- Identity SeaweedFS produksi dipersempit ke `Read:mathsmp-media`, `Write:mathsmp-media`, `List:mathsmp-media`. Bucket dibuat saat deploy lewat `weed shell` (`s3.bucket.create -name mathsmp-media`). `EnsureBucket` harus tetap jalan tanpa izin Admin (cukup cek keberadaan bucket, dengan error jelas jika tidak ada).
- `docs/DEPLOY.md`:
  - Spesifikasi VPS yang disarankan (2 vCPU, 4 GB RAM, 40 GB SSD), DNS A record, firewall (`ufw allow 22,80,443`).
  - Langkah deploy pertama, termasuk membuat 2 admin lewat `docker compose run --rm backend /manage admin create ...`.
  - Prosedur update (pull → build → migrate → `up -d`) dan rollback (tag image sebelumnya; hati-hati dengan `migrate down`).

**Ekspektasi hasil saat testing:**
- [x] `docker compose -f infra/docker-compose.prod.yml --env-file .env.production.example config` valid.
- [x] Simulasi lokal dengan `APP_DOMAIN=localhost` (TLS internal Caddy): `https://localhost` terbuka, login berhasil, cookie memiliki flag `Secure`, upload gambar berhasil, dan gambar tersaji.
- [x] `nc -z localhost 5432` dan `nc -z localhost 8333` gagal (DB dan storage tidak terekspos).
- [x] `docker inspect` menunjukkan backend dan frontend berjalan sebagai user non-root.
- [x] Ukuran image: backend < 40 MB, frontend < 250 MB (panduan).
- [x] Service `migrate` selesai dengan exit 0 sebelum backend start. Restart seluruh stack tidak menghilangkan data.
- [x] Upload 7 MB → ditolak di Caddy (413).

**Artefak:** `backend/Dockerfile`, `frontend/Dockerfile`, `infra/docker-compose.prod.yml`, `infra/caddy/Caddyfile`, `.env.production.example`, `docs/DEPLOY.md`

---

### [x] T-704 · Ops · Backup & restore (PostgreSQL + SeaweedFS)

**Dependensi:** T-703  ·  **Asal:** tambahan

**Spesifikasi:**
- `infra/scripts/backup.sh`:
  - `pg_dump -Fc` (via `docker compose exec`) ke `backups/db/mathsmp-YYYYmmdd-HHMM.dump`.
  - Sinkronisasi bucket SeaweedFS ke `backups/media/` dengan `rclone sync` (container rclone, remote S3 ke SeaweedFS internal).
  - Retensi: 7 harian + 4 mingguan.
  - Opsional: salinan *offsite* (rclone ke penyimpanan cloud lain, dikonfigurasi via env).
- `infra/scripts/restore.sh`: meminta konfirmasi eksplisit, me-restore DB (`pg_restore --clean --if-exists`) dan media ke stack yang ditunjuk.
- Contoh jadwal: systemd timer/cron pukul 02.00 WIB.
- `docs/BACKUP.md`: prosedur dan **latihan restore**.

**Ekspektasi hasil saat testing:**
- [x] `make backup` menghasilkan file dump yang tidak kosong dan folder media yang jumlah object-nya sama dengan isi bucket.
- [x] **Latihan restore:** stack baru (volume kosong) → restore → login siswa lama berhasil, gambar soal tampil, dan progres siswa utuh.
- [x] Skrip retensi menghapus backup yang melewati kebijakan (disimulasikan dengan `touch -d`).
- [x] `restore.sh` tanpa konfirmasi → batal tanpa perubahan.

**Artefak:** `infra/scripts/{backup,restore}.sh`, `docs/BACKUP.md`, target `backup`/`restore`

---

### [ ] T-705 · Ops · CI pipeline & dokumentasi akhir

**Dependensi:** T-704  ·  **Asal:** tambahan

**Spesifikasi:**
- `.github/workflows/ci.yml` (on push dan PR):
  - Job **backend**: service `postgres:18`, setup-go 1.27, `manage migrate up`, `sqlc generate && git diff --exit-code`, `golangci-lint`, `go test -p 1 -race ./...`, dan `govulncheck`.
  - Job **frontend**: Node LTS + pnpm, lalu `lint`, `typecheck`, `test`, dan `build`.
  - Job **e2e** (manual/nightly): compose up + migrate + seed + Playwright, dengan artefak report.
- **Test konsistensi dokumentasi API:** test Go yang membandingkan `router.Routes()` dengan tabel endpoint di `docs/api.md`. Setiap route harus terdokumentasi.
- `README.md` final: ringkasan, diagram arsitektur, quickstart (§6), akun dev, perintah Make, dan troubleshooting (path volume PG 18, port SeaweedFS, cookie `Secure` di HTTP, dsb.).
- `docs/ADMIN_GUIDE.md` (bahasa non-teknis untuk guru): menambah bab dan soal, menulis rumus (cheat sheet), mengunggah gambar, mengunggah video ke YouTube sebagai **Unlisted** dengan opsi penyematan diizinkan lalu menempel link, menerbitkan konten, membaca "soal tersulit", dan mengaktifkan premium.

**Ekspektasi hasil saat testing:**
- [ ] CI hijau pada clone bersih.
- [ ] Menambah route baru tanpa dokumentasi → test konsistensi gagal (dibuktikan lalu dikembalikan).
- [ ] Quickstart README dijalankan dari nol di mesin/kontainer bersih dan aplikasi berjalan (target ≤ 15 menit).
- [ ] Semua checklist di `docs/PLAN.md` tercentang dan `docs/PROGRESS.md` lengkap.

**Artefak:** `.github/workflows/ci.yml`, `README.md`, `docs/ADMIN_GUIDE.md`, test konsistensi route

---

## 10. Lampiran

### A. Ringkasan Skema Database (ERD teks)

```
grades (7,8,9) 1──* chapters (bab) 1──* subchapters     (relasi bab → subbab, Fase 8)
     │             subchapters 1──* questions 1──* question_options
     │                 │              │  └── *──1 media_assets (image_asset_id, nullable)
     │ (FK grade)      │              │
users 1──* sessions    │              │
  │                    │              │
  ├──* quiz_attempts *─┘              │
  │       1──* attempt_answers *──────┘ (question_id); selected_option_id → question_options
  ├──* user_subchapter_progress (PK user_id+subchapter_id) *──1 subchapters
  └──* premium_grants (Fase 6)
```

| Migrasi | Isi | Task |
|---|---|---|
| 000001_init | Fungsi `set_updated_at()` | T-005 |
| 000002_users_sessions | `users`, `sessions` | T-101 |
| 000003_grades_chapters | `grades`, FK `users.grade_level`, `chapters` | T-201 |
| 000004_media_questions | `media_assets`, `questions`, `question_options` | T-202 |
| 000005_practice | `quiz_attempts`, `attempt_answers`, `user_chapter_progress` | T-501 |
| 000006_premium | `chapters.is_premium`, `premium_grants` | T-603 |
| 000007_chapters_subchapters | `chapters` lama → `subchapters`, `chapters` baru (bab), `practice_time_limit_minutes`, `reveal_answers` | T-801 |

### B. Daftar Endpoint API

| Method | Path | Akses | Task |
|---|---|---|---|
| GET | `/healthz`, `/readyz` | publik | T-003 |
| POST | `/api/v1/auth/register` | publik | T-102 |
| POST | `/api/v1/auth/login` | publik | T-102 |
| POST | `/api/v1/auth/logout` | publik | T-102 |
| GET | `/api/v1/auth/me` | login | T-102 |
| GET | `/api/v1/admin/ping` | admin | T-102 |
| POST | `/api/v1/admin/media` | admin | T-204 |
| GET | `/api/v1/media/{id}` | publik | T-204 |
| GET/POST | `/api/v1/admin/chapters` | admin | T-205 |
| GET/PUT/DELETE | `/api/v1/admin/chapters/{id}` | admin | T-205 |
| PATCH | `/api/v1/admin/chapters/{id}/publish` | admin | T-205 |
| POST | `/api/v1/admin/chapters/{id}/restore` | admin | T-205 |
| PUT | `/api/v1/admin/chapters/reorder` | admin | T-205 |
| GET/POST | `/api/v1/admin/questions` | admin | T-206 |
| GET/PUT/DELETE | `/api/v1/admin/questions/{id}` | admin | T-206 |
| PATCH | `/api/v1/admin/questions/{id}/publish` | admin | T-206 |
| POST | `/api/v1/admin/questions/{id}/restore` | admin | T-206 |
| GET | `/api/v1/grades` | login | T-401 |
| GET | `/api/v1/grades/{gradeId}/chapters` | login | T-401 |
| GET | `/api/v1/chapters/{id}` | login | T-401 |
| POST | `/api/v1/attempts` | login | T-502 |
| GET | `/api/v1/attempts/{id}` | pemilik | T-502 |
| PUT | `/api/v1/attempts/{id}/answers/{questionId}` | pemilik | T-502 |
| GET | `/api/v1/me/attempts/active` | login | T-502 |
| POST | `/api/v1/attempts/{id}/submit` | pemilik | T-503 |
| GET | `/api/v1/attempts/{id}/review` | pemilik | T-504 |
| GET | `/api/v1/me/progress` | login | T-504 |
| GET | `/api/v1/me/attempts` | login | T-504 |
| GET | `/api/v1/admin/stats` | admin | T-601 |
| GET | `/api/v1/admin/students` | admin | T-601 |
| GET/PATCH | `/api/v1/admin/students/{id}` | admin | T-601 |
| POST | `/api/v1/admin/students/{id}/reset-password` | admin | T-601 |
| PATCH | `/api/v1/me` | login | T-601 |
| PUT | `/api/v1/me/password` | login | T-601 |
| POST | `/api/v1/admin/students/{id}/premium` | admin | T-603 |
| DELETE | `/api/v1/admin/students/{id}/premium/{grantId}` | admin | T-603 |
| GET/POST | `/api/v1/admin/subchapters` | admin | T-801 |
| GET/PUT/DELETE | `/api/v1/admin/subchapters/{id}` | admin | T-801 |
| PATCH | `/api/v1/admin/subchapters/{id}/publish` | admin | T-801 |
| POST | `/api/v1/admin/subchapters/{id}/restore` | admin | T-801 |
| PUT | `/api/v1/admin/subchapters/reorder` | admin | T-801 |
| GET | `/api/v1/subchapters/{id}` | login | T-801 |
| POST | `/api/v1/admin/students` | admin | T-803 |

### C. Backlog Pasca-MVP

| Prioritas | Item | Catatan |
|---|---|---|
| Tinggi | Payment gateway (Midtrans/Xendit: QRIS, VA, e-wallet) + paket langganan otomatis | Menggantikan aktivasi premium manual (T-603) |
| Tinggi | Laporan/dasbor orang tua | Orang tua adalah pembayar (diskusi) |
| Tinggi | Email: verifikasi akun & lupa password | Menggantikan reset oleh admin |
| Sedang | Tryout/simulasi ujian (PTS/PAS) berbasis waktu | Disebut sebagai paket menjelang ujian di diskusi |
| Sedang | Tipe soal isian singkat & benar/salah; acak urutan opsi | |
| Sedang | Gamifikasi: XP, badge, streak harian, leaderboard | Diskusi item 4 |
| Sedang | Analitik soal lanjutan (indeks kesukaran & daya beda) | Lanjutan dari "soal tersulit" |
| Sedang | Duplikasi soal (membuat variasi cepat) | |
| Rendah | Login Google, PWA/offline, catatan bertimestamp | |
| Rendah | CSP berbasis nonce, pembersihan media yatim (orphan), *strip* EXIF untuk WEBP | Hardening lanjutan |
| Rendah | Generate klien TypeScript dari OpenAPI | Menggantikan tipe manual |

### D. Pemetaan Item Diskusi → Task

| Item diskusi | Nama | Task |
|---|---|---|
| #1 | Tabel `users` | T-101 |
| #2 | Autentikasi & Role Middleware | T-102, T-103 |
| #3 | Halaman Login & Registrasi Siswa | T-105 |
| #4 | Login Admin, Route Guard & Navigasi Akun | T-106 |
| #5 | Tabel `grades` & `chapters` | T-201 |
| #6 | Tabel `questions`, `question_options`, `media_assets` | T-202 |
| #7 | Unggah Gambar ke SeaweedFS | T-204 |
| #8 | CRUD Konten & Normalisasi YouTube ID | T-203, T-205, T-206 |
| #9 | Renderer KaTeX & Gambar | T-301 (+ T-302) |
| #10 | Form Input/Edit Bab, Soal & Video (Admin) | T-303, T-304 |
| #11 | Live Preview Soal & Rumus | T-305 |
| #12 | Endpoint Katalog Kelas, Bab & Materi | T-401 |
| #13 | Pemilihan Kelas & Bab | T-402 |
| #14 | Ringkasan Konsep & Video Embed | T-403 |
| #15 | Tabel `quiz_attempts` & `attempt_answers` | T-501 |
| #16 | Endpoint Sesi Latihan & Penilaian Otomatis | T-502, T-503 |
| #17 | Player Latihan Soal Interaktif | T-505 |
| #18 | Endpoint Pembahasan & Rekap Progres | T-503 (pembaruan progres), T-504 |
| #19 | Pembahasan Instan & Video Pembahasan | T-506 |
| #20 | Tabel `user_chapter_progress` | **T-501** (dipindah lebih awal) |
| #21 | Dasbor Progres & Akurasi per Bab | T-507 |
| #22 | Logging, Validasi Input & Error Handling | **T-004** (dipindah ke fondasi) + T-701 |

### E. Hal yang Perlu Diverifikasi oleh Pemilik Proyek

1. **Versi pustaka:** dokumen ini menargetkan Next.js 16, Go 1.27, PostgreSQL 18, dan SeaweedFS 4.x per Desember 2026. Agent wajib mencatat versi yang benar-benar terpasang. Jika ada API yang berubah, ikuti dokumentasi resmi versi tersebut dan catat di DECISIONS.
2. **Aspek hukum data anak:** checkbox persetujuan orang tua/wali dan halaman privasi di T-105 adalah langkah minimum. Isi kebijakan privasi dan mekanisme persetujuan sebaiknya ditinjau oleh pihak yang memahami UU PDP.
3. **Video YouTube:** pastikan setiap video berstatus *Unlisted* dengan opsi penyematan diizinkan. Video Unlisted tetap bisa dibuka siapa pun yang punya tautannya.
4. **Harga dan cara bayar premium:** belum ditentukan di diskusi. Halaman `/premium` memakai tombol kontak admin sampai payment gateway tersedia.
5. **Konten seed** hanyalah contoh. Seluruh bank soal produksi harus disusun dan divalidasi oleh guru.
