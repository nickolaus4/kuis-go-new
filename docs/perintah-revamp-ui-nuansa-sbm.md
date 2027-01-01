# Perintah Revamp UI MathSMP — Nuansa sbm.sch.id

> Command siap pakai untuk AI agent. Dibuat 1 Januari 2027.
> Sumber nuansa: https://sbm.sch.id/ dan https://sbm.sch.id/smp-sbm-petojo/
> Palet diambil langsung dari render halaman (sampling piksel), bukan dari brand guideline resmi — konfirmasi ke pemilik merek bila ada panduan resmi.

## Ringkasan nuansa sumber

| Aspek                       | Temuan                                                                              |
| --------------------------- | ----------------------------------------------------------------------------------- |
| Biru utama                  | `#3161B3`                                                                           |
| Emas / mustard              | `#BFB361`                                                                           |
| Navy (overlay hero, footer) | `#060A49`                                                                           |
| Latar                       | Putih + abu kebiruan `#F5F6FA`                                                      |
| Nav                         | Tengah, bold, dropdown pada Tentang/Unit/Informasi/Galeri                           |
| Hero                        | Foto + overlay navy pekat, judul putih besar rata tengah                            |
| Ritme section               | Judul tengah → grid kartu                                                           |
| Kartu                       | Gambar atas + judul tebal + tagline 1 baris + link "Selengkapnya"                   |
| Elemen lain                 | Baris statistik angka besar, kartu testimoni (nama + peran), carousel, footer gelap |

## Dua pagar teknis yang wajib dipatuhi

1. **CSP di T-701 mengunci aset.** `font-src 'self' data:` dan `img-src 'self' data: blob: https://i.ytimg.com`. Font tetap dari paket npm `@fontsource-variable` (ADR-002), dan nuansa fotografis situs SBM harus dicapai lewat gradien/bentuk/SVG inline, bukan foto dari CDN.
2. **Suite E2E meng-assert teks UI.** String seperti "Kelasmu", "Soal 1 dari 5", "Jawabanmu", "Kunci", "Perlu diulang" dipakai sebagai asersi di T-505/T-506/T-702. Copy tidak boleh diubah saat restyle.

---

## Command

```
Lakukan revamp VISUAL pada frontend MathSMP agar bernuansa seperti sbm.sch.id
(Sekolah Bunda Mulia): institusional, hangat, rapi, dengan identitas biru–emas.

Ini pekerjaan STYLING SAJA. Logika bisnis, kontrak API, dan perilaku aplikasi
tidak boleh berubah sama sekali.

============================================================
1. ZONA TERLARANG — jangan diubah sebaris pun
============================================================
- Seluruh folder backend/
- frontend/src/lib/api/** , frontend/src/lib/auth/** , frontend/src/proxy.ts
- frontend/src/lib/validation/** (skema zod)
- frontend/src/lib/youtube.ts dan testdata/youtube_cases.json
- Konfigurasi plugin di MathContent: TANPA rehype-raw, KaTeX trust:false,
  allowlist gambar hanya src berawalan /api/v1/media/
- Pola facade YouTubeEmbed dan URL youtube-nocookie.com
- Semua path endpoint, struktur route, dan nama file halaman
- Pembagian Server/Client Component, batas <Suspense>, dan cara fetch data
- SELURUH TEKS UI (label, judul, pesan error, teks tombol). E2E meng-assert
  string seperti "Kelasmu", "Soal 1 dari 5", "Jawabanmu", "Kunci",
  "Perlu diulang", "2 soal belum dijawab". Mengubah copy = test merah.

Boleh diubah: className Tailwind, struktur markup presentasional (wrapper,
grid, urutan visual), @theme di globals.css, dan komponen di
src/components/{ui,layout,catalog,quiz,progress,content,admin}.

============================================================
2. DESIGN TOKEN — tulis di frontend/src/app/globals.css (@theme, Tailwind v4)
============================================================
PERTAHANKAN nama token yang sudah dipakai komponen (primary, success, danger,
warning, neutral). Ganti NILAINYA saja, lalu tambahkan token baru di bawah.

Biru utama (primary), diturunkan dari #3161B3:
  50 #EFF4FB | 100 #DBE6F6 | 200 #BCCFED | 300 #8FB0E0 | 400 #5C89CF
  500 #3161B3 | 600 #2A53A0 | 700 #244586 | 800 #1D376A | 900 #142547

Navy (hero overlay, footer, header gelap):
  --color-brand-navy: #0B1149

Emas aksen:
  50 #FAF8EE | 100 #F3EFD6 | 200 #E6DFAE | 300 #D5CB86
  500 #BFB361 | 600 #A2964B | 700 #7E743A

Netral / permukaan:
  --color-surface: #F5F6FA   (latar halaman)
  --color-card: #FFFFFF

Radius & bayangan:
  --radius-card: 1rem ; --radius-btn: 0.75rem
  --shadow-card: 0 1px 2px rgb(11 17 73 / .06), 0 8px 24px rgb(11 17 73 / .08)

Font: TETAP Plus Jakarta Sans dari paket @fontsource-variable (ADR-002).
JANGAN memuat Google Fonts via CDN — melanggar CSP font-src di T-701.
Naikkan bobot heading ke 700/800 dengan tracking -0.02em agar menyerupai
heading tebal di situs SBM.

============================================================
3. ATURAN PENERAPAN
============================================================
a. Aksen emas HANYA untuk elemen non-teks atau teks besar: garis bawah judul
   section, border kartu aktif, badge premium, ikon. JANGAN untuk teks kecil
   di atas putih — kontrasnya gagal AA.
b. Hero: gunakan gradien biru→navy (bukan foto eksternal). Judul putih tebal
   rata tengah, subjudul max-w-2xl, dua CTA.
c. Ritme section: judul tengah + garis emas pendek di bawahnya + subjudul,
   lalu grid kartu. Terapkan di landing, /belajar, /belajar/kelas/[grade].
d. Kartu (bab, kelas, statistik): latar putih, radius-card, shadow-card,
   border neutral tipis, hover mengangkat halus (hindari animasi berat —
   target pengguna HP spesifikasi rendah).
e. Dasbor /progres: baris stat bergaya angka besar seperti baris statistik
   SBM (angka tebal + label kecil di bawahnya).
f. Header: latar navy solid, logo kiri, nav tengah/kanan, drawer di mobile.
   Footer: navy, tiga kolom, teks terang.
g. Player latihan (/latihan/[attemptId]): jaga agar tetap tenang dan
   fungsional. Opsi jawaban tetap kartu radio besar, tinggi minimal 44px,
   selebar layar di mobile. Jangan menambah dekorasi yang mengganggu fokus.
h. Semua status benar/salah harus tetap dibedakan oleh ikon + teks, bukan
   hanya warna (asersi E2E T-506 bergantung pada ini).

============================================================
4. BATASAN TEKNIS
============================================================
- Dilarang menambah dependensi baru (UI kit, animasi, ikon) tanpa mencatat
  alasannya sebagai ADR di docs/DECISIONS.md. Utamakan Tailwind murni + SVG
  inline.
- Dilarang memuat aset dari domain luar. CSP produksi hanya mengizinkan
  'self', data:, blob:, dan https://i.ytimg.com.
- Tidak ada perubahan pada next.config.ts kecuali benar-benar wajib; jika
  terpaksa, jangan longgarkan CSP.

============================================================
5. CARA KERJA
============================================================
Kerjakan bertahap, satu commit per tahap, jangan sekaligus:
  Tahap 1 — token di globals.css + komponen src/components/ui/*
  Tahap 2 — layout (PublicShell, StudentShell, AdminShell) + landing page
  Tahap 3 — halaman siswa (katalog, bab, player, hasil, progres)
  Tahap 4 — panel admin (prioritas keterbacaan tabel, bukan dekorasi)
Setelah tiap tahap, jalankan `make check`.
Format commit: style(T-UI-0n): ringkasan

============================================================
6. DEFINITION OF DONE
============================================================
- [ ] `make check` hijau (lint, typecheck, unit test backend + frontend)
- [ ] `pnpm e2e` hijau di project chromium-desktop DAN mobile
- [ ] axe: 0 pelanggaran serious/critical di halaman yang diuji T-701
- [ ] Di lebar 360px, documentElement.scrollWidth <= window.innerWidth pada
      landing, /belajar, halaman bab, player, dan /hasil
- [ ] Semua target sentuh >= 44x44 px, ring focus-visible terlihat jelas
- [ ] Kontras teks utama memenuhi WCAG AA
- [ ] `git diff --stat` TIDAK memuat satu pun file dari Zona Terlarang di
      bagian 1 — lampirkan output ini di docs/PROGRESS.md
- [ ] Build produksi dijelajahi di browser tanpa pelanggaran CSP di konsol
- [ ] Catat palet final dan alasan pemilihannya sebagai ADR baru di
      docs/DECISIONS.md
```
