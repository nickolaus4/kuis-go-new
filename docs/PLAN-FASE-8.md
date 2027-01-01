# Rencana Implementasi Fase 8 — Bab berisi Subbab, Pengaturan Latihan, Sidebar Siswa, Tambah Siswa

> **Dokumen kerja untuk AI agent.** Lanjutan `docs/PLAN.md` (Fase 0–7). Disusun dari pembacaan kode
> `nickolaus4/kuis-go-new` commit `ca938cf` (1 Januari 2027) dan 9 kebutuhan baru dari pemilik.
>
> Versi 1.0 · 1 Januari 2027 · Simpan di `docs/PLAN-FASE-8.md`.
>
> `docs/PLAN.md` §4 (keputusan teknis) dan §7 (aturan kerja & DoD) **tetap mengikat**, kecuali bagian yang
> diganti secara eksplisit oleh §3 dokumen ini. Setiap penggantian dicatat sebagai ADR di `docs/DECISIONS.md`.

---

## Daftar Isi

1. [Kebutuhan & Pemetaan](#1-kebutuhan--pemetaan)
2. [Keputusan yang Diambil (mohon dikonfirmasi)](#2-keputusan-yang-diambil-mohon-dikonfirmasi)
3. [Model Konsep Baru & Keputusan Teknis (Mengikat)](#3-model-konsep-baru--keputusan-teknis-mengikat)
4. [Alur & Navigasi](#4-alur--navigasi)
5. [Aturan Kerja Fase 8](#5-aturan-kerja-fase-8)
6. [Peta Task & Checklist](#6-peta-task--checklist)
7. [Detail Task](#7-detail-task)
8. [Lampiran](#8-lampiran)

---

## 1. Kebutuhan & Pemetaan

| # | Kebutuhan pemilik | Solusi ringkas | Task |
|---|---|---|---|
| 1 | Satu **bab** berisi beberapa **subbab**. Siswa bisa maju/mundur antar-subbab di dalam satu bab; saat bab selesai kembali ke `/belajar/kelas/<kelas>`. Form "Tambah Bab" yang sekarang dijadikan form **subbab**. Di bawah tombol "Simpan" / "Simpan & terbitkan" ada **tabel soal** yang terhubung ke subbab. | Tabel `chapters` lama (berisi ringkasan, video, soal) diganti nama menjadi `subchapters`. Dibuat tabel `chapters` baru sebagai induk. Halaman subbab memakai navigasi sebelumnya/berikutnya dalam bab dan tombol "Selesai bab". Form subbab memuat tabel soal dan tombol "Tambah soal" yang kembali ke subbab. | T-801, T-805, T-806, T-807 |
| 2 | Guru/admin mengatur lama latihan per subbab. Nilai **0 = tanpa waktu**. | Kolom `subchapters.practice_time_limit_minutes` (0–180). Batas waktu attempt diambil dari subbab, tidak lagi dari pilihan siswa. | T-801, T-802, T-806, T-808 |
| 3 | Latihan otomatis memakai mode **Bertahap**. | API memakai `MIXED` sebagai default. UI tidak lagi menampilkan pilihan mode. | T-802, T-808 |
| 4 | **Sidebar siswa** berisi Belajar (dasbor), Progres, Akun. | `StudentShell` diubah menjadi sidebar di desktop dan laci (drawer) di HP. | T-804 |
| 5 | Tombol **kembali** di halaman pemilihan bab. | Komponen `BackLink` di `/belajar/kelas/[grade]` yang menuju `/belajar`. | T-804 |
| 6 | Tombol **kembali** saat melihat bab dan subbab. | Halaman bab kembali ke daftar bab, halaman subbab kembali ke bab. | T-807 |
| 7 | Opsi **tampilkan jawaban benar**. Jika tidak ditampilkan: siswa hanya melihat jumlah benar & salah dan **boleh mengulang**. Jika ditampilkan: seperti sekarang (kunci + pembahasan) dan **tidak bisa diulang**. | Kolom `subchapters.reveal_answers`. Endpoint review menyembunyikan butir soal bila `false`. Aturan "sekali kerja" ditegakkan di server saat `true`. | T-801, T-802, T-806, T-808 |
| 8 | **Urutan subbab** di dalam bab bisa diatur guru. | `subchapters.sort_order` per bab + `PUT /admin/subchapters/reorder` + tombol ▲/▼ di halaman bab (admin). | T-801, T-805 |
| 9 | Guru/admin bisa **menambahkan siswa baru**. | `POST /admin/students` + halaman `/admin/siswa/baru` (kata sandi sementara ditampilkan sekali). | T-803, T-809 |

---

## 2. Keputusan yang Diambil (mohon dikonfirmasi)

Keputusan berikut tidak disebut di kebutuhan. Rencana ini memakai nilai default di kolom kedua. Semuanya murah
diubah **sebelum T-801 dimulai**. Setelah itu, perubahan berarti mengubah test dan data seed.

| # | Keputusan | Default di rencana ini | Alternatif | Dampak bila diganti |
|---|---|---|---|---|
| K1 | Nilai awal "Tampilkan kunci jawaban" untuk subbab **baru dan semua subbab hasil migrasi** | **Ya** (`reveal_answers = TRUE`), paling dekat dengan perilaku sekarang ("seperti saat ini") | Tidak (`FALSE`) | Dengan default **Ya**, siswa yang sudah pernah mengerjakan suatu subbab tidak bisa mengulang lagi setelah migrasi. Dengan **Tidak**, pembahasan yang sudah ditulis guru tersembunyi sampai guru mengaktifkannya. Cukup ganti `DEFAULT` di migrasi dan seed. |
| K2 | Jumlah soal per latihan | Tetap dipilih siswa (5/10/15/20, dibatasi jumlah soal tersedia). Waktu dari guru berlaku sebagai **total** berapa pun jumlah soalnya. | Latihan selalu memakai semua soal terbit di subbab (maks 50) | Menambah kolom pengaturan dan menghapus pemilih jumlah soal. |
| K3 | Arti "bab selesai" | Siswa menekan **"Selesai bab"** di subbab terakhir, lalu diarahkan ke `/belajar/kelas/{kelas bab tersebut}`. Tidak ada status "bab tuntas" di database. | Bab dianggap selesai setelah semua subbab dikerjakan latihannya | Perlu tabel/status penyelesaian dan logika tambahan. |
| K4 | Nasib data lama | Setiap bab lama menjadi **1 bab baru berjudul sama yang berisi 1 subbab** (isinya bab lama). Guru mengelompokkan ulang secara manual (memindahkan subbab antar-bab lewat form subbab), lalu mengarsipkan bab yang kosong. | Pengelompokan otomatis (tidak mungkin tanpa aturan judul) | — |
| K5 | Letak status premium | Tetap **per subbab** (perilaku sekarang). Kartu bab menampilkan jumlah subbab yang terkunci. | Premium per bab | Memindahkan kolom `is_premium` ke `chapters`. |
| K6 | "Guru" | Sama dengan akun **ADMIN** (PLAN §1: dua admin dengan hak sama). Tidak ada peran baru. | Peran `TEACHER` terpisah | Perubahan auth & otorisasi yang besar. Masuk backlog. |
| K7 | "Kelas yang dia punya saat ini" (tujuan setelah bab selesai) | Kelas **dari bab yang sedang dibuka**. Nilainya sama dengan kelas siswa saat ia belajar di kelasnya sendiri, dan tetap benar saat ia membuka kelas lain. | Selalu `users.grade_level` | Satu baris di halaman subbab. |

---

## 3. Model Konsep Baru & Keputusan Teknis (Mengikat)

### 3.1 Istilah

| UI (Bahasa Indonesia) | Kode / DB | Isi |
|---|---|---|
| Kelas | `grades` (7, 8, 9) | tidak berubah |
| **Bab** | `chapters` — **tabel BARU** | judul, deskripsi singkat (opsional), urutan di kelas, status terbit/arsip |
| **Subbab** | `subchapters` — tabel `chapters` **lama** yang di-*rename* | ringkasan konsep, video, premium, soal, **pengaturan latihan**, urutan di bab |
| Soal | `questions.subchapter_id` | tidak berubah selain nama kolom |
| Attempt latihan | `quiz_attempts.subchapter_id` | tidak berubah selain nama kolom |
| Progres | `user_subchapter_progress` | tabel `user_chapter_progress` yang di-*rename* |
| Guru | akun `ADMIN` | lihat K6 |

```
grades 1──* chapters (BAB, baru) 1──* subchapters (SUBBAB, dulu "chapters") 1──* questions 1──* question_options
                                          │  practice_time_limit_minutes, reveal_answers, is_premium
                                          ├──* quiz_attempts (subchapter_id) 1──* attempt_answers
                                          └──* user_subchapter_progress (user_id + subchapter_id)
```

### 3.2 Keputusan teknis (tulis sebagai ADR-016 s.d. ADR-020 di `docs/DECISIONS.md`)

**ADR-016 — Bab/Subbab lewat *rename* tabel, bukan tabel induk dengan nama lain.**
- *Konteks:* Di kode, `chapter` dipakai ratusan kali untuk unit konten yang sekarang disebut "subbab". Alternatif
  termurah adalah membiarkan `chapters` = subbab dan membuat induk dengan nama lain (misalnya `units`). Akibatnya
  kode berkata *chapter* saat UI berkata *Subbab* secara permanen, padahal kekeliruan konsep inilah yang ingin
  diperbaiki. Risiko tertukar antara id bab dan id subbab juga tinggi.
- *Keputusan:* Migrasi `000007` mengganti nama `chapters` → `subchapters` (beserta kolom FK dan tabel progres),
  lalu membuat `chapters` baru sebagai bab. *Rename* di PostgreSQL hanya mengubah metadata: data, FK, dan index ikut.
  sqlc menulis daftar kolom secara eksplisit (tanpa `SELECT *` saat runtime), sehingga urutan kolom fisik tidak
  berpengaruh.
- *Konsekuensi:* Kontrak API internal berubah secara *breaking* (`chapter_id` → `subchapter_id` pada soal,
  latihan, dan progres). Frontend dan backend berada di repo yang sama dan di-deploy bersamaan, jadi ini dapat
  diterima. Migrasi `down` menghilangkan pengelompokan bab (lihat Lampiran E).

**ADR-017 — Kelas subbab diturunkan dari bab.** Kolom `subchapters.grade_id` dihapus setelah *backfill*, dan
kelas selalu dibaca lewat `chapters.grade_id`. Dengan begitu tidak ada data ganda yang bisa tidak sinkron. Bila
sebuah bab pindah kelas, semua subbabnya ikut pindah.

**ADR-018 — Pengaturan latihan milik subbab.**
- `practice_time_limit_minutes` (0–180, 0 = tanpa waktu) adalah **total** waktu sebuah attempt. Nilainya dibekukan
  ke `quiz_attempts.time_limit_seconds`/`expires_at` saat attempt dimulai, sehingga mengubah pengaturan tidak
  memengaruhi attempt yang sedang berjalan.
- Field `timed` pada `POST /attempts` **dihapus**, karena siswa tidak lagi menentukan timer.
- `difficulty_mode` menjadi opsional dengan default `MIXED` ("Bertahap"). Nilai lain tetap diterima API (untuk
  admin/test), tetapi UI tidak menampilkan pilihan mode.
- Ini menggantikan aturan PLAN §4.6 "Timer: 90 detik × jumlah soal".

**ADR-019 — Aturan "tampilkan kunci" dan larangan mengulang.**
- Pengaturan dibaca dari **nilai subbab saat ini**, bukan salinan saat attempt dimulai. Jadi jika guru mengubah
  dari "sembunyikan" ke "tampilkan", pembahasan attempt lama ikut terbuka, dan siswa yang sudah pernah
  mengerjakan tidak bisa memulai lagi. Perubahan sebaliknya juga berlaku.
- `reveal_answers = TRUE`: bagi siswa (ADMIN dikecualikan, sama seperti premium), subbab hanya bisa dikerjakan
  **sekali**. Server menolak attempt baru bila sudah ada attempt `SUBMITTED` (`409 RETRY_NOT_ALLOWED`) atau masih
  ada attempt berjalan (`409 ATTEMPT_IN_PROGRESS`). Attempt berjalan yang sudah kedaluwarsa (melewati
  `expires_at` + 10 detik) **difinalisasi otomatis** saat siswa mencoba memulai lagi. Pemeriksaan dan pembuatan
  attempt dikunci *advisory lock* per (siswa, subbab), sehingga permintaan paralel tidak bisa membuat dua attempt.
- Celah yang ditutup: siswa membuka dua attempt, mengumpulkan satu untuk melihat kunci, lalu mengerjakan yang lain.
  Karena itu, saat submit di mode `TRUE`, attempt lain milik siswa yang sama di subbab yang sama yang masih
  `IN_PROGRESS` **ikut difinalisasi** dalam transaksi yang sama.
- `reveal_answers = FALSE`: attempt boleh berulang tanpa batas (perilaku sekarang). `GET /attempts/{id}/review`
  hanya mengembalikan ringkasan (`score`, `correct_count`, `wrong_count`, `unanswered_count`) dengan `items: []`,
  tanpa opsi, kunci, atau pembahasan.

**ADR-020 — Admin membuat akun siswa.** Akun dibuat lewat `POST /admin/students`. Admin **wajib** mencentang
bahwa persetujuan orang tua/wali sudah diperoleh (UU PDP Pasal 25, sama dengan registrasi), dan waktu centangnya
disimpan di `guardian_consent_at`. Kata sandi boleh diisi admin. Jika kosong, server membuat kata sandi sementara
12 karakter (alfabet dan pembangkit yang sama dengan reset password) dan mengembalikannya **sekali** dengan
`Cache-Control: no-store`. Kata sandi ini tidak pernah dicatat di log. Kewajiban mengganti kata sandi saat login
pertama belum ada (backlog).

### 3.3 Aturan bisnis baru (melengkapi PLAN §4.6)

| Aturan | Nilai |
|---|---|
| Visibilitas bab (siswa) | `chapters.is_published AND archived_at IS NULL` **dan** punya ≥ 1 subbab yang tampil |
| Visibilitas subbab (siswa) | `subchapters.is_published AND archived_at IS NULL` **dan** babnya tampil (terbit & tidak diarsipkan) |
| Syarat terbit bab | Judul 3–150 karakter |
| Syarat terbit subbab | Judul 3–150, ringkasan ≥ 20 karakter (sama dengan syarat bab lama), dan babnya tidak diarsipkan |
| Deskripsi bab | Markdown + LaTeX (PLAN §4.5), opsional, ≤ 5000 karakter |
| Urutan | Bab per kelas (`chapters.sort_order`). Subbab per bab (`subchapters.sort_order`). Bab/subbab baru, dipulihkan, atau dipindahkan masuk ke **urutan akhir**. |
| Reorder | Harus berisi **tepat** semua item aktif di kelas/bab tersebut, jika tidak `422`. Dikerjakan dalam satu transaksi. |
| Arsip bab | Subbab di dalamnya tetap ada tetapi tidak tampil ke siswa. Bab yang dipulihkan menjadi draf di urutan akhir. |
| Subbab di bab terarsip | Membuat/memindahkan subbab ke bab terarsip → `422` field `chapter_id` |
| Waktu latihan | `practice_time_limit_minutes` 0–180, default 0. `> 0` → `time_limit_seconds = menit × 60`. |
| Mode latihan | Default `MIXED`: acak N soal lalu diurutkan Mudah → Sedang → HOTS (PLAN §4.6, tidak berubah) |
| Kunci ditampilkan | Default `TRUE` (K1). Aturan lengkap di ADR-019. |
| Navigasi siswa | Subbab sebelumnya/berikutnya **hanya di dalam bab yang sama**. Subbab terakhir → tombol "Selesai bab" → `/belajar/kelas/{grade_id bab}`. |
| Kunci tulis konten | Advisory lock `mathsmp.chapters` (yang sudah ada) dipakai untuk semua penulisan bab, subbab, dan soal |

### 3.4 Kode error baru (tambahkan ke PLAN §4.4 dan `docs/api.md`)

| Kode | HTTP | Kapan | Pesan (UI) |
|---|---|---|---|
| `RETRY_NOT_ALLOWED` | 409 | Subbab bermode "kunci ditampilkan" dan siswa sudah pernah mengumpulkan | "Latihan subbab ini hanya bisa dikerjakan sekali." |
| `ATTEMPT_IN_PROGRESS` | 409 | Subbab bermode "kunci ditampilkan" dan masih ada attempt berjalan | "Kamu masih punya latihan yang belum dikumpulkan." |

---

## 4. Alur & Navigasi

### 4.1 Siswa

```
Sidebar: [Belajar] [Progres] [Akun] [Keluar]

/belajar ─────────► /belajar/kelas/7 ─────────► /belajar/bab/{babId} ─────────► /belajar/subbab/{subbabId}
(dasbor kelas)      (daftar bab)                (daftar subbab berurut)         (ringkasan, video, latihan)
                    ← Kembali ke daftar kelas   ← Kembali ke daftar bab          ← Kembali ke bab

Di halaman subbab:  [← {subbab sebelumnya}]   Subbab 2 dari 3   [{subbab berikutnya} →]
                    Subbab terakhir:                             [Selesai bab ✓] → /belajar/kelas/{kelas bab}

Latihan: /belajar/subbab/{id} → /latihan/{attemptId} → /latihan/{attemptId}/hasil → [Kembali ke subbab]
```

| Halaman | Tombol kembali | Tujuan |
|---|---|---|
| `/belajar/kelas/[grade]` | "Kembali ke daftar kelas" | `/belajar` |
| `/belajar/bab/[chapterId]` | "Kembali ke daftar bab" | `/belajar/kelas/{grade_id}` |
| `/belajar/subbab/[subchapterId]` | "Kembali ke bab {judul bab}" | `/belajar/bab/{chapter_id}` |
| `/latihan/[attemptId]/hasil` | "Kembali ke subbab" (dulu "Kembali ke bab") | `/belajar/subbab/{subchapter_id}` |

### 4.2 Admin / guru

```
/admin/bab?kelas=7 ─► /admin/bab/{babId} ─────────────────► /admin/subbab/{subbabId} ───────────────► /admin/soal/baru?subbab={id}&kembali=/admin/subbab/{id}
(daftar bab,          (form bab + DAFTAR SUBBAB berurut,     (form subbab + PENGATURAN LATIHAN          (form soal; setelah simpan kembali
 ▲/▼ urutan bab)      ▲/▼ urutan subbab, "Tambah Subbab")     + TABEL SOAL di bawah tombol simpan)       ke form subbab)

/admin/siswa ─► /admin/siswa/baru ─► modal kata sandi sementara (sekali) ─► /admin/siswa/{id}
```

---

## 5. Aturan Kerja Fase 8

1. **Branch:** kerjakan di `feat/fase-8-subbab` dari `main` @ `ca938cf`. Merge ke `main` hanya setelah T-810 selesai.
2. **Urutan:** T-801 → T-810 sesuai §6. T-804 tidak bergantung pada backend dan boleh dikerjakan lebih dulu.
   T-803 hanya bergantung pada kode yang sudah ada.
3. **DoD PLAN §7.2 berlaku untuk setiap task** (`make check` hijau, PROGRESS, api.md, centang checklist, commit
   `feat(T-8xx): ...`). Satu task boleh terdiri dari beberapa commit dengan prefix yang sama, tetapi `make check`
   wajib hijau di commit terakhir task.
4. **Jendela E2E:** sejak T-801 hingga T-808, suite E2E **penuh** boleh merah karena kontrak API berubah sebelum
   UI menyusul. Setiap task UI **wajib** memperbarui dan meluluskan spec yang disentuhnya (daftar di Lampiran D).
   Di T-810 seluruh suite harus hijau **3 kali berturut-turut** di `chromium-desktop` dan `mobile`.
5. **Migrasi:** jangan mengubah `000001`–`000006`. Tulis `000007_chapters_subchapters` **persis** seperti
   Lampiran A (sudah diuji). Penyimpangan apa pun wajib dicatat sebagai ADR. Setelah itu jalankan
   `make db-export` dan `go run ./cmd/manage migrate export -from 6` (file upgrade), commit
   `database/schema.sql`, `rollback.sql`, dan `upgrade/000006_ke_000007.sql`, lalu perbarui tabel di
   `database/README.md` (ADR-007).
6. **DB development setelah migrasi:** jalankan `make migrate-up` lalu `make e2e-reset`. Bab hasil *backfill* dari
   data seed lama menjadi kosong setelah seed baru memindahkan subbabnya, dan bab kosong tidak tampil ke siswa.
7. **Keamanan (tidak boleh dilonggarkan):** kunci jawaban, `is_correct`, dan pembahasan **tidak pernah** keluar
   sebelum submit, dan **tidak pernah** keluar sama sekali bila `reveal_answers = FALSE`. Perluas
   `internal/server/security_test.go` (matriks IDOR untuk route baru + pemindaian respons).
8. **Teks UI:** hanya boleh berubah sesuai Lampiran D, karena E2E meng-*assert* teks.
9. **Dependensi:** tidak ada dependensi baru. Ikon memakai SVG inline. Visual mengikuti ADR-015 dan
   `perintah-revamp-ui-nuansa-sbm.md` (palet biru–emas, target sentuh ≥ 44 px, lebar 360 px tanpa scroll horizontal).
10. **Berhenti** jika sebuah test gagal setelah 3 pendekatan berbeda (PLAN §7.1 butir 10). Catat blocker di
    `docs/PROGRESS.md`.

---

## 6. Peta Task & Checklist

```
T-801 (struktur & kontrak) ─┬─► T-802 (aturan latihan) ──────────────┐
                            ├─► T-805 (admin bab) ─► T-806 (admin subbab + tabel soal)
                            └─► T-807 (siswa bab/subbab) ◄── T-804 (sidebar + BackLink)
                                        └──────────────► T-808 (siswa latihan & hasil) ◄┘
T-803 (API tambah siswa) ─► T-809 (UI tambah siswa)
Semua ─► T-810 (regresi E2E & dokumentasi)
```

| ID | Tipe | Task | Kebutuhan | Dependensi |
|---|---|---|---|---|
| [ ] T-801 | DB+Backend | Restrukturisasi Bab → Subbab: migrasi 000007, query, API admin bab/subbab/soal, API katalog, rename kontrak latihan/progres/statistik, seed | #1 #8 (+kolom #2 #7) | — |
| [ ] T-802 | Backend | Aturan latihan per subbab: waktu dari guru, default Bertahap, tampil/sembunyi kunci, larangan mengulang | #2 #3 #7 | T-801 |
| [ ] T-803 | Backend | Admin menambah siswa (`POST /admin/students`) | #9 | — |
| [ ] T-804 | UI | Sidebar siswa + komponen `BackLink` + tombol kembali di halaman pilih bab | #4 #5 | — |
| [ ] T-805 | UI | Admin: daftar & form bab, daftar subbab berurut di dalam bab | #1 #8 | T-801 |
| [ ] T-806 | UI | Admin: form subbab + pengaturan latihan + tabel soal terhubung + alur tambah soal | #1 #2 #7 | T-805 |
| [ ] T-807 | UI | Siswa: Kelas → Bab → Subbab, navigasi dalam bab, "Selesai bab", tombol kembali | #1 #6 | T-801, T-804 |
| [ ] T-808 | UI | Siswa: mulai latihan (otomatis Bertahap, info waktu), hasil mode tampil/sembunyi, progres per subbab | #2 #3 #7 | T-802, T-807 |
| [ ] T-809 | UI | Admin: halaman tambah siswa | #9 | T-803 |
| [ ] T-810 | Test+Docs | Regresi E2E penuh, dokumentasi, ADR, penutupan fase | semua | T-801–T-809 |

---

## 7. Detail Task

> Format sama dengan PLAN §9: **Dependensi**, **Kebutuhan**, **Deskripsi**, **Spesifikasi**,
> **Ekspektasi hasil saat testing**, **Artefak**.

---

### [x] T-801 · DB+Backend · Restrukturisasi Bab → Subbab

**Dependensi:** —  ·  **Kebutuhan:** #1, #8 (fondasi), kolom untuk #2 dan #7

**Deskripsi:** Mengubah model data menjadi Bab (induk) → Subbab (unit konten), lalu menyesuaikan seluruh query,
API admin konten, API katalog siswa, dan penamaan kontrak latihan/progres/statistik. **Perilaku latihan belum
berubah** (aturan baru ada di T-802). Task ini besar. Kerjakan per bagian A–E, boleh dengan beberapa commit
`feat(T-801): ...`.

**Spesifikasi:**

**A. Migrasi `000007_chapters_subchapters`** — salin dari Lampiran A.
- Tambahkan test integrasi `internal/db/subchapters_schema_test.go`:
  - Skenario *backfill*: turun ke versi 6 → isi data contoh (3 bab lama di kelas 7 termasuk 1 yang diarsipkan,
    1 bab di kelas 8, soal, opsi, attempt, jawaban, progres) → naik ke versi 7 → verifikasi butir test di bawah.
    Lalu turun ke versi 6 → data bab lama kembali identik.
  - Perbarui `schema_test.go` dan `practice_schema_test.go` yang memakai nama tabel/kolom lama.
- `make db-export` (membuat ulang `schema.sql` dan `rollback.sql`), lalu buat file upgrade:
  `cd backend && go run ./cmd/manage migrate export -from 6 > ../database/upgrade/000006_ke_000007.sql`.
  Commit folder `database/` dan perbarui `database/README.md` (versi **v7**, baris `upgrade/000006_ke_000007.sql`).

**B. Query sqlc** (`backend/queries/`)
- `chapters.sql` → query **bab**: `ListChaptersAdmin` (filter `grade_id`, `search`, `status` seperti sekarang, dan
  jumlah subbab `total`/`published` tanpa yang diarsipkan), `GetChapterByID`, `CreateChapter`, `UpdateChapter`
  (`grade_id, title, description_md, sort_order`), `SetChapterPublished`, `ArchiveChapter`, `RestoreChapter`,
  `UpdateChapterSortOrder`, `MaxChapterSortOrder(grade)`, `ListActiveChapterIDsByGrade`. Ganti nama
  `LockChapterWrites` → `LockContentWrites` (kunci sama: `hashtext('mathsmp.chapters')`).
- `subchapters.sql` (**baru**, turunan `chapters.sql` lama): `ListSubchaptersAdmin` (filter `chapter_id`,
  `grade_id` lewat JOIN `chapters`, `search`, `status`, beserta `chapter_title`, `grade_id`; urut
  `c.grade_id, c.sort_order, s.sort_order, s.created_at`), `GetSubchapterByID`, `CreateSubchapter`,
  `UpdateSubchapter` (`chapter_id, title, sort_order, summary_md, youtube_video_id, is_premium,
  practice_time_limit_minutes, reveal_answers`), `SetSubchapterPublished`, `ArchiveSubchapter`,
  `RestoreSubchapter`, `UpdateSubchapterSortOrder`, `MaxSubchapterSortOrder(chapter_id)`,
  `ListActiveSubchapterIDsByChapter`.
- `questions.sql`: `chapter_id` → `subchapter_id`. `ListQuestionsAdmin` memakai filter `grade_id` dan `chapter_id`
  (bab, lewat JOIN) serta `subchapter_id`, mengembalikan `subchapter_title` dan `chapter_title`, dan diurutkan
  `c.grade_id, c.sort_order, s.sort_order, q.sort_order, q.created_at, q.id`. `CountQuestionsByChapter` →
  `CountQuestionsBySubchapter`.
- `catalog.sql`: lihat Lampiran B (query sudah diuji).
- `practice.sql`, `progress.sql`, `admin.sql`: perubahan nama mekanis (`subchapter_id`,
  `user_subchapter_progress`). Kelas dibaca lewat JOIN `chapters`. Bab dan subbab harus **sama-sama** tampil untuk
  daftar progres dan riwayat (sama dengan syarat `is_published AND archived_at IS NULL` yang sekarang).
- `make sqlc` lalu `go build ./...`.

**C. API admin konten** (`internal/content`, grup `/api/v1/admin`; kontrak lengkap di Lampiran C)
- `chapters_*.go` melayani **bab**: list, create, get, update, publish (syarat judul), reorder per kelas, archive,
  restore. Pindah kelas → urutan akhir di kelas baru. DTO: `{id, grade_id, title, description_md, sort_order,
  is_published, archived_at, subchapter_counts:{total, published}, created_at, updated_at}`.
- `subchapters_*.go` (**baru**, logika dipindah dari handler bab lama): list, create, get, update, publish, reorder
  per bab, archive, restore.
  - `bindSubchapter` memakai `chapter_id` (wajib, bab harus ada dan tidak diarsipkan; bila tidak → `422` field
    `chapter_id`) sebagai pengganti `grade_id`.
  - `practice_time_limit_minutes` opsional, bilangan bulat 0–180 (di luar rentang → `422`).
  - `reveal_answers` opsional (bool).
  - Saat **buat**, field yang tidak dikirim memakai default DB (0, `TRUE`). Saat **ubah**, field yang tidak
    dikirim memakai nilai lama (pola yang sama dengan `is_premium` sekarang).
  - Pindah bab → urutan akhir di bab tujuan.
  - Aturan "subbab terbit tidak boleh diubah hingga melanggar syarat terbit" (ADR-008 butir 5) tetap berlaku.
  - DTO: `{id, chapter_id, chapter_title, grade_id, title, summary_md, youtube_video_id, sort_order, is_published,
    is_premium, practice_time_limit_minutes, reveal_answers, archived_at, question_counts:{total, published,
    by_difficulty}, created_at, updated_at}`.
- `questions_*.go`: body dan DTO memakai `subchapter_id`. `checkRefs`: subbab ada, tidak diarsipkan, **dan babnya
  tidak diarsipkan**. Syarat terbit soal: subbab dan babnya tidak diarsipkan.
- Semua penulisan bab/subbab/soal memakai `LockContentWrites` di dalam transaksi.

**D. API katalog siswa** (`internal/content/catalog_*.go`; kontrak di Lampiran C)
- `GET /grades`: `chapter_count` = jumlah **bab** yang tampil.
- `GET /grades/{gradeId}/chapters`: daftar bab yang tampil `{id, title, sort_order, subchapter_count, has_video,
  locked_count}`. `locked_count` = jumlah subbab premium yang terkunci bagi user (selalu 0 untuk ADMIN atau
  pemegang premium aktif).
- `GET /chapters/{id}`: `{id, grade_id, grade_name, title, description_md, subchapters:[{id, title, sort_order,
  has_video, is_premium, locked, question_counts}]}`. Bab draf, diarsipkan, atau tanpa subbab tampil → `404`.
- `GET /subchapters/{id}` (**baru**, pengganti detail bab lama): `{id, chapter:{id, title}, grade_id, grade_name,
  title, summary_md, youtube_video_id, is_premium, locked, question_counts, position, total_in_chapter,
  prev_subchapter:{id,title}|null, next_subchapter:{id,title}|null, practice:{time_limit_minutes,
  reveal_answers}}`.
  - Sebelumnya/berikutnya dihitung **hanya di dalam bab yang sama**, dari daftar subbab yang tampil
    (pola `slices.IndexFunc` yang sudah ada).
  - Subbab terkunci: `summary_md` dan `youtube_video_id` bernilai `null` (perilaku premium sekarang).
- Tidak ada data soal atau kunci di endpoint katalog mana pun.

**E. Rename mekanis paket lain** (kontrak final, perilaku lama)
- `internal/practice`:
  - `POST /attempts` memakai `{subchapter_id, difficulty_mode, question_count?, timed?}`. Field `chapter_id` → `400`
    (field tak dikenal). `timed` masih ada sampai T-802.
  - DTO attempt dan review: `chapter` → `subchapter:{id, title, chapter_id, chapter_title, grade_id}` (review
    menambahkan `youtube_video_id`).
  - `/me/attempts/active?subchapter_id=` dan `/me/attempts?subchapter_id=`. Item riwayat memakai
    `subchapter_id, subchapter_title, chapter_title`.
  - `/me/progress`: kunci `chapters` → `subchapters`. Item: `{subchapter_id, subchapter_title, chapter_id,
    chapter_title, grade_id, best_score, last_score, accuracy_pct, attempts_count, last_attempt_at,
    needs_review}`. `not_started`: `[{subchapter_id, title, chapter_id, chapter_title}]` (subbab tampil di kelas
    siswa yang belum pernah dikerjakan).
- `internal/admin`:
  - `/admin/stats`: `chapters` = bab, ditambah `subchapters:{published, draft}`. `questions.by_grade` dihitung
    lewat JOIN bab.
  - `hardest_questions[]` menambahkan `subchapter_title` (`chapter_title` = judul bab).
  - Detail siswa: item progres dan attempt memakai `subchapter_title` + `chapter_title`.
- `internal/seed` (struktur baru, tetap idempoten):
  - Tipe `Chapter{Grade, Title, Description, Draft, Subchapters []Subchapter}` dan `Subchapter{Title, Summary,
    Video, Draft, TimeLimitMinutes int, HideAnswers bool, Questions []Question}`. Nilai nol `HideAnswers = false`
    berarti kunci ditampilkan (K1).
  - Isi:
    - **Kelas 7:** 1 bab "Bilangan dan Aljabar" → subbab *Bilangan Bulat*, *Bentuk Aljabar* (`HideAnswers: true`),
      dan *Himpunan* (**draf**, tanpa soal).
    - **Kelas 8:** bab "Geometri" → *Teorema Pythagoras* (`TimeLimitMinutes: 10`), dan bab "Aljabar" →
      *Sistem Persamaan Linear Dua Variabel*.
    - **Kelas 9:** bab "Bilangan Berpangkat" → *Perpangkatan dan Bentuk Akar*, dan bab "Fungsi dan Persamaan
      Kuadrat" → *Persamaan Kuadrat*.
    - Soal per subbab tidak berubah (6 terbit + 1 draf). Total tetap **42** soal.
  - **ID:** `Subchapter.ID()` **tetap** memakai `fixedID("chapter", title)` (kompatibel dengan DB dev yang sudah
    dimigrasi; beri komentar). `Chapter.ID()` memakai `fixedID("bab", title)`. `QuestionID`/`OptionID` tidak berubah.
  - Perbarui `cmd/manage/seed_load.go` (bab "Bab Load n" berisi subbab).
- `internal/server/security_test.go` dan `docs_test.go`: tambahkan route baru. Perbarui semua test di
  `internal/server/*_test.go` dan `internal/practice` sesuai kontrak baru.
- `docs/api.md`: tulis ulang bagian Bab, tambah bagian Subbab, sesuaikan Soal/Katalog/Latihan/Admin (Lampiran C).

**Ekspektasi hasil saat testing:**
- [x] Migrasi `up → down → up` sukses (`make migrate-down N=1 && make migrate-up`).
- [x] *Backfill* (test integrasi): jumlah bab baru = jumlah bab lama. Tiap bab baru berisi tepat 1 subbab dengan
      judul sama, `sort_order` subbab = 1, dan `grade_id`, `sort_order`, `is_published`, `archived_at` bab baru =
      nilai bab lama.
- [x] *Backfill*: `updated_at` subbab tidak berubah. `questions`, `quiz_attempts`, `user_subchapter_progress`
      masih menunjuk subbab yang sama (id lama). Subbab memiliki `practice_time_limit_minutes = 0` dan
      `reveal_answers = TRUE`.
- [x] Setelah `down`: kolom `id, title, sort_order, is_published, archived_at, updated_at, is_premium, grade_id`
      tabel `chapters` identik dengan sebelum `up`.
- [x] Constraint:
  - Subbab tanpa `chapter_id` → `23502`.
  - `practice_time_limit_minutes` 181 atau −1 → `23514`.
  - Menghapus bab yang masih punya subbab → `23503`.
  - Judul bab 2 karakter → `23514`.
- [x] `make sqlc` lalu `git diff --exit-code backend/internal/db/sqlcdb` bersih (kode hasil generate sudah
      di-commit). `go build ./...` dan `go vet ./...` lulus.
- [x] API bab:
  - 3 bab baru di kelas 7 → `sort_order` 1, 2, 3.
  - Reorder `[b3, b1, b2]` dipertahankan. Reorder dengan ID kurang/lebih → `422`.
  - Terbit dengan judul valid → `200`.
  - Arsip → hilang dari status `active`. Restore → draf di urutan akhir.
  - Siswa → `403` di semua endpoint.
- [x] API subbab:
  - 2 subbab di bab A → `sort_order` 1, 2. Reorder di dalam bab A bekerja. Reorder yang menyertakan subbab bab
    lain → `422`.
  - Pindah subbab ke bab B → `sort_order` = akhir bab B dan `grade_id` DTO mengikuti bab B.
  - Subbab di bab terarsip → `422 chapter_id`.
  - Terbit dengan ringkasan < 20 karakter → `422 PUBLISH_REQUIREMENTS_NOT_MET`.
  - `practice_time_limit_minutes: 181` → `422`. Buat tanpa pengaturan → `0` dan `true`. Ubah tanpa mengirim
    pengaturan → nilai lama tetap.
- [x] API soal:
  - `subchapter_id` wajib. Subbab terarsip atau babnya terarsip → `422`.
  - `GET /admin/questions?chapter_id={bab}` mengembalikan soal semua subbab di bab itu.
    `?subchapter_id=` menyaring per subbab. `meta.total` benar.
- [x] Katalog (data seed):
  - `/grades` → kelas 7 `chapter_count = 1`, kelas 8 = 2, kelas 9 = 2.
  - `/grades/7/chapters` → 1 bab, `subchapter_count = 2` (*Himpunan* yang draf tidak dihitung).
  - `/chapters/{bab kelas 7}` → subbab urut *Bilangan Bulat*, *Bentuk Aljabar*.
  - `/subchapters/{Bilangan Bulat}` → `prev_subchapter = null`, `next_subchapter = Bentuk Aljabar`,
    `position = 1`, `total_in_chapter = 2`. Subbab terakhir → `next_subchapter = null`.
  - Subbab terbit di bab draf → `404`. Bab terbit tanpa subbab terbit → tidak muncul di `/grades/{g}/chapters`,
    dan `/chapters/{id}` → `404`.
  - Subbab premium bagi siswa gratis → `locked:true`, `summary_md:null`. Kartu bab → `locked_count = 1`.
- [x] Latihan (perilaku lama, nama baru): semua test T-502–T-504 yang disesuaikan lulus.
      `POST /attempts` dengan `chapter_id` → `400`.
- [x] `make seed-dev` dua kali → jumlah baris tidak bertambah (bab 5, subbab 7 dengan 6 terbit, soal 42).
- [x] `TestRoutesDocumented` dan `TestSecurityRegression` (dengan route baru) lulus.
- [x] `make check` hijau.

**Artefak:** `backend/migrations/000007_*`, `database/*`, `backend/queries/*.sql`, `backend/internal/db/sqlcdb/*`,
`backend/internal/content/{chapters_*,subchapters_*,questions_*,catalog_*}.go`, `backend/internal/practice/*`,
`backend/internal/admin/*`, `backend/internal/seed/*`, `backend/cmd/manage/seed_load.go`,
`backend/internal/**/_test.go`, `docs/api.md`

---

### [ ] T-802 · Backend · Aturan latihan per subbab

**Dependensi:** T-801  ·  **Kebutuhan:** #2, #3, #7

**Deskripsi:** Waktu latihan diambil dari pengaturan subbab, mode default Bertahap, dan aturan tampil/sembunyi kunci
beserta larangan mengulang diterapkan sesuai ADR-018 dan ADR-019.

**Spesifikasi:**
- `POST /api/v1/attempts` dengan body `{subchapter_id, question_count?: 5..20 (default 10), difficulty_mode?:
  EASY|MEDIUM|HOTS|MIXED (default MIXED)}`. Field `timed` **dihapus** (dikirim → `400`). Algoritma dalam
  **satu transaksi**:
  1. Ambil subbab dan babnya. Salah satu tidak tampil → `404`. Premium terkunci → `403 PREMIUM_REQUIRED`
     (perilaku lama).
  2. `pg_advisory_xact_lock` per (user, subbab) (Lampiran B).
  3. Jika `reveal_answers = TRUE` **dan** user bukan ADMIN:
     1. Finalisasi setiap attempt `IN_PROGRESS` milik user di subbab ini yang kedaluwarsa (`expires_at + 10 detik
        < now()`). Finalisasi = langkah penilaian yang sama dengan submit (grade, skor, `UpsertSubchapterProgress`).
        Ekstrak langkah itu dari `submit.go` menjadi fungsi `finalize(ctx, q, attempt)` yang dipakai bersama.
     2. Jika ada attempt `SUBMITTED` → `409 RETRY_NOT_ALLOWED`.
     3. Jika ada attempt `IN_PROGRESS` yang belum kedaluwarsa → `409 ATTEMPT_IN_PROGRESS`.
  4. Pilih soal (perilaku lama). Jika `practice_time_limit_minutes > 0`, isi `time_limit_seconds = menit × 60`
     (`expires_at` dihitung oleh `CreateAttempt`). Jika 0, biarkan `NULL`.
  - Hapus konstanta `secondsPerQuestion`. PLAN §4.6 "Timer" digantikan ADR-018.
- `POST /attempts/{id}/submit`: jika subbab `reveal_answers = TRUE`, ambil advisory lock yang sama, finalisasi
  attempt ini, lalu finalisasi juga attempt `IN_PROGRESS` lain milik user yang sama di subbab yang sama. Progres
  diperbarui untuk setiap attempt yang difinalisasi. Perilaku idempoten lama tetap.
- `GET /attempts/{id}` menambahkan `reveal_answers` (nilai subbab **saat ini**).
- `GET /attempts/{id}/review`:
  - Selalu: `answers_revealed`, `attempt.wrong_count` (dijawab tetapi salah), `attempt.unanswered_count`.
    `correct_count + wrong_count + unanswered_count = total_questions`.
  - `reveal_answers = TRUE` → isi `items` seperti sekarang.
  - `reveal_answers = FALSE` → `items: []`. Body tidak boleh memuat `is_correct`, `explanation`, `options`, atau
    `question_md`.
- `GET /subchapters/{id}` memperluas `practice` menjadi `{time_limit_minutes, reveal_answers, can_start,
  last_attempt: {id, score, correct_count, total_questions, completed_at} | null}`:
  - `can_start = false` hanya bila `reveal_answers` dan user (bukan ADMIN) sudah punya attempt `SUBMITTED`.
  - Attempt berjalan tetap ditampilkan lewat `/me/attempts/active`.
- `GET /me/progress`: setiap item `subchapters[]` dan `needs_review[]` ditambah `can_retry` (= `NOT reveal_answers`
  untuk siswa, selalu `true` untuk ADMIN) dan `last_attempt_id` (attempt `SUBMITTED` terbaru, lewat subquery
  `LATERAL`).
- `internal/httpx`: kode error baru (§3.4). Perbarui `docs/api.md` dan PLAN §4.4.

**Ekspektasi hasil saat testing** (test integrasi `internal/server/practice_rules_test.go`):
- [ ] Subbab `time = 0` → attempt `time_limit_seconds = null`, `expires_at = null`. Subbab `time = 15` →
      `time_limit_seconds = 900`, dan `expires_at − started_at` = 900 detik.
- [ ] Mengubah waktu subbab setelah attempt dimulai → `expires_at` attempt berjalan tidak berubah.
- [ ] Body `{subchapter_id}` saja → `difficulty_mode = MIXED` dan 6 soal seed urut `EASY, EASY, MEDIUM, MEDIUM,
      HOTS, HOTS`. Body dengan `timed` → `400`.
- [ ] Mode tampil (`TRUE`), siswa:
  - Mulai → `201`. Mulai lagi sebelum submit → `409 ATTEMPT_IN_PROGRESS`. Submit → mulai lagi →
    `409 RETRY_NOT_ALLOWED`.
  - ADMIN boleh memulai berulang kali.
  - 5 goroutine memulai bersamaan pada subbab yang belum pernah dikerjakan → tepat 1 × `201` dan 4 × `409`, serta
    `count(quiz_attempts) = 1`.
- [ ] Mode tampil: attempt bertimer dengan `expires_at` diubah ke masa lalu (via SQL), lalu mulai lagi →
      `409 RETRY_NOT_ALLOWED`, attempt lama berstatus `SUBMITTED`, dan progres `attempts_count = 1`.
- [ ] Mode tampil: dua attempt `IN_PROGRESS` dibuat via SQL (data lama), lalu submit satu → keduanya `SUBMITTED` dan
      `attempts_count` bertambah 2.
- [ ] Mode sembunyi (`FALSE`):
  - 3 attempt berturut-turut → semua `201`.
  - Review → `answers_revealed:false`, `items:[]`, dan body mentah tidak memuat substring `is_correct`,
    `explanation`, atau `question_md`.
  - Skenario jawab 2 benar, 1 salah, 1 kosong dari 4 soal → `correct 2`, `wrong 1`, `unanswered 1`.
- [ ] Ganti pengaturan:
  - Sembunyi → tampil: review attempt lama berubah menjadi `answers_revealed:true` dengan `items` terisi, dan mulai
    baru → `409 RETRY_NOT_ALLOWED`.
  - Tampil → sembunyi: review menjadi tertutup dan mulai baru → `201`.
- [ ] `/subchapters/{id}`: `can_start` dan `last_attempt` benar untuk keempat kombinasi (tampil/sembunyi ×
      sudah/belum dikerjakan).
- [ ] `/me/progress`: `can_retry` dan `last_attempt_id` benar.
- [ ] `TestSecurityRegression` diperluas: pemindaian semua GET siswa (termasuk `/subchapters/{id}`,
      `/chapters/{id}`, dan review mode sembunyi) tidak memuat `is_correct`/`explanation`. IDOR `/subchapters/{id}`
      tidak relevan (konten publik untuk user login), tetapi `/attempts/*` milik orang lain tetap `404`.
- [ ] `make check` hijau.

**Artefak:** `backend/internal/practice/{start,submit,review,progress,attempts}.go`, `practice_rules_test.go`,
`backend/queries/practice.sql`, `backend/internal/httpx/errors.go`, `docs/api.md`, PLAN §4.4 & §4.6

---

### [ ] T-803 · Backend · Admin menambah siswa

**Dependensi:** —  ·  **Kebutuhan:** #9

**Spesifikasi:**
- `POST /api/v1/admin/students` (ADMIN) dengan body `{name, email, grade_level, password?, guardian_consent}`:
  - Validasi memakai aturan registrasi yang sudah ada. `identityErrors` dan `createUser` (pemetaan `23505` →
    `EMAIL_TAKEN`) saat ini **tidak diekspor** di `internal/auth/service.go`. Tambahkan fungsi ekspor di paket `auth`,
    misalnya `auth.CreateStudentAccount(ctx, q, name, email, grade, passwordHash)`, yang menormalisasi email dan
    memakai kedua helper itu. Jangan menyalin aturannya ke paket `admin`.
    Aturannya: nama 2–100, email valid, kata sandi 8–72 byte bila diisi, `grade_level` ∈ {7, 8, 9}, dan
    `guardian_consent` **harus `true`** (jika tidak → `422` field `guardian_consent`, pesan "persetujuan orang
    tua/wali wajib dikonfirmasi").
  - `password` kosong atau tidak dikirim → gunakan `temporaryPassword()` yang sudah ada di
    `internal/admin/student.go` (dipakai bersama reset password). Hash dengan `auth.HashPassword`.
  - Buat user `STUDENT` dengan `guardian_consent_at = now()`, **tanpa** membuat sesi (admin tetap login sebagai
    dirinya).
  - Email sudah ada (tanpa peka huruf besar) → `409 EMAIL_TAKEN`.
  - Respons: `201 {data:{student:{...DTO siswa...}, temporary_password: string|null}}` dengan header
    `Cache-Control: no-store`. `temporary_password` hanya terisi bila dibuat server.
- Hash bcrypt dihitung sebelum context timeout query (pola `hashPassword` yang ada).
- Tidak ada kata sandi di log (access log memang tidak mencatat body; pastikan tidak ada `slog` yang memuatnya).
- `docs/api.md`.

**Ekspektasi hasil saat testing:**
- [ ] Tanpa `password` → `201`, `temporary_password` 12 karakter dari alfabet tanpa karakter ambigu, dan header
      `Cache-Control: no-store`. Login siswa dengan kata sandi itu → `200`. Di DB: `role = STUDENT`,
      `guardian_consent_at` tidak null, `grade_level` sesuai.
- [ ] Dengan `password: "RahasiaKuat1"` → `201`, `temporary_password: null`, dan login dengan kata sandi itu → `200`.
- [ ] `guardian_consent: false` → `422` field `guardian_consent`.
- [ ] Email `Budi@Mail.com` saat `budi@mail.com` sudah ada → `409 EMAIL_TAKEN`.
- [ ] `grade_level: 10` → `422`. Kata sandi 7 karakter → `422`. Nama 1 karakter → `422`.
- [ ] Siswa → `403`. Anonim → `401`. `Origin: https://evil.example` → `403 FORBIDDEN_ORIGIN`.
- [ ] Siswa baru muncul di `GET /admin/students?q=<email>`.
- [ ] Output log test tidak memuat kata sandi sementara (cek dengan `strings.Contains`).
- [ ] `make check` hijau.

**Artefak:** `backend/internal/admin/create_student.go` (+ test), `backend/internal/auth/*` (ekspor helper),
`docs/api.md`

---

### [ ] T-804 · UI · Sidebar siswa + `BackLink`

**Dependensi:** —  ·  **Kebutuhan:** #4, #5

**Spesifikasi:**
- `src/components/layout/StudentShell.tsx` mengikuti pola `AdminShell`:
  - **Desktop (≥ 1024 px):** `<aside aria-label="Sidebar siswa">` lebar 15 rem, latar `brand-navy`, berisi Logo (→
    `/belajar`), `<nav aria-label="Navigasi utama">` dengan **Belajar** (`/belajar`), **Progres** (`/progres`),
    **Akun** (`/akun`), masing-masing dengan ikon SVG inline, lalu di bagian bawah nama siswa, badge kelas, badge
    Premium (bila aktif), dan tombol **Keluar**. Blok pengguna tetap `data-testid="user-menu"`.
  - **HP (< 1024 px):** bilah atas berisi tombol **Menu** (`aria-expanded`, `aria-controls`) dan Logo. Laci berisi
    navigasi dan blok pengguna yang sama. Laci tertutup setelah navigasi dan saat tombol `Esc` ditekan.
  - Item aktif: `aria-current="page"` dengan penanda emas (gaya `AdminShell`). **Belajar** aktif untuk `/belajar/*`
    **dan** `/latihan/*`. Tambahkan prop opsional `also?: string[]` pada `NavLink`.
  - Label tetap "Belajar", "Progres", "Akun", "Keluar" (E2E).
- `src/components/ui/BackLink.tsx`: `<BackLink href label />` → `<Link>` berteks "← {label}", tinggi minimal 44 px,
  ring fokus, dan `aria-label` sama dengan teks. Ekspor lewat `components/ui/index.ts`.
- `/belajar/kelas/[grade]`: `BackLink` "Kembali ke daftar kelas" → `/belajar`, diletakkan di atas judul.

**Ekspektasi hasil saat testing:**
- [ ] Vitest: `BackLink` merender `href` dan teks yang benar. `NavLink` dengan `also={["/latihan"]}` aktif di
      `/latihan/abc`.
- [ ] Playwright desktop: di `/belajar`, `/progres`, `/akun`, sidebar terlihat, tautan aktif punya
      `aria-current="page"`, dan mengeklik **Progres** membuka `/progres`. **Keluar** → `/masuk`.
- [ ] Playwright mobile (360 px): sidebar tidak terlihat. **Menu** membuka laci, **Akun** → `/akun` lalu laci
      tertutup. `documentElement.scrollWidth <= innerWidth`.
- [ ] `/belajar/kelas/7` menampilkan "← Kembali ke daftar kelas" yang menuju `/belajar`.
- [ ] axe: 0 pelanggaran *serious*/*critical* di `/belajar` dan `/progres`.
- [ ] `layout.spec.ts`, `auth.spec.ts` tetap hijau. `make check` hijau.

**Artefak:** `src/components/layout/{StudentShell,NavLink}.tsx`, `src/components/ui/BackLink.tsx`,
`src/app/(student)/belajar/kelas/[grade]/page.tsx`, test Vitest, `tests/e2e/layout.spec.ts`

---

### [ ] T-805 · UI · Admin: bab & daftar subbab berurut

**Dependensi:** T-801  ·  **Kebutuhan:** #1, #8

**Spesifikasi:**
- Tipe di `components/admin/shared.tsx`: `Chapter` (bab, kontrak baru) dan `Subchapter`.
- `/admin/bab` (`ChapterList`): perilaku sama (tab kelas, filter status, cari, ▲/▼ + "Simpan urutan"). Baris bab
  (`ChapterRow`): "{n}. {judul}", badge status, dan "{total} subbab ({published} terbit)". Aksi: Edit, Terbitkan /
  Batalkan terbit, Arsipkan, Pulihkan.
- `/admin/bab/baru` dan `/admin/bab/[id]` (`ChapterForm`, **bab**):
  - Field Kelas, Judul, **Deskripsi singkat** (`ContentField`, opsional).
  - Tombol "Simpan draf" (atau "Simpan" bila sudah terbit) dan "Simpan & terbitkan".
  - Bab **baru** setelah disimpan → `router.replace('/admin/bab/{id}')` dengan toast, agar subbab bisa langsung
    ditambahkan. Bab lama → tetap di halaman dengan toast.
  - Tautan "← Kembali ke daftar bab" → `/admin/bab?kelas={grade}`.
- Di `/admin/bab/[id]`, di bawah form, bagian **"Subbab di bab ini"** (`SubchapterList`):
  - Daftar berurut "{n}.{m} {judul}" dengan badge status, Premium, "⏱ {x} menit" / "Tanpa batas waktu",
    "Kunci ditampilkan" / "Kunci disembunyikan", serta "Soal terbit: Mudah x · Sedang y · HOTS z".
  - Aksi: Edit (→ `/admin/subbab/{id}`), Terbitkan/Batalkan terbit, Arsipkan (dengan `ConfirmDialog`), Pulihkan
    (filter arsip).
  - ▲/▼ + "Simpan urutan" → `PUT /admin/subchapters/reorder` (hanya saat filter aktif tanpa pencarian, sama dengan
    aturan daftar bab).
  - Tombol **"Tambah Subbab"** → `/admin/subbab/baru?bab={id}`.
  - Bila bab terbit tetapi belum ada subbab terbit → `Alert` peringatan "Bab ini belum tampil ke siswa karena belum
    ada subbab terbit."
- Dasbor admin: kartu "Bab terbit / draf" (teks tetap) dan kartu baru "Subbab terbit / draf". Soal tersulit
  menampilkan "Bab › Subbab".

**Ekspektasi hasil saat testing (Playwright, admin dev + seed):**
- [ ] Buat bab Kelas 9 "Uji Bab Fase 8" → mendarat di `/admin/bab/{id}` dengan bagian "Subbab di bab ini" kosong
      dan tombol "Tambah Subbab".
- [ ] Buat 3 subbab lewat API dari test. Reload → urutan 1.1, 1.2, 1.3. Naikkan subbab ke-3 dua kali → "Simpan
      urutan" → reload → urutan baru tetap.
- [ ] Terbitkan bab tanpa subbab terbit → peringatan tampil. Terbitkan satu subbab → peringatan hilang.
- [ ] Arsipkan subbab (konfirmasi) → hilang dari filter Aktif, muncul di filter Diarsipkan, dan Pulihkan berhasil.
- [ ] Urutan bab di `/admin/bab` tetap bisa diubah (regresi T-303).
- [ ] Mobile 360 px: semua aksi terjangkau tanpa scroll horizontal.
- [ ] `admin.spec.ts` diperbarui dan hijau. `make check` hijau.

**Artefak:** `src/components/admin/{ChapterList,ChapterRow,ChapterForm,SubchapterList,Dashboard,shared}.tsx`,
`src/app/admin/(panel)/bab/**`, `src/lib/validation/content.ts`, `tests/e2e/admin.spec.ts`

---

### [ ] T-806 · UI · Admin: form subbab, pengaturan latihan & tabel soal

**Dependensi:** T-805  ·  **Kebutuhan:** #1, #2, #7

**Spesifikasi:**
- Route `/admin/subbab/baru?bab={chapterId}` dan `/admin/subbab/[id]` (`SubchapterForm`, turunan `ChapterForm`
  lama dengan live preview).
- Field:
  - **Bab** (select dikelompokkan per kelas, terisi dari `?bab`), Judul, Ringkasan konsep, Link video,
    **"Subbab premium"** (dulu "Bab premium").
  - Bagian **"Pengaturan latihan"**:
    - "Waktu latihan (menit)": `<Input type="number" min=0 max=180 step=1>` dengan petunjuk "0 = tanpa batas waktu".
    - Checkbox **"Tampilkan kunci jawaban & pembahasan setelah latihan dikumpulkan"** dengan petunjuk yang berubah
      sesuai nilainya:
      - Dicentang: "Siswa melihat jawaban benar dan pembahasan. Latihan hanya bisa dikerjakan **sekali**."
      - Tidak dicentang: "Siswa hanya melihat jumlah benar dan salah, dan **boleh mengulang**."
  - Zod: `practice_time_limit_minutes` bilangan bulat 0–180 (pesan "isi 0–180 menit"), `reveal_answers` boolean,
    `chapter_id` wajib ("Pilih bab").
- Simpan:
  - Subbab **baru** → `router.replace('/admin/subbab/{id}')` dengan toast.
  - Subbab lama → tetap di halaman dengan toast. Tabel soal dimuat ulang setelah aksi.
  - "← Kembali ke bab" → `/admin/bab/{chapter_id}`.
- **Tabel soal** (`SubchapterQuestions`), **di bawah tombol simpan**, selebar halaman (di luar kolom pratinjau
  pada desktop):
  - Judul "Soal di subbab ini" dan ringkasan "Terbit: Mudah x · Sedang y · HOTS z".
  - Filter status (Aktif / Terbit / Draf / Diarsipkan).
  - Kolom: No, Cuplikan soal (teks polos), Tingkat (badge), Gambar (ikon), Status, Diperbarui (WIB), Aksi (Edit,
    Terbitkan/Batalkan terbit, Arsipkan/Pulihkan). Di HP berbentuk kartu (pola `QuestionList`).
  - Data dari `GET /admin/questions?subchapter_id={id}&status=...&page_size=100` dengan paginasi bila > 100.
  - Tombol **"Tambah soal"** → `/admin/soal/baru?subbab={id}&kembali=/admin/subbab/{id}`. Edit →
    `/admin/soal/{qid}?kembali=/admin/subbab/{id}`.
  - Subbab yang belum disimpan → `EmptyState` "Simpan subbab terlebih dahulu untuk menambahkan soal." Belum ada
    soal → `EmptyState` + tombol Tambah soal.
- `QuestionForm` / `QuestionFields`:
  - Select **"Subbab"** (dulu "Bab"), optgroup "Kelas {g} · {judul bab}", terisi dari `?subbab`.
  - Setelah simpan (bukan "buat soal baru"): jika `kembali` valid → `router.push(kembali)`, selain itu
    `/admin/soal`. `kembali` valid bila diawali `/admin/` dan bukan `//`. Nilai lain diabaikan untuk mencegah
    open redirect.
  - "Simpan & buat soal baru" mempertahankan subbab dan tingkat (perilaku lama).
  - Tautan "← Kembali" ke `kembali` (jika valid).
- `/admin/soal` (`QuestionList`): filter Kelas → Bab → Subbab (query param `grade_id`, `chapter_id`,
  `subchapter_id`). Kolom bab menampilkan "{bab} › {subbab}".

**Ekspektasi hasil saat testing (Playwright):**
- [ ] Dari `/admin/bab/{id}` → "Tambah Subbab" → isi judul, ringkasan LaTeX, waktu 15, hapus centang "Tampilkan
      kunci" → Simpan draf → URL `/admin/subbab/{id}` dan tabel "Soal di subbab ini" kosong. Reload → waktu 15 dan
      checkbox tidak dicentang.
- [ ] Petunjuk checkbox berubah saat dicentang/tidak dicentang.
- [ ] Waktu 181 → pesan "isi 0–180 menit" dan tidak ada request terkirim.
- [ ] "Tambah soal" → form soal dengan Subbab terisi → "Simpan & terbitkan" → kembali ke `/admin/subbab/{id}` dan
      tabel menampilkan 1 baris "Terbit". Ulangi dengan "Simpan draf" → 2 baris.
- [ ] Dari tabel: "Terbitkan" pada soal draf → badge Terbit. "Arsipkan" → pindah ke filter Diarsipkan.
- [ ] `/admin/soal/baru?subbab={id}&kembali=//evil.com` → setelah simpan mendarat di `/admin/soal`.
- [ ] `/admin/soal`: filter Bab lalu Subbab hanya menampilkan soal subbab tersebut. Reload → filter tetap.
- [ ] Mobile 360 px: tabel menjadi kartu tanpa scroll horizontal.
- [ ] `questions.spec.ts`, `bugs.spec.ts` (BUG-001), `premium.spec.ts` (checkbox "Subbab premium") diperbarui dan
      hijau. `make check` hijau.

**Artefak:** `src/app/admin/(panel)/subbab/**`,
`src/components/admin/{SubchapterForm,SubchapterQuestions,QuestionForm,QuestionFields,QuestionList}.tsx`,
`src/lib/validation/content.ts`, E2E terkait

---

### [ ] T-807 · UI · Siswa: Kelas → Bab → Subbab

**Dependensi:** T-801, T-804  ·  **Kebutuhan:** #1, #6

**Spesifikasi:**
- `/belajar/kelas/[grade]` (`ChapterGrid`):
  - Kartu **bab**: "Bab {n}", judul, "{x} subbab", ikon video bila ada subbab bervideo, serta "{y}/{x} subbab
    dicoba" (dihitung dari `/me/progress`, mengganti badge skor terbaik per bab lama).
  - Badge kunci: semua subbab terkunci → "🔒 Premium". Sebagian → "🔒 {locked_count} subbab Premium".
  - Pencarian judul bab tetap ada. Filter "Punya video" tetap ada (bab dengan ≥ 1 subbab bervideo).
  - Kartu → `/belajar/bab/{id}`. Tombol kembali dari T-804.
- `/belajar/bab/[chapterId]` (**baru**):
  - Breadcrumb "Belajar › {Kelas} › {Bab}" dan `BackLink` "Kembali ke daftar bab" → `/belajar/kelas/{grade_id}`.
  - Judul, deskripsi (`MathContent`), dan daftar subbab berurut "{n}.{m} {judul}". Tiap item punya badge video,
    🔒 Premium, dan "Skor terbaik {x}" atau "Belum dicoba", lalu tautan ke `/belajar/subbab/{id}`.
  - Tombol utama **"Mulai belajar"** → subbab pertama. Bila siswa sudah pernah mengerjakan sebagian, tombol menjadi
    **"Lanjutkan"** → subbab pertama yang belum dicoba.
  - **Kompatibilitas tautan lama:** bila `/chapters/{id}` → `404`, coba `/subchapters/{id}`. Jika ditemukan,
    `redirect('/belajar/subbab/{id}')`, jika tidak `notFound()`.
- `/belajar/subbab/[subchapterId]` (**baru**, isi halaman bab lama dipindah ke sini):
  - Breadcrumb "Belajar › {Kelas} › {Bab} › {Subbab}" dan `BackLink` "Kembali ke bab {judul bab}" →
    `/belajar/bab/{chapter_id}`.
  - Badge "Subbab {position} dari {total_in_chapter}", Ringkasan Kilat, Video Singkat, Latihan Soal (form dari
    T-505, disesuaikan di T-808).
  - Navigasi bawah `<nav aria-label="Navigasi subbab">`:
    - "← {prev.title}" bila ada.
    - "{next.title} →" bila ada. Bila tidak ada (subbab terakhir), tombol utama **"Selesai bab ✓"** →
      `/belajar/kelas/{grade_id}` (K3, K7).
  - Subbab/bab draf atau tidak dikenal → `notFound()`.
- Hapus `/belajar/bab/[chapterId]` versi lama (isi dipindah). Semua tautan `/belajar/bab/{id}` yang sebenarnya
  menunjuk **subbab** diganti ke `/belajar/subbab/{id}`: `ChapterProgressList`, `/progres`, `ResultSummary`,
  "Tonton ulang video materi" di halaman hasil.
- `ResultSummary`: "Kembali ke bab" → **"Kembali ke subbab"**.
- Tipe di `src/lib/api/practice.ts` dan katalog disesuaikan dengan kontrak baru.

**Ekspektasi hasil saat testing (Playwright, `siswa7` + seed):**
- [ ] `/belajar/kelas/7` → 1 kartu bab "Bilangan dan Aljabar" dengan "2 subbab". Tombol kembali → `/belajar`.
- [ ] Buka bab → subbab urut *Bilangan Bulat*, *Bentuk Aljabar* (*Himpunan* yang draf tidak ada). "Kembali ke
      daftar bab" → `/belajar/kelas/7`.
- [ ] "Mulai belajar" → *Bilangan Bulat* dengan "Subbab 1 dari 2", tanpa tautan sebelumnya, dan tautan "Bentuk
      Aljabar →".
- [ ] Di *Bentuk Aljabar*: "← Bilangan Bulat" ada, "Selesai bab ✓" ada → klik → `/belajar/kelas/7`.
- [ ] Kelas 8 (bab dengan 1 subbab): halaman subbab langsung menampilkan "Selesai bab ✓" → `/belajar/kelas/8`.
- [ ] "Kembali ke bab Bilangan dan Aljabar" → halaman bab yang benar.
- [ ] URL lama `/belajar/bab/{id subbab}` → dialihkan ke `/belajar/subbab/{id}`. URL bab draf → 404.
- [ ] BUG-002 (regresi): video berhenti saat pindah antar-subbab.
- [ ] Mobile 360 px: ketiga halaman tanpa scroll horizontal, dan tombol kembali/navigasi tingginya ≥ 44 px.
- [ ] axe: 0 *serious*/*critical* di halaman bab dan subbab.
- [ ] `catalog.spec.ts`, `chapter.spec.ts` (→ subbab), `bugs.spec.ts` (BUG-002), `a11y.spec.ts`, `layout.spec.ts`
      diperbarui dan hijau. `make check` hijau.

**Artefak:** `src/app/(student)/belajar/{kelas,bab,subbab}/**`,
`src/components/catalog/{ChapterGrid,SubchapterList}.tsx`, `src/components/progress/*`,
`src/components/quiz/ResultSummary.tsx`, `src/lib/api/*`, E2E terkait

---

### [ ] T-808 · UI · Siswa: latihan, hasil & progres

**Dependensi:** T-802, T-807  ·  **Kebutuhan:** #2, #3, #7

**Spesifikasi:**
- `StartPracticeForm` (di halaman subbab, props `practice` dari `/subchapters/{id}`):
  - **Hapus** radio mode. Tampilkan teks "Mode: Bertahap (Mudah → Sedang → HOTS)".
  - Pemilih "Jumlah soal" tetap ada (K2).
  - **Hapus** checkbox "Pakai timer". Tampilkan "Waktu: {n} menit" atau "Tanpa batas waktu".
  - Keterangan aturan:
    - `reveal_answers` → "Kunci jawaban dan pembahasan ditampilkan setelah dikumpulkan. Latihan ini hanya bisa
      dikerjakan sekali."
    - Tidak → "Setelah dikumpulkan kamu melihat jumlah benar dan salah. Kamu boleh mengulang."
  - `can_start = false` → ganti form dengan kartu "Kamu sudah mengerjakan latihan ini · Skor {score}" + tombol
    **"Lihat hasil & pembahasan"** → `/latihan/{last_attempt.id}/hasil`.
  - Banner "Lanjutkan" (attempt aktif) tetap ada.
  - Body `POST /attempts` = `{subchapter_id, question_count}`.
  - Error `RETRY_NOT_ALLOWED` / `ATTEMPT_IN_PROGRESS` → pesan dari `friendlyMessage`.
- Player: judul memakai subbab. Timer mengikuti `expires_at` (tidak berubah). Tanpa batas waktu → tidak ada
  elemen timer.
- Halaman hasil (`/latihan/[id]/hasil`), dengan nilai `answers_revealed` dari review:
  - **Tampil:** `ResultSummary` + `ReviewList` seperti sekarang, **tanpa** tombol "Ulangi latihan". Sebagai
    gantinya teks "Latihan ini hanya bisa dikerjakan sekali."
  - **Sembunyi:** `ResultSummary` menampilkan skor, "{benar} dari {total} benar", baris **"Benar {x} · Salah {y}"**
    (`y = wrong + unanswered`, dengan keterangan kecil "termasuk {n} tidak dijawab" bila n > 0), teks "Kunci jawaban
    tidak ditampilkan untuk latihan ini.", tombol **"Ulangi latihan"** (body `{subchapter_id, question_count}`), dan
    **tanpa** `ReviewList`.
  - "Kembali ke subbab" dan "Lihat progres" di kedua mode.
- `/progres`:
  - Semua daftar per subbab dengan judul "{bab} › {subbab}".
  - "Perlu diulang": CTA "Latihan lagi" (→ subbab) bila `can_retry`, selain itu **"Lihat pembahasan"** (→
    `/latihan/{last_attempt_id}/hasil`).
  - "Belum dicoba" berisi subbab. *Empty state* "Mulai belajar" → subbab pertama yang belum dicoba.
- `src/lib/api/errors.ts`: `friendlyMessage` untuk kode baru (§3.4).

**Ekspektasi hasil saat testing (Playwright):**
- [ ] Halaman subbab tidak punya radio "Bertahap" maupun checkbox "Pakai timer". Teks "Mode: Bertahap" dan "Tanpa
      batas waktu" (subbab waktu 0) tampil.
- [ ] Subbab *Teorema Pythagoras* (seed, 10 menit) → "Waktu: 10 menit". Player menampilkan timer. `page.clock`
      dimajukan 10 menit → submit otomatis → halaman hasil.
- [ ] Mode sembunyi (*Bentuk Aljabar*):
  - Jawab 2 benar, 1 salah, sisanya kosong → hasil menampilkan "Benar 2 · Salah {total−2}", tidak ada teks
    "Jawabanmu", "Kunci", maupun filter pembahasan.
  - "Ulangi latihan" → attempt baru. Ulangi sekali lagi → tetap bisa.
- [ ] Mode tampil (subbab lain):
  - Submit → pembahasan tampil seperti T-506 dan tidak ada tombol "Ulangi latihan".
  - Kembali ke subbab → kartu "Kamu sudah mengerjakan latihan ini" dengan tautan ke hasil yang sama, tanpa tombol
    "Mulai Latihan".
  - `page.request.post('/api/v1/attempts')` → `409`.
- [ ] `/progres`: subbab mode tampil dengan skor < 70 di "Perlu diulang" menampilkan "Lihat pembahasan". Subbab
      mode sembunyi menampilkan "Latihan lagi".
- [ ] Mobile 360 px: kartu hasil dan form mulai tanpa scroll horizontal.
- [ ] `practice.spec.ts` + `practice.helpers.ts` (helper `seedSubchapter` membuat bab + subbab dengan opsi
      `revealAnswers`/`timeLimitMinutes`) diperbarui dan hijau. `make check` hijau.

**Artefak:** `src/components/quiz/{StartPracticeForm,ResultSummary,ReviewList,QuizPlayer}.tsx`,
`src/app/(student)/latihan/**`, `src/app/(student)/progres/page.tsx`, `src/components/progress/*`,
`src/lib/api/{practice,errors}.ts`, E2E terkait

---

### [ ] T-809 · UI · Admin: tambah siswa

**Dependensi:** T-803  ·  **Kebutuhan:** #9

**Spesifikasi:**
- `/admin/siswa`: tombol **"Tambah Siswa"** (kanan atas, gaya sama dengan "Tambah Bab") → `/admin/siswa/baru`.
- `/admin/siswa/baru` (`StudentCreateForm`):
  - Nama lengkap, Email, Kelas (tombol pilihan 7/8/9, pola `RegisterForm`), **"Kata sandi awal (opsional)"**
    (`PasswordInput`, petunjuk "Kosongkan agar dibuat otomatis").
  - Checkbox wajib **"Orang tua/wali siswa sudah memberikan persetujuan penggunaan aplikasi"** dengan tautan
    `/privasi`.
  - Skema zod mencerminkan backend.
  - Tombol "Simpan siswa" (nonaktif saat request berjalan). Tautan "← Kembali ke daftar siswa".
- Sukses:
  - Ada `temporary_password` → modal (pakai ulang komponen modal reset password di `StudentDetail`) berisi "Akun
    dibuat", kata sandi sementara, tombol **Salin**, dan peringatan "Catat dan berikan ke siswa; tidak akan
    ditampilkan lagi". Tombol "Lihat detail siswa" → `/admin/siswa/{id}`.
  - Tanpa `temporary_password` → toast "Siswa ditambahkan" → `/admin/siswa/{id}`.
- Error: `EMAIL_TAKEN` → di bawah field email "Email sudah terdaftar." `VALIDATION_ERROR` → dipetakan ke field.

**Ekspektasi hasil saat testing (Playwright):**
- [ ] Admin menambah siswa (email unik, Kelas 8, kata sandi kosong, persetujuan dicentang) → modal menampilkan kata
      sandi 12 karakter. Tutup modal → kata sandi tidak bisa ditampilkan lagi.
- [ ] Context browser baru: login siswa baru dengan kata sandi itu → `/belajar` dengan badge "Kelas 8" di sidebar.
- [ ] Email yang sama → error di bawah field email.
- [ ] Persetujuan tidak dicentang → pesan validasi dan **tidak ada** request terkirim (`page.on('request')`).
- [ ] Dengan kata sandi diisi admin → tanpa modal, langsung ke detail siswa. Siswa bisa login dengan kata sandi itu.
- [ ] Mobile 360 px tanpa scroll horizontal.
- [ ] `students.spec.ts` diperbarui dan hijau. `make check` hijau.

**Artefak:** `src/app/admin/(panel)/siswa/baru/page.tsx`, `src/components/admin/{StudentCreateForm,StudentList}.tsx`,
`src/lib/validation/*`, `tests/e2e/students.spec.ts`

---

### [ ] T-810 · Test+Docs · Regresi E2E & penutupan fase

**Dependensi:** T-801 s.d. T-809

**Spesifikasi:**
- `full-flow.spec.ts` ditulis ulang:
  1. Admin membuat bab Kelas 7, lalu 2 subbab: A (waktu 0, kunci **disembunyikan**) dan B (waktu 5, kunci
     ditampilkan). Tiap subbab mendapat 3 soal Mudah/Sedang/HOTS lewat tabel "Tambah soal" (satu soal bergambar).
     Admin menerbitkan semuanya, lalu mengubah urutan subbab sehingga B di depan, lalu mengembalikannya.
  2. Admin menambah siswa lewat `/admin/siswa/baru` dan mencatat kata sandi sementara.
  3. Siswa login → sidebar → Belajar → Kelas 7 → bab → subbab A → latihan (2 benar, 1 salah) → hasil "Benar 2 ·
     Salah 1" tanpa pembahasan → "Ulangi latihan" → semua benar → skor 100.
  4. "Subbab berikutnya" → B → latihan bertimer → pembahasan tampil → tidak bisa mengulang → "Selesai bab ✓" →
     `/belajar/kelas/7`.
  5. Premium pada subbab (regresi T-604).
- `a11y.spec.ts`: tambah `/belajar/bab/{id}`, `/belajar/subbab/{id}`, `/admin/bab/{id}`, `/admin/subbab/{id}`,
  `/admin/siswa/baru`.
- `layout.spec.ts`: tambahkan halaman baru ke daftar uji 360 px.
- Dokumentasi:
  - `docs/api.md`: lengkap, `TestRoutesDocumented` hijau.
  - `docs/ADMIN_GUIDE.md`: alur bab → subbab → soal, pengaturan latihan (arti waktu 0 dan implikasi "tampilkan
    kunci"), menyusun ulang data lama (K4), menambah siswa.
  - `README.md`: struktur seed baru.
  - `database/README.md`: v7.
  - `docs/DECISIONS.md`: ADR-016 s.d. ADR-020 dan ADR untuk setiap penyimpangan.
  - `docs/PLAN.md`: §1 alur belajar, §4.4 kode error, §4.6 aturan, Lampiran A/B. Tambahkan tautan ke dokumen ini di
    bagian akhir §8.
  - `AGENTS.md`: status terbaru.
  - `docs/PROGRESS.md`: entri per task.
- Centang semua checklist di §6 dokumen ini.

**Ekspektasi hasil saat testing:**
- [ ] `make e2e-reset && make e2e` hijau **3× berturut-turut** di `chromium-desktop` dan `mobile`.
- [ ] `make check` hijau. `govulncheck` dan `pnpm audit --prod` tanpa temuan baru.
- [ ] `database/upgrade/000006_ke_000007.sql` berhasil dijalankan pada salinan DB v6 berisi data, dan
      `make migrate-status` menunjukkan versi 7.
- [ ] Build produksi dijelajahi tanpa pelanggaran CSP di konsol (halaman baru).
- [ ] `git diff --stat main...HEAD` dilampirkan di `docs/PROGRESS.md`.
- [ ] **Cek manual pemilik** (dicatat, tidak dicentang agent): alur guru lengkap di HP nyata, video asli di subbab,
      dan pengelompokan ulang data lama.

**Artefak:** `tests/e2e/*`, `docs/*`, `README.md`, `AGENTS.md`, `database/README.md`

---

## 8. Lampiran

### A. Migrasi `000007_chapters_subchapters` (diuji)

> Diuji di PostgreSQL 16.16 (sintaks standar, berlaku juga untuk 18.x) terhadap `database/schema.sql` v6 dengan data
> contoh: 4 bab lama (1 diarsipkan, 1 premium), soal, opsi, attempt, jawaban, progres. Hasil: `up` sukses,
> `down` mengembalikan data tabel `chapters` **identik** (id, judul, urutan, status, arsip, `updated_at`, premium,
> kelas), dan `up` kedua sukses. Runner migrasi menjalankan tiap file dalam satu transaksi (ADR-001).

`backend/migrations/000007_chapters_subchapters.up.sql`

```sql
-- T-801: Bab berisi beberapa Subbab (ADR-016).
-- Unit konten lama (ringkasan, video, soal, latihan) = "subbab" -> tabel `subchapters`.
-- Tabel `chapters` yang baru = Bab (induk). Setiap bab lama dibungkus 1 bab baru (judul sama).

-- 1) Unit konten lama menjadi subbab (rename metadata saja; data & FK tetap).
ALTER TABLE chapters RENAME TO subchapters;
ALTER TABLE subchapters RENAME CONSTRAINT chapters_pkey TO subchapters_pkey;
ALTER TABLE subchapters RENAME CONSTRAINT chapters_created_by_fkey TO subchapters_created_by_fkey;
ALTER TABLE subchapters RENAME CONSTRAINT chapters_title_check TO subchapters_title_check;
ALTER TABLE subchapters RENAME CONSTRAINT chapters_summary_md_check TO subchapters_summary_md_check;
ALTER TABLE subchapters RENAME CONSTRAINT chapters_youtube_video_id_check TO subchapters_youtube_video_id_check;
ALTER INDEX chapters_grade_order_idx RENAME TO subchapters_grade_order_idx;
ALTER TRIGGER chapters_set_updated_at ON subchapters RENAME TO subchapters_set_updated_at;

ALTER TABLE questions RENAME COLUMN chapter_id TO subchapter_id;
ALTER TABLE questions RENAME CONSTRAINT questions_chapter_id_fkey TO questions_subchapter_id_fkey;
ALTER INDEX questions_chapter_idx RENAME TO questions_subchapter_idx;

ALTER TABLE quiz_attempts RENAME COLUMN chapter_id TO subchapter_id;
ALTER TABLE quiz_attempts RENAME CONSTRAINT quiz_attempts_chapter_id_fkey TO quiz_attempts_subchapter_id_fkey;
ALTER INDEX quiz_attempts_user_chapter_idx RENAME TO quiz_attempts_user_subchapter_idx;

ALTER TABLE user_chapter_progress RENAME TO user_subchapter_progress;
ALTER TABLE user_subchapter_progress RENAME COLUMN chapter_id TO subchapter_id;
ALTER TABLE user_subchapter_progress RENAME CONSTRAINT user_chapter_progress_pkey TO user_subchapter_progress_pkey;
ALTER TABLE user_subchapter_progress RENAME CONSTRAINT user_chapter_progress_user_id_fkey TO user_subchapter_progress_user_id_fkey;
ALTER TABLE user_subchapter_progress RENAME CONSTRAINT user_chapter_progress_chapter_id_fkey TO user_subchapter_progress_subchapter_id_fkey;

-- 2) Bab (induk).
CREATE TABLE chapters (
  id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  grade_id       SMALLINT NOT NULL REFERENCES grades(id),
  title          TEXT NOT NULL CHECK (char_length(title) BETWEEN 3 AND 150),
  description_md TEXT NOT NULL DEFAULT '' CHECK (char_length(description_md) <= 5000),
  sort_order     INT NOT NULL DEFAULT 0,
  is_published   BOOLEAN NOT NULL DEFAULT FALSE,
  archived_at    TIMESTAMPTZ NULL,
  created_by     UUID NULL REFERENCES users(id) ON DELETE SET NULL,
  created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX chapters_grade_order_idx ON chapters(grade_id, sort_order) WHERE archived_at IS NULL;
CREATE TRIGGER chapters_set_updated_at BEFORE UPDATE ON chapters
  FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- 3) Backfill: 1 bab baru per subbab lama (id baru; pemetaan lewat kolom sementara).
ALTER TABLE chapters ADD COLUMN legacy_subchapter_id UUID;
INSERT INTO chapters (grade_id, title, sort_order, is_published, archived_at, created_by, created_at, updated_at, legacy_subchapter_id)
SELECT grade_id, title, sort_order, is_published, archived_at, created_by, created_at, updated_at, id
FROM subchapters;

ALTER TABLE subchapters ADD COLUMN chapter_id UUID NULL REFERENCES chapters(id) ON DELETE RESTRICT;
-- updated_at subbab tidak boleh ikut berubah karena backfill.
ALTER TABLE subchapters DISABLE TRIGGER subchapters_set_updated_at;
UPDATE subchapters s SET chapter_id = c.id, sort_order = 1
FROM chapters c WHERE c.legacy_subchapter_id = s.id;
ALTER TABLE subchapters ENABLE TRIGGER subchapters_set_updated_at;
ALTER TABLE subchapters ALTER COLUMN chapter_id SET NOT NULL;
ALTER TABLE chapters DROP COLUMN legacy_subchapter_id;

-- 4) Kelas kini diturunkan dari bab (ikut menghapus FK & index grade lama).
ALTER TABLE subchapters DROP COLUMN grade_id;
CREATE INDEX subchapters_chapter_order_idx ON subchapters(chapter_id, sort_order) WHERE archived_at IS NULL;

-- 5) Pengaturan latihan per subbab.
ALTER TABLE subchapters
  ADD COLUMN practice_time_limit_minutes SMALLINT NOT NULL DEFAULT 0
    CHECK (practice_time_limit_minutes BETWEEN 0 AND 180),
  ADD COLUMN reveal_answers BOOLEAN NOT NULL DEFAULT TRUE;
```

`backend/migrations/000007_chapters_subchapters.down.sql`

```sql
-- Kembali ke struktur v6. Pengelompokan bab (judul/deskripsi bab, urutan subbab) HILANG:
-- setiap subbab kembali menjadi bab tersendiri di kelas bab induknya.
ALTER TABLE subchapters ADD COLUMN grade_id SMALLINT NULL REFERENCES grades(id);
ALTER TABLE subchapters DISABLE TRIGGER subchapters_set_updated_at;
UPDATE subchapters s
SET grade_id     = x.grade_id,
    sort_order   = x.rn,
    is_published = s.is_published AND x.bab_visible,
    archived_at  = COALESCE(s.archived_at, x.bab_archived_at)
FROM (
  SELECT s2.id, c.grade_id, c.is_published AND c.archived_at IS NULL AS bab_visible, c.archived_at AS bab_archived_at,
         row_number() OVER (PARTITION BY c.grade_id ORDER BY c.sort_order, s2.sort_order, s2.created_at, s2.id) AS rn
  FROM subchapters s2 JOIN chapters c ON c.id = s2.chapter_id
) x
WHERE x.id = s.id;
ALTER TABLE subchapters ENABLE TRIGGER subchapters_set_updated_at;
ALTER TABLE subchapters ALTER COLUMN grade_id SET NOT NULL;

ALTER TABLE subchapters DROP COLUMN reveal_answers, DROP COLUMN practice_time_limit_minutes;
ALTER TABLE subchapters DROP COLUMN chapter_id;
DROP TABLE chapters;

ALTER TABLE subchapters RENAME TO chapters;
ALTER TABLE chapters RENAME CONSTRAINT subchapters_pkey TO chapters_pkey;
ALTER TABLE chapters RENAME CONSTRAINT subchapters_created_by_fkey TO chapters_created_by_fkey;
ALTER TABLE chapters RENAME CONSTRAINT subchapters_grade_id_fkey TO chapters_grade_id_fkey;
ALTER TABLE chapters RENAME CONSTRAINT subchapters_title_check TO chapters_title_check;
ALTER TABLE chapters RENAME CONSTRAINT subchapters_summary_md_check TO chapters_summary_md_check;
ALTER TABLE chapters RENAME CONSTRAINT subchapters_youtube_video_id_check TO chapters_youtube_video_id_check;
ALTER TRIGGER subchapters_set_updated_at ON chapters RENAME TO chapters_set_updated_at;
CREATE INDEX chapters_grade_order_idx ON chapters(grade_id, sort_order) WHERE archived_at IS NULL;

ALTER TABLE questions RENAME COLUMN subchapter_id TO chapter_id;
ALTER TABLE questions RENAME CONSTRAINT questions_subchapter_id_fkey TO questions_chapter_id_fkey;
ALTER INDEX questions_subchapter_idx RENAME TO questions_chapter_idx;

ALTER TABLE quiz_attempts RENAME COLUMN subchapter_id TO chapter_id;
ALTER TABLE quiz_attempts RENAME CONSTRAINT quiz_attempts_subchapter_id_fkey TO quiz_attempts_chapter_id_fkey;
ALTER INDEX quiz_attempts_user_subchapter_idx RENAME TO quiz_attempts_user_chapter_idx;

ALTER TABLE user_subchapter_progress RENAME TO user_chapter_progress;
ALTER TABLE user_chapter_progress RENAME COLUMN subchapter_id TO chapter_id;
ALTER TABLE user_chapter_progress RENAME CONSTRAINT user_subchapter_progress_pkey TO user_chapter_progress_pkey;
ALTER TABLE user_chapter_progress RENAME CONSTRAINT user_subchapter_progress_user_id_fkey TO user_chapter_progress_user_id_fkey;
ALTER TABLE user_chapter_progress RENAME CONSTRAINT user_subchapter_progress_subchapter_id_fkey TO user_chapter_progress_chapter_id_fkey;
```

### B. Query inti (diuji terhadap skema v7)

```sql
-- name: ListCatalogGrades :many
SELECT g.id, g.name, count(c.id) AS chapter_count
FROM grades g
LEFT JOIN chapters c ON c.grade_id = g.id AND c.is_published AND c.archived_at IS NULL
  AND EXISTS (SELECT 1 FROM subchapters s WHERE s.chapter_id = c.id AND s.is_published AND s.archived_at IS NULL)
GROUP BY g.id
ORDER BY g.sort_order;

-- name: ListCatalogChapters :many
-- Bab terbit satu kelas yang punya >= 1 subbab terbit. locked_count dihitung di Go dari premium_count.
SELECT c.id, c.title, c.sort_order,
       count(s.id) AS subchapter_count,
       count(s.id) FILTER (WHERE s.is_premium) AS premium_count,
       bool_or(s.youtube_video_id IS NOT NULL)::boolean AS has_video
FROM chapters c
JOIN subchapters s ON s.chapter_id = c.id AND s.is_published AND s.archived_at IS NULL
WHERE c.grade_id = $1 AND c.is_published AND c.archived_at IS NULL
GROUP BY c.id
ORDER BY c.sort_order, c.created_at, c.id;

-- name: ListCatalogSubchapters :many
-- Subbab terbit satu bab + hitungan soal terbit; sumber daftar sekaligus tetangga sebelum/sesudah.
SELECT s.id, s.title, s.sort_order, s.is_premium,
       (s.youtube_video_id IS NOT NULL)::boolean AS has_video,
       count(q.id) FILTER (WHERE q.difficulty = 'EASY') AS easy,
       count(q.id) FILTER (WHERE q.difficulty = 'MEDIUM') AS medium,
       count(q.id) FILTER (WHERE q.difficulty = 'HOTS') AS hots,
       count(q.id) AS total
FROM subchapters s
LEFT JOIN questions q ON q.subchapter_id = s.id AND q.is_published AND q.archived_at IS NULL
WHERE s.chapter_id = $1 AND s.is_published AND s.archived_at IS NULL
GROUP BY s.id
ORDER BY s.sort_order, s.created_at, s.id;

-- name: LockPracticeSlot :exec
-- Serialisasi mulai/submit latihan per (siswa, subbab) — ADR-019.
SELECT pg_advisory_xact_lock(hashtextextended(sqlc.arg(user_id)::text || '/' || sqlc.arg(subchapter_id)::text, 0));

-- name: PracticeState :one
SELECT count(*) FILTER (WHERE status = 'SUBMITTED') AS submitted,
       (array_agg(id ORDER BY started_at DESC) FILTER (WHERE status = 'IN_PROGRESS'
          AND (expires_at IS NULL OR expires_at + interval '10 seconds' >= now())))[1]::uuid AS open_attempt_id,
       COALESCE(array_agg(id) FILTER (WHERE status = 'IN_PROGRESS'
          AND expires_at + interval '10 seconds' < now()), '{}')::uuid[] AS expired_ids
FROM quiz_attempts
WHERE user_id = sqlc.arg(user_id) AND subchapter_id = sqlc.arg(subchapter_id);
```

> `PracticeState` memakai definisi kedaluwarsa yang **sama** dengan `LockAttemptForUpdate` (toleransi 10 detik).
> Bila sqlc kesulitan menebak tipe `array_agg(...)[1]`, pecah menjadi dua query sederhana dan catat di PROGRESS.

### C. Kontrak API (lama → baru)

**Admin — Bab** (makna `/admin/chapters` **berubah**: dulu unit konten, sekarang bab)

| Method | Path | Body / query → respons |
|---|---|---|
| GET | `/api/v1/admin/chapters` | `?grade_id&q&status` → `[bab]` |
| POST | `/api/v1/admin/chapters` | `{grade_id, title, description_md?}` → `201` draf, urutan akhir |
| GET | `/api/v1/admin/chapters/{id}` | `bab` |
| PUT | `/api/v1/admin/chapters/{id}` | `{grade_id, title, description_md}`; pindah kelas → urutan akhir |
| PATCH | `/api/v1/admin/chapters/{id}/publish` | `{is_published}`; `422 PUBLISH_REQUIREMENTS_NOT_MET` |
| PUT | `/api/v1/admin/chapters/reorder` | `{grade_id, chapter_ids}` → `204` |
| DELETE | `/api/v1/admin/chapters/{id}` | arsip → `204` |
| POST | `/api/v1/admin/chapters/{id}/restore` | draf, urutan akhir → `200` |

`bab` = `{id, grade_id, title, description_md, sort_order, is_published, archived_at, subchapter_counts:{total, published}, created_at, updated_at}`

**Admin — Subbab** (baru)

| Method | Path | Body / query → respons |
|---|---|---|
| GET | `/api/v1/admin/subchapters` | `?chapter_id&grade_id&q&status` → `[subbab]` |
| POST | `/api/v1/admin/subchapters` | `{chapter_id, title, summary_md, youtube_input?, is_premium?, practice_time_limit_minutes?, reveal_answers?}` → `201` |
| GET | `/api/v1/admin/subchapters/{id}` | `subbab` |
| PUT | `/api/v1/admin/subchapters/{id}` | body sama; field opsional yang tidak dikirim = nilai lama |
| PATCH | `/api/v1/admin/subchapters/{id}/publish` | `{is_published}` |
| PUT | `/api/v1/admin/subchapters/reorder` | `{chapter_id, subchapter_ids}` → `204` |
| DELETE | `/api/v1/admin/subchapters/{id}` | arsip → `204` |
| POST | `/api/v1/admin/subchapters/{id}/restore` | → `200` |

`subbab` = `{id, chapter_id, chapter_title, grade_id, title, summary_md, youtube_video_id, sort_order, is_published, is_premium, practice_time_limit_minutes, reveal_answers, archived_at, question_counts:{total, published, by_difficulty}, created_at, updated_at}`

**Admin — Soal, Statistik, Siswa**

| Endpoint | Perubahan |
|---|---|
| `POST/PUT /admin/questions[/{id}]` | `chapter_id` → **`subchapter_id`** |
| `GET /admin/questions` | filter `grade_id`, `chapter_id` (bab), `subchapter_id`. Item + `subchapter_id`, `subchapter_title`, `chapter_id`, `chapter_title` |
| `GET /admin/questions/{id}` | `chapter_id` → `subchapter_id` (+ `chapter_id` bab, hanya baca) |
| `GET /admin/stats` | `chapters` = bab; + `subchapters:{published, draft}`; `hardest_questions[]` + `subchapter_title` |
| `GET /admin/students/{id}` | item progres/attempt: `subchapter_title`, `chapter_title` |
| `POST /admin/students` (T-803) | `{name, email, grade_level, password?, guardian_consent}` → `201 {student, temporary_password}` |

**Katalog siswa**

| Method | Path | Respons |
|---|---|---|
| GET | `/api/v1/grades` | `[{id, name, chapter_count}]` (bab tampil) |
| GET | `/api/v1/grades/{gradeId}/chapters` | `[{id, title, sort_order, subchapter_count, has_video, locked_count}]` |
| GET | `/api/v1/chapters/{id}` | `{id, grade_id, grade_name, title, description_md, subchapters:[{id, title, sort_order, has_video, is_premium, locked, question_counts}]}` |
| GET | `/api/v1/subchapters/{id}` | `{id, chapter:{id,title}, grade_id, grade_name, title, summary_md, youtube_video_id, is_premium, locked, question_counts, position, total_in_chapter, prev_subchapter, next_subchapter, practice:{time_limit_minutes, reveal_answers, can_start, last_attempt}}` (`can_start`, `last_attempt` sejak T-802) |

**Latihan & progres**

| Endpoint | T-801 (rename) | T-802 (aturan) |
|---|---|---|
| `POST /attempts` | `{subchapter_id, difficulty_mode, question_count?, timed?}` | `{subchapter_id, question_count?, difficulty_mode?=MIXED}`; `timed` → `400`; `409 RETRY_NOT_ALLOWED` / `ATTEMPT_IN_PROGRESS` |
| `GET /attempts/{id}` | `chapter` → `subchapter:{id, title, chapter_id, chapter_title, grade_id}` | + `reveal_answers` |
| `GET /attempts/{id}/review` | `chapter` → `subchapter:{…, youtube_video_id}` | + `answers_revealed`, `attempt.wrong_count`, `attempt.unanswered_count`; `items:[]` bila tersembunyi |
| `GET /me/attempts/active` | `?subchapter_id=` | — |
| `GET /me/attempts` | `?subchapter_id=`; item `subchapter_id, subchapter_title, chapter_title` | — |
| `GET /me/progress` | `subchapters[]`, `needs_review[]`, `not_started[]` berbasis subbab | + `can_retry`, `last_attempt_id` |

### D. Perubahan teks UI & dampak E2E

| Lokasi | Lama | Baru |
|---|---|---|
| Form konten admin (checkbox) | "Bab premium" | "Subbab premium" (form subbab) |
| Form soal (combobox) | "Bab" | "Subbab" |
| Form mulai latihan | radio "Bertahap/Mudah/Sedang/HOTS", checkbox "Pakai timer (… menit)" | teks "Mode: Bertahap (Mudah → Sedang → HOTS)", "Waktu: n menit" / "Tanpa batas waktu" |
| Halaman hasil | "Kembali ke bab" | "Kembali ke subbab" |
| Halaman hasil (mode tampil) | tombol "Ulangi latihan" | teks "Latihan ini hanya bisa dikerjakan sekali." |
| Halaman hasil (mode sembunyi) | — | "Benar x · Salah y", "Kunci jawaban tidak ditampilkan untuk latihan ini." |
| Navigasi bawah konten | `aria-label="Navigasi bab"` | `aria-label="Navigasi subbab"` + tombol "Selesai bab ✓" |
| Dasbor admin | "Bab terbit / draf" | tetap + kartu baru "Subbab terbit / draf" |
| Baru | — | "Kembali ke daftar kelas", "Kembali ke daftar bab", "Kembali ke bab {judul}", "Mulai belajar", "Lanjutkan", "Subbab n dari m", "Tambah Subbab", "Tambah soal", "Soal di subbab ini", "Pengaturan latihan", "Tambah Siswa" |

**Spec E2E yang wajib diperbarui:** `admin.spec.ts` (T-805), `questions.spec.ts` / `bugs.spec.ts` BUG-001 /
`premium.spec.ts` (T-806), `catalog.spec.ts` / `chapter.spec.ts` / `bugs.spec.ts` BUG-002 / `a11y.spec.ts` /
`layout.spec.ts` (T-804, T-807), `practice.spec.ts` / `practice.helpers.ts` (T-808), `students.spec.ts` (T-809),
`full-flow.spec.ts` (T-810). `auth.spec.ts`, `landing.spec.ts`, `smoke.spec.ts` harus tetap hijau tanpa perubahan
berarti.

### E. Risiko, deploy & rollback

| Risiko | Mitigasi |
|---|---|
| Id bab dan id subbab tertukar di kode | Nama field eksplisit (`chapter_id` = bab, `subchapter_id` = subbab). Bab hasil backfill sengaja diberi **id baru** (bukan id subbab) agar test yang menukar keduanya gagal. Test membuat data lewat API, bukan hanya mengandalkan seed. |
| Kontrak API *breaking* saat deploy | Migrasi, backend, dan frontend **satu rilis**. Urutan compose produksi yang ada (`migrate` → `backend` → `frontend`) sudah benar. |
| Attempt berjalan saat deploy | Tidak terpengaruh: id subbab = id bab lama, dan `expires_at` tidak diubah. |
| Siswa tidak bisa mengulang setelah migrasi (K1 = Ya) | Konfirmasi K1. Guru bisa mematikan "Tampilkan kunci" per subbab. |
| *Rollback* | **Backup dulu** (`make backup`) sebelum migrasi di produksi. `make migrate-down N=1` mengembalikan struktur v6 tanpa kehilangan subbab, soal, atau latihan, tetapi judul/deskripsi bab, urutan subbab, dan pengaturan latihan **hilang**. Subbab di bab yang draf/diarsipkan kembali sebagai bab draf/diarsipkan. Rollback kode: image tag sebelumnya (`docs/DEPLOY.md`). |
| Advisory lock memperlambat | Lock per (siswa, subbab) hanya di mulai/submit mode tampil. Dampaknya bisa diabaikan untuk 1 instance. Uji dengan k6 yang ada bila perlu. |

### F. Backlog (di luar Fase 8)

| Prioritas | Item |
|---|---|
| Tinggi | Wajib ganti kata sandi saat login pertama untuk akun buatan admin |
| Tinggi | Impor siswa massal (CSV) |
| Sedang | Status "bab tuntas" (semua subbab dikerjakan) + lencana di kartu bab (K3) |
| Sedang | Jumlah soal per latihan diatur guru (K2) |
| Sedang | Admin membuka kembali kesempatan mengulang untuk siswa tertentu (mode tampil) |
| Sedang | Urutan soal manual di dalam subbab |
| Rendah | Peran `TEACHER` terpisah dari `ADMIN` (K6) |
