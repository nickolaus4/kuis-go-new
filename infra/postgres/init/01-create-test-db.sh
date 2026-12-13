#!/bin/bash
# Dijalankan otomatis oleh image postgres HANYA saat volume data masih kosong.
# Membuat database terpisah untuk test integrasi backend: <POSTGRES_DB>_test.
set -euo pipefail

psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
	CREATE DATABASE "${POSTGRES_DB}_test" OWNER "${POSTGRES_USER}";
EOSQL

echo "database ${POSTGRES_DB}_test dibuat"
