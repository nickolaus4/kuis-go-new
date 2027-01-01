#!/usr/bin/env bash
# Membuat infra/seaweedfs/s3.json (kredensial S3 SeaweedFS) dari S3_ACCESS_KEY dan
# S3_SECRET_KEY di file .env. File hasil berisi rahasia dan sudah di-.gitignore.
#
# Pemakaian: infra/scripts/render-s3-config.sh [path/.env] [prod]
# prod: menulis s3.prod.json dengan izin terbatas pada S3_BUCKET (tanpa Admin).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
ENV_FILE="${1:-$ROOT/.env}"
OUT="$ROOT/infra/seaweedfs/s3.json"

if [[ ! -f "$ENV_FILE" ]]; then
  echo "error: $ENV_FILE tidak ditemukan. Jalankan dulu: cp .env.example .env" >&2
  exit 1
fi

# Membaca satu variabel dari .env tanpa mengeksekusi isinya.
read_var() {
  local line
  line="$(grep -E "^[[:space:]]*$1=" "$ENV_FILE" | tail -n 1 || true)"
  line="${line#*=}"
  line="${line%%[[:space:]]#*}"      # buang komentar inline
  line="${line%"${line##*[![:space:]]}"}" # trim kanan
  line="${line#\"}"; line="${line%\"}"
  line="${line#\'}"; line="${line%\'}"
  printf '%s' "$line"
}

AK="$(read_var S3_ACCESS_KEY)"
SK="$(read_var S3_SECRET_KEY)"

fail=0
for pair in "S3_ACCESS_KEY:$AK:8" "S3_SECRET_KEY:$SK:16"; do
  name="${pair%%:*}"; rest="${pair#*:}"; value="${rest%:*}"; min="${rest##*:}"
  if [[ -z "$value" ]]; then
    echo "error: $name kosong di $ENV_FILE" >&2; fail=1
  elif [[ ! "$value" =~ ^[A-Za-z0-9_+/=.-]+$ ]]; then
    echo "error: $name hanya boleh berisi huruf, angka, dan _ + / = . -" >&2; fail=1
  elif (( ${#value} < min )); then
    echo "error: $name minimal $min karakter" >&2; fail=1
  fi
done
(( fail == 0 )) || exit 1

ACTIONS='"Admin", "Read", "Write", "List", "Tagging"'
if [[ "${2:-}" == prod ]]; then
  OUT="$ROOT/infra/seaweedfs/s3.prod.json"
  B="$(read_var S3_BUCKET)"; B="${B:-mathsmp-media}"
  ACTIONS="\"Read:$B\", \"Write:$B\", \"List:$B\""
fi

umask 022
cat > "$OUT" <<JSON
{
  "identities": [
    {
      "name": "app",
      "credentials": [
        { "accessKey": "$AK", "secretKey": "$SK" }
      ],
      "actions": [$ACTIONS]
    }
  ]
}
JSON

echo "dibuat: ${OUT#"$ROOT"/}"
