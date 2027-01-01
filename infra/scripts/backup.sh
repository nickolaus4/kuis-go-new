#!/usr/bin/env bash
# Backup PostgreSQL + bucket SeaweedFS ke backups/. Lihat docs/BACKUP.md.
# Env: ENV_FILE, COMPOSE_FILE, BACKUP_DIR,
#      OFFSITE_REMOTE + OFFSITE_RCLONE_CONF (opsional)
#      "backup.sh prune" hanya menjalankan retensi.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

# ponytail: retensi berdasarkan mtime; satu dump per hari (7 hari) + satu per minggu (4 minggu).
prune() {
  local f day week days=" " weeks=" " nd=0 nw=0 keep
  while IFS= read -r f; do
    [[ -n "$f" ]] || continue
    day="$(date -r "$f" +%Y%m%d)"; week="$(date -r "$f" +%G%V)"; keep=0
    if [[ "$days" != *" $day "* ]] && (( nd < 7 )); then days+="$day "; nd=$((nd + 1)); keep=1; fi
    if [[ "$weeks" != *" $week "* ]] && (( nw < 4 )); then weeks+="$week "; nw=$((nw + 1)); keep=1; fi
    (( keep )) || { rm -f -- "$f"; echo "retensi: hapus ${f##*/}"; }
  done < <(ls -1t "$BACKUP_DIR"/db/mathsmp-*.dump 2>/dev/null || true)
}

mkdir -p "$BACKUP_DIR/db" "$BACKUP_DIR/media"
if [[ "${1:-}" == prune ]]; then prune; exit 0; fi
umask 077

out="$BACKUP_DIR/db/mathsmp-$(date +%Y%m%d-%H%M).dump"
dc exec -T postgres sh -c 'pg_dump -Fc -U "$POSTGRES_USER" -d "$POSTGRES_DB"' >"$out.tmp"
[[ -s "$out.tmp" ]] || { echo "error: dump kosong" >&2; exit 1; }
mv "$out.tmp" "$out"

# Berkas yang hilang dari bucket dipindah ke media-deleted, tidak langsung dibuang.
rc sync "s3:$BUCKET" /backups/media --backup-dir /backups/media-deleted
echo "database: $out"
echo "media: $(find "$BACKUP_DIR/media" -type f | wc -l) berkas"
prune

if [[ -n "${OFFSITE_REMOTE:-}" ]]; then
  docker run --rm -v "$BACKUP_DIR:/backups:ro" \
    -v "${OFFSITE_RCLONE_CONF:?OFFSITE_RCLONE_CONF wajib diisi}:/config/rclone/rclone.conf:ro" \
    "$RCLONE_IMAGE" sync /backups "$OFFSITE_REMOTE"
fi
