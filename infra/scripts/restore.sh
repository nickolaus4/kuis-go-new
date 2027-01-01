#!/usr/bin/env bash
# Pemakaian: infra/scripts/restore.sh backups/db/mathsmp-YYYYmmdd-HHMM.dump
# MENIMPA database stack yang ditunjuk ENV_FILE/COMPOSE_FILE. Lihat docs/BACKUP.md.
set -euo pipefail
source "$(dirname "${BASH_SOURCE[0]}")/common.sh"

dump="${1:-}"
[[ -s "$dump" ]] || { echo "pemakaian: restore.sh <file.dump>" >&2; exit 1; }

echo "Database pada stack ($COMPOSE_FILE, $ENV_FILE) akan DITIMPA dengan $dump."
ans=""
read -r -p "Ketik 'pulihkan' untuk lanjut: " ans || true
[[ "${ans%$'\r'}" == pulihkan ]] || { echo "dibatalkan"; exit 1; }

dc stop backend
dc exec -T postgres sh -c 'pg_restore --clean --if-exists --no-owner --single-transaction -U "$POSTGRES_USER" -d "$POSTGRES_DB"' <"$dump"
rc copy /backups/media "s3:$BUCKET"
dc up -d --wait
echo "selesai"
