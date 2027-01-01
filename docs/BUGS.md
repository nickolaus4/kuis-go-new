# Backlog Error

Status: `Open` → `In Progress` → `Fixed` (lulus test otomatis) → `Closed` (dicek manual pemilik).

| ID | Tanggal | Area | Ringkasan | Status |
|---|---|---|---|---|
| BUG-001 | 2027-01-01 | Admin `/admin/soal` | Fitur cari tidak berfungsi | Fixed |
| BUG-002 | 2027-01-01 | Siswa, halaman bab | Video tetap berputar di background setelah ganti bab | Fixed |

## BUG-001 · Cari soal admin

- **Langkah:** login admin, buka `/admin/soal`, ketik di kotak cari.
- **Diharapkan:** daftar tersaring. **Aktual:** daftar tidak berubah.
- **Penyebab:** pencarian hanya jalan saat Enter, berbeda dengan cari bab yang langsung menyaring.
  API dan query tidak bermasalah.
- **Perbaikan:** `QuestionList.tsx` menyaring saat mengetik.
- **Batasan:** yang dicari hanya teks soal, bukan judul bab (pakai filter Bab).
- **Test:** `bugs.spec.ts` BUG-001, desktop + mobile lulus.

## BUG-002 · Video tetap berputar

- **Langkah:** login siswa, buka bab bervideo, putar video, pindah bab.
- **Diharapkan:** video berhenti. **Aktual:** suara/video tetap jalan.
- **Penyebab:** Cache Components menyembunyikan halaman lama (`<Activity>`), iframe tidak dilepas.
- **Perbaikan:** `YouTubeEmbed.tsx` melepas iframe saat halaman disembunyikan (berlaku untuk semua
  pemakaian komponen). Saat kembali, tampil tombol putar; video mulai dari awal.
- **Test:** `bugs.spec.ts` BUG-002, desktop + mobile lulus (YouTube diganti placeholder).
