#!/usr/bin/env bash
# Cek retensi backup: satu dump per hari selama 46 hari.
set -euo pipefail
tmp="$(mktemp -d)"
trap 'rm -rf -- "$tmp"' EXIT
mkdir -p "$tmp/db"
for i in $(seq 0 45); do touch -d "$i days ago" "$tmp/db/mathsmp-$i.dump"; done
touch "$tmp/env"
ENV_FILE="$tmp/env" BACKUP_DIR="$tmp" bash "$(dirname "$0")/backup.sh" prune >/dev/null
ls "$tmp/db"
n="$(ls "$tmp/db" | wc -l)"
(( n >= 7 && n <= 11 )) || { echo "GAGAL: $n dump" >&2; exit 1; }
for i in $(seq 0 6); do [[ -f "$tmp/db/mathsmp-$i.dump" ]] || { echo "GAGAL: harian $i hilang" >&2; exit 1; }; done
[[ ! -f "$tmp/db/mathsmp-45.dump" ]] || { echo "GAGAL: dump lama masih ada" >&2; exit 1; }
echo "OK: $n dump tersisa"
