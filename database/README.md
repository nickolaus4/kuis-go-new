# SQL siap pakai

File di folder ini memungkinkan Anda menyiapkan database **tanpa Go** (cukup `psql` atau Docker).
`schema.sql`, `rollback.sql`, dan `upgrade/*` **dibuat otomatis** dari `backend/migrations`
(`make db-export`), sehingga hasilnya identik dengan `make migrate-up` — termasuk pengisian tabel
`schema_migrations`, jadi Anda tetap bisa memakai `make migrate-up` setelahnya.

| File | Kapan dipakai | Hasil |
|---|---|---|
| `schema.sql` | Database **kosong** (baru) | Skema lengkap s.d. versi terbaru (saat ini **v7**) |
| `upgrade/000001_ke_000002.sql` | Database dari **Fase 0** (versi 1, sudah `make migrate-up` sebelumnya) | Menambah tabel `users` & `sessions` → versi 2 |
| `upgrade/000002_ke_000003.sql` | Database versi 2 | Tabel `grades` & `chapters` |
| `upgrade/000003_ke_000004.sql` | Database versi 3 | Tabel media, soal, opsi |
| `upgrade/000004_ke_000005.sql` | Database versi 4 | Tabel latihan & progres |
| `upgrade/000005_ke_000006.sql` | Database versi 5 | Bab premium & tabel `premium_grants` |
| `upgrade/000006_ke_000007.sql` | Database versi 6 | Bab berisi Subbab (data lama dipindahkan) |
| `seed_dev.sql` | Setelah skema terpasang, **khusus development** | Akun contoh (lihat di bawah) |
| `rollback.sql` | Ingin mengosongkan database (development) | **Menghapus semua tabel & data aplikasi** |

Setiap file berjalan dalam satu transaksi dan **memeriksa versi database dulu**. Jika versinya
tidak cocok (mis. menjalankan `schema.sql` pada database yang sudah berisi), file berhenti dengan
pesan error tanpa mengubah apa pun.

## Cara menjalankan

### A. Lewat Docker (tidak perlu psql di komputer)

```bash
make infra-up                                   # PostgreSQL harus berjalan
make db-apply FILE=database/schema.sql          # database baru
# atau, jika database Anda masih versi 1 (Fase 0):
make db-apply FILE=database/upgrade/000001_ke_000002.sql

make db-seed-dev                                # akun contoh (opsional)
make migrate-status                             # cek: versi database 2
```

### B. Dengan psql lokal

```bash
psql "postgres://mathsmp:ganti_password_dev@127.0.0.1:5432/mathsmp" -v ON_ERROR_STOP=1 -f database/schema.sql
psql "postgres://mathsmp:ganti_password_dev@127.0.0.1:5432/mathsmp" -v ON_ERROR_STOP=1 -f database/seed_dev.sql
```

Sesuaikan user/password/nama database dengan `.env` Anda.

### C. Tanpa Docker (PostgreSQL terpasang langsung)

```bash
createuser -P mathsmp                # isi password sesuai .env
createdb -O mathsmp mathsmp
createdb -O mathsmp mathsmp_test     # untuk test integrasi backend
psql -U mathsmp -d mathsmp -v ON_ERROR_STOP=1 -f database/schema.sql
```

Cek versi tanpa Go: `psql ... -c "SELECT * FROM schema_migrations"`.

## Akun contoh (`seed_dev.sql`)

| Email | Password | Peran |
|---|---|---|
| `admin@mathsmp.test` | `AdminDev123!` | ADMIN |
| `siswa7@mathsmp.test` | `SiswaDev123` | Siswa kelas 7 |
| `siswa8@mathsmp.test` | `SiswaDev123` | Siswa kelas 8 |

Password di-hash bcrypt (cost 12) lewat ekstensi `pgcrypto` — kompatibel dengan backend.
Aman dijalankan berulang. **Jangan** dipakai di produksi; buat admin produksi dengan
`make admin-create NAME="..." EMAIL=...`.

## Database test

Database `mathsmp_test` **tidak perlu** diisi manual: test backend mengosongkan dan memigrasinya
sendiri setiap kali dijalankan.
