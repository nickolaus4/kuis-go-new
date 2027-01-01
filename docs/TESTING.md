# Panduan Uji Manual MathSMP

Persiapan: ikuti `RUNBOOK.md`, jalankan `seed dev`, buka http://localhost:3000.
Pakai dua jendela: biasa untuk guru, incognito untuk siswa.

- Peran hanya `ADMIN` (guru) dan `STUDENT`. Guru = admin.
- Tidak ada fitur "klaim". "Siswa klaim" diartikan **klaim Premium**: siswa menghubungi admin,
  lalu admin mengaktifkan (bagian F).

## A. Akun dan login

| ID | Langkah | Hasil yang diharapkan |
|---|---|---|
| A1 | `/daftar`: nama, email baru, Kelas, password 8+ dua kali, centang persetujuan, **Buat akun** | Masuk ke `/belajar`, badge kelas tampil |
| A2 | Daftar dengan email yang sama | "Email sudah terdaftar." dan tautan masuk |
| A3 | Daftar dengan password < 8, konfirmasi beda, tanpa centang | Error per kolom, akun tidak dibuat |
| A4 | **Keluar**, lalu login di `/masuk` | Kembali ke `/belajar` |
| A5 | Login dengan password salah | "Email atau kata sandi salah." |
| A6 | `/admin/masuk` dengan akun admin | Masuk ke Dasbor |
| A7 | `/admin/masuk` dengan akun siswa | "Akun ini bukan akun admin." |
| A8 | Buat guru baru lewat CLI (`admin create`), login | Berhasil masuk panel admin |
| A9 | Tanpa login buka `/belajar` dan `/admin` | Dialihkan ke `/masuk` dan `/admin/masuk` |
| A10 | Login siswa, buka `/admin` | Dialihkan ke `/belajar` |
| A11 | Sudah login, buka `/masuk` | Dialihkan ke beranda sesuai peran |
| A12 | `/akun`: ubah nama/kelas, **Simpan profil** | Header ikut berubah |
| A13 | `/akun`: ganti kata sandi (lama salah, lalu benar) | Salah: error. Benar: "Kata sandi diganti."; sesi di perangkat lain berakhir |
| A14 | Guru ganti password: buka `/akun` lewat URL (tidak ada menu di panel), atau CLI `admin reset-password` | Password lama ditolak, baru diterima |

Uji A5 jangan lebih dari 4 kali per email (lihat H1).

## B. Guru: bab

| ID | Langkah | Hasil yang diharapkan |
|---|---|---|
| B1 | **Bab** > **Tambah Bab**: Kelas 7, judul, ringkasan dengan rumus `$x^2$`, simpan | Tersimpan sebagai Draf, rumus tampil di pratinjau |
| B2 | Terbitkan bab dengan ringkasan < 20 karakter | Ditolak: syarat terbit belum terpenuhi |
| B3 | Lengkapi ringkasan, **Terbitkan** | Status Terbit; tampil di akun siswa |
| B4 | Isi link YouTube valid, lalu link ngawur | Valid: video tampil. Ngawur: error |
| B5 | Tombol ▲ ▼, **Simpan urutan** | Urutan sama di sisi siswa |
| B6 | **Batalkan terbit** | Hilang dari sisi siswa |
| B7 | **Arsipkan**, filter Diarsipkan, **Pulihkan** | Hilang, lalu kembali sebagai Draf |
| B8 | Cari judul; filter status; ganti kelas | Daftar sesuai filter |

## C. Guru: soal

| ID | Langkah | Hasil yang diharapkan |
|---|---|---|
| C1 | **Soal** > **Tambah Soal**: bab, tingkat, teks, opsi, pilih Kunci, pembahasan, **Simpan & terbitkan** | "Soal diterbitkan" |
| C2 | Terbitkan tanpa pembahasan | Ditolak |
| C3 | Tanpa kunci, atau opsi kosong | Error; jumlah opsi 2 sampai 5 |
| C4 | Tulis rumus rusak `$\frac{1}{$` | Peringatan rumus; terbit nonaktif, draf bisa disimpan |
| C5 | Unggah gambar PNG/JPG/WEBP | Tampil di pratinjau dan di soal siswa |
| C6 | Unggah file > 5 MB atau PDF | Ditolak |
| C7 | Isi link video pembahasan | Video tampil di pembahasan siswa |
| C8 | **Simpan & buat soal baru** | Form kosong, bab dan tingkat tetap |
| C9 | Arsipkan lalu pulihkan soal | Kembali sebagai Draf |
| C10 | Filter kelas, bab, tingkat, status; cari teks | Daftar sesuai filter |
| C11 | Setelah siswa menjawab, hapus opsi yang dipilihnya | Ditolak (opsi sudah dipakai) |

Untuk D, siapkan bab terbit dengan minimal 5 soal terbit.

## D. Siswa: belajar dan latihan

| ID | Langkah | Hasil yang diharapkan |
|---|---|---|
| D1 | `/belajar`: pilih kelas, cari judul, centang **Punya video** | Hanya bab terbit yang cocok |
| D2 | Buka bab | Ringkasan Kilat, video, jumlah soal, navigasi bab |
| D3 | Pilih mode dan jumlah soal, **Mulai Latihan** | Soal sesuai pilihan; mode tanpa soal nonaktif |
| D4 | Jawab 3 soal, muat ulang (F5) | Jawaban tetap ada |
| D5 | Keluar, buka bab lagi, **Lanjutkan** | Latihan yang sama |
| D6 | Panah kiri/kanan dan tombol A-D | Pindah soal dan memilih jawaban |
| D7 | DevTools > Network > Offline, pilih jawaban; online, **Coba lagi** | "Gagal menyimpan", lalu "Tersimpan" |
| D8 | **Kumpulkan** dengan soal kosong | Konfirmasi, lalu halaman hasil |
| D9 | Lihat hasil, pakai filter pembahasan | Skor = benar / total x 100; kunci dan pembahasan tampil |
| D10 | Tombol Kembali browser | Dialihkan ke hasil, jawaban tidak bisa diubah |
| D11 | Latihan dengan timer (5 soal = 7,5 menit), tunggu habis | Dikumpulkan otomatis |
| D12 | **Ulangi latihan** | Latihan baru |
| D13 | `/progres` | Ringkasan, riwayat, "Perlu diulang" (skor terakhir < 70), "Belum dicoba" |
| D14 | Siswa lain membuka URL latihan siswa pertama | Halaman tidak ditemukan |

## E. Guru: dasbor dan siswa

| ID | Langkah | Hasil yang diharapkan |
|---|---|---|
| E1 | Dasbor | Angka sesuai data; "Soal tersulit" muncul setelah minimal 5 jawaban per soal |
| E2 | **Siswa**: cari, filter kelas dan status | Daftar sesuai |
| E3 | Buka detail siswa | Progres dan riwayat latihan |
| E4 | Ubah kelas siswa | Badge siswa berubah setelah muat ulang |
| E5 | **Nonaktifkan** | Sesi siswa berakhir; login: "Akun dinonaktifkan. Hubungi admin." |
| E6 | **Aktifkan** | Siswa bisa login lagi |
| E7 | **Reset password** | Password sementara tampil sekali; yang lama ditolak |

## F. Premium (klaim oleh siswa)

| ID | Langkah | Hasil yang diharapkan |
|---|---|---|
| F1 | Guru: edit bab, centang **Bab premium**, simpan | Badge Premium |
| F2 | Siswa gratis buka bab itu | Terkunci, tanpa ringkasan/video/latihan |
| F3 | **Buka akses Premium** > **Hubungi admin** | Halaman "Belum premium"; tautan dari `NEXT_PUBLIC_CONTACT_URL` |
| F4 | Guru: detail siswa, durasi, catatan, **Aktifkan Premium** | Riwayat premium bertambah |
| F5 | Siswa muat ulang | Badge Premium, bab terbuka, `/premium` menampilkan tanggal berakhir |
| F6 | Aktifkan lagi | Masa berlaku menumpuk |
| F7 | **Cabut** semua grant aktif | Bab terkunci; latihan yang sedang berjalan tetap bisa diselesaikan |

## G. Data tetap ada setelah restart

1. Catat jumlah bab, soal, siswa; pastikan ada soal bergambar.
2. Jalankan `down` lalu `up -d --wait` (lihat `RUNBOOK.md`). **Jangan pakai `-v`.**
3. Login lagi: jumlah sama, gambar tampil, riwayat latihan ada.

## H. Batas keamanan (uji terakhir)

| ID | Langkah | Hasil yang diharapkan |
|---|---|---|
| H1 | Salah password 6 kali pada email uji | `RATE_LIMITED`, pulih setelah 15 menit |
| H2 | Lebih dari 10 login per menit (mode Docker) | `RATE_LIMITED`, pulih sekitar 1 menit |

## Tampilan HP

DevTools > mode perangkat: ulangi A1, D3, D8. Menu bisa dibuka, tanpa geser horizontal.
