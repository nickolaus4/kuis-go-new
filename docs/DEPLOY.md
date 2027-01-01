# Deploy produksi

VPS: 2 vCPU, 4 GB RAM, 40 GB SSD, Docker + Compose v2.
DNS: A record domain menuju IP server. Firewall:

```bash
ufw allow 22,80,443/tcp && ufw enable
```

## Deploy pertama

```bash
git clone <repo> /opt/mathsmp && cd /opt/mathsmp
cp .env.production.example .env.production && chmod 600 .env.production   # ganti semua "ganti_..."
bash infra/scripts/render-s3-config.sh .env.production prod
alias dc='docker compose --env-file .env.production -f infra/docker-compose.prod.yml'
dc up -d --build --wait
```

Buat 2 admin (password diminta):

```bash
dc run --rm --entrypoint /app/manage backend admin create --name "Admin Satu" --email admin1@contoh.id
dc run --rm --entrypoint /app/manage backend admin create --name "Admin Dua" --email admin2@contoh.id
```

Jangan jalankan `seed` di produksi. Jangan buka port backend/frontend ke publik (ADR-013).

## Update

1. Backup: `bash infra/scripts/backup.sh`.
2. `git pull`, lalu naikkan `APP_TAG` di `.env.production` (mis. `v2`).
3. `dc build`, lalu `dc up -d --wait` (migrasi berjalan otomatis sebelum backend).

## Rollback

Kembalikan `APP_TAG` ke tag sebelumnya, lalu `dc up -d --wait --no-build`.
Jika rilis membawa migrasi, image lama menolak versi database yang tidak dikenalnya: pulihkan backup
(lihat BACKUP.md). `migrate down` dapat menghapus data; jangan dipakai tanpa backup.

## Uji lokal

Set `APP_DOMAIN=localhost` (sertifikat internal Caddy). Jika port 80 terpakai, set `HTTP_PORT=8088`.
