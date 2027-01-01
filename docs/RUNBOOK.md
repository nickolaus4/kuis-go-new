# Menjalankan, Mematikan, dan Menyalakan Ulang MathSMP (Windows PowerShell)

Semua perintah dijalankan dari folder root proyek. Tidak butuh `make`.

## Data aman atau hilang?

| Tindakan | Data |
|---|---|
| `down`, `stop`, `restart`, `up -d --build`, restart komputer | **Aman** (tersimpan di volume `mathsmp_pg_data` dan `mathsmp_seaweed_data`) |
| `down -v`, `docker volume rm`, `docker volume prune -a`, "Clean / Purge data" di Docker Desktop, `make infra-reset` | **HILANG permanen** |
| `manage seed reset`, `make e2e-reset` | **Semua isi database dihapus** |
| `manage seed dev` diulang | Akun contoh kembali ke password awal; perubahan pada bab/soal contoh **tertimpa**. Data buatan sendiri tetap |

## Persiapan (sekali saja)

1. Jalankan Docker Desktop.
2. Buat `.env` bila belum ada: `Copy-Item .env.example .env`, lalu ganti password dan kunci S3.
   Jangan menimpa `.env` lama. Password PostgreSQL dipakai saat volume pertama dibuat.
3. Buat `infra\seaweedfs\s3.json` bila belum ada (atau setelah mengganti kunci S3):

```powershell
$e=@{}; Get-Content .env | Where-Object { $_ -match '^\s*(S3_\w+)=(.*)$' } | ForEach-Object { $e[$Matches[1]]=$Matches[2].Trim().Trim('"',"'") }
@{identities=@(@{name='app';credentials=@(@{accessKey=$e.S3_ACCESS_KEY;secretKey=$e.S3_SECRET_KEY});actions=@('Admin','Read','Write','List','Tagging')})} |
  ConvertTo-Json -Depth 5 | Set-Content -Encoding ascii infra\seaweedfs\s3.json
```

## Mode A: semua di Docker (paling mudah)

```powershell
# Nyalakan (migrasi database otomatis). Pakai juga setelah kode berubah.
docker compose --env-file .env -f infra/docker-compose.yml --profile app up -d --build --wait

# Status dan log
docker compose --env-file .env -f infra/docker-compose.yml --profile app ps
docker compose --env-file .env -f infra/docker-compose.yml --profile app logs -f --tail=100

# Matikan (data aman)
docker compose --env-file .env -f infra/docker-compose.yml --profile app down

# Nyalakan ulang tanpa build
docker compose --env-file .env -f infra/docker-compose.yml --profile app up -d --wait

# Restart satu layanan (tidak membaca ulang .env; untuk itu pakai `up -d`)
docker compose --env-file .env -f infra/docker-compose.yml restart backend
```

Catatan: batas login/daftar per IP mengikuti `AUTH_RATE_LIMIT_PER_MINUTE` di `.env` (bawaan 10 bila
kosong). Setelah mengubahnya, jalankan `up -d` lagi.

Panduan ini untuk development. Server produksi: [DEPLOY.md](DEPLOY.md). Backup & restore produksi
(database **dan** gambar): [BACKUP.md](BACKUP.md).

## Mode B: database di Docker, aplikasi di komputer (untuk coding)

Butuh Go dan Node. Jangan jalankan bersamaan dengan Mode A (port 3000 dan 8080 bentrok).

```powershell
docker compose --env-file .env -f infra/docker-compose.yml --profile app stop frontend backend
docker compose --env-file .env -f infra/docker-compose.yml up -d --wait postgres seaweedfs
```

Muat `.env` di **setiap** terminal baru:

```powershell
Get-Content .env | Where-Object { $_ -match '^\s*[A-Z_0-9]+=' } | ForEach-Object { $k,$v = $_ -split '=',2; Set-Item "env:$($k.Trim())" $v.Trim() }
```

```powershell
# Terminal 1
cd backend; go run ./cmd/manage migrate up; go run ./cmd/api
# Terminal 2
cd frontend; corepack pnpm install; corepack pnpm dev
```

Matikan: `Ctrl+C` di kedua terminal, lalu
`docker compose --env-file .env -f infra/docker-compose.yml stop`.

## Akun

Akun contoh (hanya development; tidak menimpa akun yang sudah ada):

```powershell
Get-Content -Raw -Encoding UTF8 database\seed_dev.sql | docker compose --env-file .env -f infra/docker-compose.yml exec -T postgres psql -v ON_ERROR_STOP=1 -U mathsmp -d mathsmp
```

Sesuaikan `-U` dan `-d` bila `POSTGRES_USER`/`POSTGRES_DB` berbeda.

Akun **dan** bab/soal contoh (baca tabel data di atas sebelum mengulang):

```powershell
docker compose --env-file .env -f infra/docker-compose.yml --profile app run --rm --entrypoint /app/manage backend seed dev
```

| Email | Password | Peran |
|---|---|---|
| admin@mathsmp.test | AdminDev123! | Admin (guru) |
| siswa7@mathsmp.test | SiswaDev123 | Siswa kelas 7 |
| siswa8@mathsmp.test | SiswaDev123 | Siswa kelas 8 |

Tambah guru/admin, lihat daftar, reset password (password diminta lewat prompt):

```powershell
docker compose --env-file .env -f infra/docker-compose.yml --profile app run --rm --entrypoint /app/manage backend admin create --name "Bu Guru" --email guru@contoh.id
docker compose --env-file .env -f infra/docker-compose.yml --profile app run --rm --entrypoint /app/manage backend admin list
docker compose --env-file .env -f infra/docker-compose.yml --profile app run --rm --entrypoint /app/manage backend admin reset-password --email guru@contoh.id
```

## Alamat dan cek kesehatan

| Alamat | Isi |
|---|---|
| http://localhost:3000/masuk | Login siswa |
| http://localhost:3000/daftar | Daftar siswa |
| http://localhost:3000/admin/masuk | Login guru/admin |
| http://localhost:8080/healthz | `{"status":"ok"}` |
| http://localhost:8080/readyz | `database` dan `storage` = `ok` |

## Backup database

```powershell
docker compose --env-file .env -f infra/docker-compose.yml exec -T postgres pg_dump -U mathsmp -d mathsmp -Fc -f /tmp/db.dump
docker compose --env-file .env -f infra/docker-compose.yml cp postgres:/tmp/db.dump .\db.dump
```

Berisi data siswa: simpan aman, jangan di-commit. Gambar soal (SeaweedFS) tidak ikut.

## Masalah umum

| Gejala | Solusi |
|---|---|
| `port is already allocated` | Matikan aplikasi pemakai port, atau ubah `*_PORT` di `.env` |
| `object storage tidak siap` | Buat ulang `s3.json`, lalu `up -d --force-recreate seaweedfs` |
| `RATE_LIMITED` | Tunggu 1 menit (batas per IP) atau 15 menit (5 kali salah password per email). Saat development, naikkan `AUTH_RATE_LIMIT_PER_MINUTE` di `.env` lalu `up -d` |
| Halaman tidak bisa dibuka | Cek `ps` dan `logs`, pastikan Docker Desktop jalan |
