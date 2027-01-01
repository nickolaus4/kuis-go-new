# Dipakai backup.sh dan restore.sh (di-source).
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
ENV_FILE="${ENV_FILE:-$ROOT/.env.production}"
COMPOSE_FILE="${COMPOSE_FILE:-$ROOT/infra/docker-compose.prod.yml}"
BACKUP_DIR="${BACKUP_DIR:-$ROOT/backups}"
RCLONE_IMAGE="${RCLONE_IMAGE:-rclone/rclone:1}"
# Git Bash (Windows): jangan ubah path di dalam argumen docker.
export MSYS_NO_PATHCONV=1
command -v cygpath >/dev/null 2>&1 && { ROOT="$(cygpath -m "$ROOT")"; ENV_FILE="$(cygpath -m "$ENV_FILE")"; COMPOSE_FILE="$(cygpath -m "$COMPOSE_FILE")"; BACKUP_DIR="$(cygpath -m "$BACKUP_DIR")"; }

[[ -f "$ENV_FILE" ]] || { echo "error: $ENV_FILE tidak ditemukan" >&2; exit 1; }
read_var() { grep -E "^$1=" "$ENV_FILE" | tail -n 1 | cut -d= -f2- | tr -d '\r' || true; }
BUCKET="$(read_var S3_BUCKET)"; BUCKET="${BUCKET:-mathsmp-media}"

dc() { docker compose --env-file "$ENV_FILE" -f "$COMPOSE_FILE" "$@"; }

# rclone di jaringan stack; kredensial lewat environment, bukan argumen.
rc() {
  local cid net
  cid="$(dc ps -q seaweedfs)"
  [[ -n "$cid" ]] || { echo "error: seaweedfs tidak berjalan" >&2; return 1; }
  net="$(docker inspect -f '{{range $k, $v := .NetworkSettings.Networks}}{{$k}}{{end}}' "$cid")"
  RCLONE_CONFIG_S3_ACCESS_KEY_ID="$(read_var S3_ACCESS_KEY)" \
  RCLONE_CONFIG_S3_SECRET_ACCESS_KEY="$(read_var S3_SECRET_KEY)" \
    docker run --rm --network "$net" -v "$BACKUP_DIR:/backups" \
    -e RCLONE_CONFIG_S3_TYPE=s3 -e RCLONE_CONFIG_S3_PROVIDER=Other \
    -e RCLONE_CONFIG_S3_ENDPOINT=http://seaweedfs:8333 \
    -e RCLONE_CONFIG_S3_ACCESS_KEY_ID -e RCLONE_CONFIG_S3_SECRET_ACCESS_KEY \
    "$RCLONE_IMAGE" --s3-no-check-bucket "$@"
}
