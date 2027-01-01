# Catatan Keputusan (ADR singkat)

Setiap penyimpangan dari `docs/PLAN.md` atau keputusan teknis penting dicatat di sini.
Format: **Konteks → Keputusan → Konsekuensi**.

## Versi terpasang (setup awal, 13 Desember 2026)

| Komponen | Versi | Sumber |
|---|---|---|
| Go (target) | 1.27.5 (`go 1.27.5` di go.mod) | `backend/go.mod` |
| gin | v1.12.0 | `backend/go.mod` |
| pgx | v5.13.0 | `backend/go.mod` |
| minio-go | v7.4.1 | `backend/go.mod` |
| go-playground/validator | v10.30.1 | `backend/go.mod` |
| google/uuid | v1.6.0 | `backend/go.mod` |
| sqlc (CLI) | v1.31.1 | kode di `internal/db/sqlcdb` di-generate dengan versi ini |
| Next.js | 16.5.1 | `frontend/package.json` |
| React | 19.3.1 | `frontend/package.json` |
| Tailwind CSS | 4.3.3 | `frontend/package.json` |
| Vitest / Playwright | 5.1.2 / 1.66.0 | `frontend/package.json` |
| PostgreSQL (image) | `postgres:18.7-alpine` | `infra/docker-compose.yml` |
| SeaweedFS (image) | `chrislusf/seaweedfs:4.57` | `infra/docker-compose.yml` |
| Node.js (image) | `node:24-alpine` | `frontend/Dockerfile` |

> Dependensi tidak langsung Go (go.sum) dibuat oleh `make setup` di mesin pengembang.

---

## ADR-001 — Runner migrasi internal, bukan library golang-migrate

- **Konteks:** PLAN T-005 menetapkan golang-migrate (library + driver pgx v5). Modul
  `golang-migrate/v4` mendaftarkan dependensi semua driver database di `go.mod`-nya sehingga graf
  modul menjadi sangat besar, padahal kita hanya butuh PostgreSQL dan migrasi berbasis file SQL.
- **Keputusan:** Membuat runner kecil `backend/internal/migrate` (±250 baris) dengan:
  format file **sama** (`NNNNNN_nama.up.sql/.down.sql`), tabel status **sama**
  (`schema_migrations(version bigint, dirty boolean)`), perintah `up/down N/status/force/new` lewat
  `manage migrate`, advisory lock, dan setiap migrasi berjalan dalam satu transaksi bersama
  pembaruan status.
- **Konsekuensi:** Bisa pindah ke golang-migrate kapan saja tanpa migrasi data. Perintah yang tidak
  boleh berada di dalam transaksi (mis. `CREATE INDEX CONCURRENTLY`) tidak didukung — jika kelak
  dibutuhkan, jalankan manual atau pindah ke golang-migrate. Runner diuji (up/down/force, rollback
  saat gagal, penolakan versi DB tak dikenal).

## ADR-002 — Font dari paket npm (`@fontsource-variable/plus-jakarta-sans`)

- **Konteks:** PLAN T-006 menyebut `next/font/google`, yang mengunduh font dari Google Fonts saat
  `next build`. Build di CI/Docker/jaringan terbatas bisa gagal karenanya.
- **Keputusan:** Font Plus Jakarta Sans di-bundle dari paket npm dan diimpor di `src/app/layout.tsx`.
- **Konsekuensi:** Build tidak butuh akses ke Google Fonts; tampilan sama.

## ADR-003 — Cache Components Next.js 16.5 tetap aktif

- **Konteks:** `create-next-app` Next.js 16.5.1 mengaktifkan `cacheComponents` dan
  `partialPrefetching` secara default.
- **Keputusan:** Dipertahankan (arah resmi Next.js; akan menjadi default di major berikutnya).
- **Konsekuensi:** Komponen yang membaca `cookies()`, `headers()`, atau data per-request **wajib**
  berada di dalam `<Suspense>` (jika tidak, build gagal). Relevan untuk T-106 (route guard &
  `getCurrentUser`). Panduan: `frontend/node_modules/next/dist/docs/app/guides/authentication-with-cache-components.md`.
  Route guard tetap memakai `src/proxy.ts` (pengganti `middleware.ts` di Next.js 16).

## ADR-004 — Middleware `DrainBody` di backend

- **Konteks:** Saat diuji lewat rewrite Next.js, upload 4 MB ke endpoint yang menolak lebih awal
  (mis. 404/403) menghasilkan **500** di browser: Go menutup koneksi sebelum body selesai dibaca,
  proxy Next.js gagal menulis (EPIPE).
- **Keputusan:** Middleware `httpx.DrainBody` membuang sisa body (maks `MAX_UPLOAD_BYTES` + 1 MiB)
  setelah handler selesai.
- **Konsekuensi:** Status error asli (401/403/404/413) sampai ke klien. Diverifikasi: upload
  0,1/4/5,9 MB lewat proxy → status yang benar.

## ADR-005 — Profile Docker Compose `app` dan Dockerfile disediakan sejak Fase 0

- **Konteks:** PLAN menjadwalkan Dockerfile di T-703. Pengguna membutuhkan cara menjalankan seluruh
  stack tanpa memasang Go/Node.
- **Keputusan:** `infra/docker-compose.yml` punya profile `app` (migrate, backend, frontend) dengan
  Dockerfile multi-stage (backend: distroless nonroot; frontend: Next.js standalone, user `node`).
  Mode default (`make infra-up`) tetap hanya PostgreSQL + SeaweedFS.
- **Konsekuensi:** T-703 tinggal menambahkan Caddy, compose produksi, dan pengetatan kredensial.
  Healthcheck backend memakai `manage healthcheck` karena image distroless tidak punya curl/wget.

## ADR-006 — Halaman awal menampilkan status sistem

- **Konteks:** Butuh cara cepat memastikan seluruh stack terhubung.
- **Keputusan:** Halaman `/` sementara menampilkan hasil `GET /readyz` (di dalam `<Suspense>`).
- **Konsekuensi:** Diganti landing page sebenarnya di T-104.

## ADR-008 — Detail media & bab (T-204, T-205)

- **Konteks:** PLAN tidak mengatur beberapa kasus tepi.
- **Keputusan:** (1) `golang.org/x/image` v0.49.0 ditambahkan untuk membaca WEBP (disebut T-204).
  (2) `GET /media/{id}` didaftarkan di luar grup `/api/v1` agar respons publik tidak membawa `Set-Cookie`.
  (3) Batas unggah dipangkas ke 5 MiB walau `MAX_UPLOAD_BYTES` lebih besar (check constraint DB), berlaku
  juga untuk hasil re-encode. (4) Tulis bab diserialkan dengan advisory lock agar `sort_order` tidak
  balapan. (5) Bab terbit tidak boleh diubah hingga melanggar syarat terbit.
- **Konsekuensi:** WEBP disimpan beserta metadatanya; orientasi EXIF JPEG tidak diterapkan.

## ADR-009 - Panel admin (T-301 s.d. T-305)

- **Konteks:** Panel admin sangat interaktif (filter, urutan, pratinjau).
- **Keputusan:** (1) Data panel admin diambil di Client Component lewat `apiFetch`, menyimpang dari PLAN 4.7 (fetch awal di Server Component); gerbang peran tetap di layout server. (2) `katex` dipin 0.16 sesuai PLAN 3. (3) Playwright `workers: 1` karena semua spec berbagi satu database. (4) `src/app/page.tsx` dihapus agar landing page tampil (lanjutan ADR-006).
- **Konsekuensi:** Halaman admin menampilkan spinner saat memuat.


## ADR-010 - T-403 dikerjakan sebelum T-302 selesai

- **Konteks:** PLAN 7.1 melarang mulai sebelum dependensi selesai; T-302 menunggu cek manual pemutaran video.
- **Keputusan:** Atas persetujuan pemilik, cek tersebut ditunda dan T-403 dikerjakan.
- **Konsekuensi:** T-302 tetap belum dicentang sampai pemutaran video asli diverifikasi.

## ADR-011 - Penyimpangan Fase 5

- **Konteks:** T-504 menyebut `internal/progress/*`; T-505 menyebut `router.push`.
- **Keputusan:** (1) Handler progres berada di `internal/practice`. (2) Perpindahan ke player/hasil memakai muat penuh (`window.location`) agar tidak ada state router yang basi.
- **Konsekuensi:** Perpindahan halaman sedikit lebih lambat.

## ADR-012 - Seq Scan pada katalog dan daftar soal admin diterima

- **Konteks:** T-701 melarang Seq Scan di tabel besar untuk query yang sering dipakai.
- **Keputusan:** Tidak menambah index. Kedua query membaca sebagian besar `questions` (satu kelas, atau semua soal untuk total halaman), sehingga planner memilih Seq Scan.
- **Konsekuensi:** 1-10 ms pada 5.000 soal. Tinjau ulang bila soal mencapai ratusan ribu.
## ADR-013 - IP klien lewat proxy Next.js bisa dipalsukan

- **Konteks:** Proxy `/api/v1` Next.js meneruskan `X-Forwarded-For` dari klien. Backend memercayai proxy ini, sehingga rate limit per IP bisa dilewati jika port frontend diakses langsung (diuji lewat IP LAN).
- **Keputusan:** Produksi wajib merutekan `/api/*` dari Caddy langsung ke backend (PLAN T-703) dan tidak membuka port frontend/backend ke publik.
- **Konsekuensi:** Uji pemalsuan header ini lagi di T-703. Batas login gagal per email tetap berlaku.

## ADR-014 - Penyimpangan Fase 7 (ops)
- **Keputusan:** (1) Tidak ada `infra/seaweedfs/s3.json.tmpl`; `render-s3-config.sh` memakai heredoc. (2) Image backend 56,8 MB (panduan < 40 MB) karena memuat dua binary, `api` dan `manage` (migrasi, admin, healthcheck). Diterima.

## ADR-015 - Palet biru-emas bernuansa SBM

- **Konteks:** `docs/perintah-revamp-ui-nuansa-sbm.md` meminta revamp visual.
- **Keputusan:** Token baru di `globals.css` (primary biru, `brand-navy`, `gold`, `surface`). Emas hanya dekoratif; cincin fokus memakai `gold-700`. `marker`/`paper` lama: `marker` dipetakan ke emas, `paper` dihapus. Footer tiga kolom memakai teks yang sudah ada.
- **Konsekuensi:** Tanpa dependency atau aset baru; teks UI, route, dan logika tidak berubah.

## ADR-016 - Bab/Subbab lewat rename tabel

- **Keputusan:** Tabel `chapters` lama menjadi `subchapters`; tabel `chapters` baru menjadi induk (migrasi 000007).
- **Konsekuensi:** ID konten lama tetap sebagai ID subbab; tautan lama `/belajar/bab/{id}` dialihkan.

## ADR-017 - Kelas subbab diturunkan dari bab

- **Keputusan:** `subchapters.grade_id` dihapus setelah backfill; kelas dibaca lewat JOIN `chapters`.
- **Konsekuensi:** Tidak ada data kelas ganda.

## ADR-018 - Pengaturan latihan milik subbab

- **Keputusan:** Batas waktu (0-180 menit, 0 = tanpa batas) dan `reveal_answers` disimpan per subbab; mode default Bertahap.
- **Konsekuensi:** Siswa tidak lagi memilih mode atau timer di UI.

## ADR-019 - Tampilkan kunci berarti sekali kerja

- **Keputusan:** Bila `reveal_answers`, server menolak percobaan ulang. Bila tidak, kunci dan pembahasan tidak dikirim.
- **Konsekuensi:** Ditegakkan di server, dengan advisory lock per (siswa, subbab).

## ADR-020 - Admin membuat akun siswa

- **Keputusan:** `POST /admin/students`; persetujuan wali wajib; kata sandi sementara ditampilkan sekali, `no-store`.
- **Konsekuensi:** Tidak ada sesi dibuat untuk siswa.

## ADR-021 - Penyimpangan Fase 8 (UI)

- **Keputusan:** (1) `ChapterRow` dipakai bersama untuk bab dan subbab. (2) Daftar bab dan subbab siswa dirender langsung di halaman, tanpa `catalog/SubchapterList`. (3) E2E dijalankan pada database `mathsmp_e2e_*` baru per run, bukan `e2e-reset` pada DB dev.
- **Konsekuensi:** Lebih sedikit file; data dev tidak dihapus.

## ADR-022 - Advisory katex GHSA-238p-pmpm-9mq7 ditunda

- **Konteks:** `pnpm audit --prod` melaporkan 1 temuan *low* (CVE-2026-103923). Eksploitasi butuh prototype pollution dari kode lain; KaTeX tidak menyebabkannya. Patch hanya ada di `0.18.2`, di luar rentang `^0.16.47` yang dipakai.
- **Keputusan:** Tidak menaikkan versi di Fase 8.
- **Konsekuensi:** `pnpm audit --prod` tetap menampilkan temuan ini. Naikkan `katex` bersama pemeriksaan `rehype-katex` dan tampilan rumus di task terpisah.
