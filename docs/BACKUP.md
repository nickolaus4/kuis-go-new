# Backup & restore

Backup berisi data siswa: batasi akses, jangan di-commit.

## Backup

```bash
make backup                 # atau: bash infra/scripts/backup.sh
```

- Database: `backups/db/mathsmp-YYYYmmdd-HHMM.dump`.
- Gambar: `backups/media/` (yang terhapus dari bucket dipindah ke `backups/media-deleted/`).
- Retensi: 7 harian + 4 mingguan.
- Offsite (opsional): set `OFFSITE_REMOTE` (mis. `r2:mathsmp-backup`) dan `OFFSITE_RCLONE_CONF`
  (path `rclone.conf`).

Jadwal 02.00 WIB (`crontab -e`, server berzona UTC = 19.00):

```cron
0 19 * * * cd /opt/mathsmp && bash infra/scripts/backup.sh >> /var/log/mathsmp-backup.log 2>&1
```

## Restore

Menimpa database stack tujuan.

```bash
make restore FILE=backups/db/mathsmp-20270101-0200.dump
```

Ketik `pulihkan` saat diminta.

## Latihan restore (lakukan tiap bulan)

1. Siapkan server/stack baru dengan volume kosong dan `.env.production` (lihat DEPLOY.md), `up -d --wait`.
2. Salin folder `backups/` ke server itu.
3. Jalankan restore.
4. Periksa: login siswa lama, gambar soal tampil, progres siswa utuh.

Variabel `ENV_FILE`, `COMPOSE_FILE`, dan `BACKUP_DIR` dapat dipakai untuk menunjuk stack lain.
