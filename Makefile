# MathSMP — perintah pengembangan. Jalankan `make` atau `make help` untuk daftar target.
# Butuh: bash, make. Windows: gunakan WSL2.

SHELL := /usr/bin/env bash
.SHELLFLAGS := -eu -o pipefail -c
.DEFAULT_GOAL := help

ENV_FILE ?= .env
COMPOSE  := docker compose --env-file $(ENV_FILE) -f infra/docker-compose.yml
# Memuat .env ke environment untuk perintah di host (backend/frontend/test).
LOAD_ENV := set -a; source ./$(ENV_FILE); set +a;
RACE     ?= -race
N        ?= 1

.PHONY: help
help: ## Tampilkan daftar target
	@grep -hE '^[a-zA-Z0-9_-]+:.*## ' $(MAKEFILE_LIST) | \
	  awk 'BEGIN {FS = ":.*## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

# ---------------------------------------------------------------- setup ---
.PHONY: env
env: ## Buat .env dari .env.example (jika belum ada)
	@if [ -f $(ENV_FILE) ]; then echo "$(ENV_FILE) sudah ada"; \
	else cp .env.example $(ENV_FILE) && echo "dibuat $(ENV_FILE) — ganti nilai rahasianya"; fi

.PHONY: check-env
check-env:
	@[ -f $(ENV_FILE) ] || { echo "error: $(ENV_FILE) belum ada. Jalankan: make env" >&2; exit 1; }

.PHONY: setup
setup: env ## Instal dependensi backend (go mod tidy) & frontend (pnpm install)
	cd backend && go mod tidy
	cd frontend && pnpm install
	@echo "setup selesai. Lanjut: make infra-up"

# ---------------------------------------------------------------- infra ---
.PHONY: infra-init
infra-init: check-env ## Buat infra/seaweedfs/s3.json dari kredensial S3 di .env
	@bash infra/scripts/render-s3-config.sh $(ENV_FILE)

.PHONY: infra-up
infra-up: infra-init ## Jalankan PostgreSQL + SeaweedFS (menunggu sampai healthy)
	$(COMPOSE) up -d --wait postgres seaweedfs
	@$(COMPOSE) ps

.PHONY: infra-down
infra-down: check-env ## Hentikan container (data tetap tersimpan)
	$(COMPOSE) --profile app down

.PHONY: infra-restart
infra-restart: infra-init ## Restart PostgreSQL + SeaweedFS (mis. setelah ganti kunci S3)
	$(COMPOSE) up -d --wait --force-recreate postgres seaweedfs

.PHONY: infra-ps
infra-ps: check-env ## Status container
	$(COMPOSE) --profile app ps

.PHONY: infra-logs
infra-logs: check-env ## Ikuti log container (Ctrl+C untuk keluar)
	$(COMPOSE) --profile app logs -f --tail=100

.PHONY: infra-reset
infra-reset: check-env ## HAPUS semua data (volume postgres & seaweedfs), lalu kosong lagi
	@read -r -p "Semua data database & berkas akan dihapus. Ketik 'hapus' untuk lanjut: " ans; \
	  [ "$$ans" = "hapus" ] || { echo "dibatalkan"; exit 1; }
	$(COMPOSE) --profile app down -v

.PHONY: psql
psql: check-env ## Buka psql ke database development (di dalam container)
	$(COMPOSE) exec postgres sh -c 'psql -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

# ------------------------------------------------------ semua di Docker ---
.PHONY: up
up: infra-init ## Jalankan SEMUA di Docker: infra + migrate + backend + frontend
	$(COMPOSE) --profile app up -d --build --wait
	@$(COMPOSE) --profile app ps
	@echo "buka http://localhost:$${FRONTEND_PORT:-3000}"

.PHONY: down
down: infra-down ## Alias infra-down

# ------------------------------------------------------------- backend ---
.PHONY: dev-backend
dev-backend: check-env ## Jalankan Go API di host (http://localhost:8080)
	$(LOAD_ENV) cd backend && go run ./cmd/api

.PHONY: migrate-up
migrate-up: check-env ## Jalankan migrasi yang tertunda
	$(LOAD_ENV) cd backend && go run ./cmd/manage migrate up

.PHONY: migrate-down
migrate-down: check-env ## Batalkan N migrasi terakhir (default N=1)
	$(LOAD_ENV) cd backend && go run ./cmd/manage migrate down $(N)

.PHONY: migrate-status
migrate-status: check-env ## Tampilkan versi & daftar migrasi
	$(LOAD_ENV) cd backend && go run ./cmd/manage migrate status

.PHONY: migrate-new
migrate-new: ## Buat file migrasi baru: make migrate-new name=create_users
	@[ -n "$(name)" ] || { echo "pemakaian: make migrate-new name=nama_migrasi" >&2; exit 1; }
	cd backend && go run ./cmd/manage migrate new $(name)

.PHONY: sqlc
sqlc: ## Generate kode Go dari queries/*.sql (butuh sqlc)
	cd backend && sqlc generate

# ------------------------------------------------------- SQL siap pakai ---
# File di database/ dibuat dari backend/migrations agar selalu identik dengan `migrate up`.
.PHONY: db-export
db-export: ## Buat ulang database/schema.sql, rollback.sql, upgrade/* dari migrasi
	cd backend && go run ./cmd/manage migrate export > ../database/schema.sql
	cd backend && go run ./cmd/manage migrate export -down > ../database/rollback.sql
	@echo "catatan: file upgrade/* dibuat per fase, mis.: go run ./cmd/manage migrate export -from 1"

.PHONY: db-apply
db-apply: check-env ## Jalankan file SQL ke DB dev di container: make db-apply FILE=database/schema.sql
	@[ -n "$(FILE)" ] || { echo "pemakaian: make db-apply FILE=database/schema.sql" >&2; exit 1; }
	$(COMPOSE) exec -T postgres sh -c 'psql -v ON_ERROR_STOP=1 -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"' < $(FILE)

.PHONY: db-seed-dev
db-seed-dev: ## Buat akun contoh development (admin@mathsmp.test, siswa7/8@mathsmp.test)
	$(MAKE) db-apply FILE=database/seed_dev.sql

# ---------------------------------------------------------- akun admin ---
.PHONY: admin-create
admin-create: check-env ## Buat admin: make admin-create NAME="Admin Sistem" EMAIL=admin@contoh.id
	@[ -n "$(NAME)" ] && [ -n "$(EMAIL)" ] || { echo 'pemakaian: make admin-create NAME="Nama" EMAIL=email@contoh.id (password: env ADMIN_PASSWORD atau prompt)' >&2; exit 1; }
	$(LOAD_ENV) cd backend && go run ./cmd/manage admin create --name "$(NAME)" --email "$(EMAIL)"

.PHONY: admin-reset-password
admin-reset-password: check-env ## Ganti password admin: make admin-reset-password EMAIL=admin@contoh.id
	@[ -n "$(EMAIL)" ] || { echo "pemakaian: make admin-reset-password EMAIL=email@contoh.id" >&2; exit 1; }
	$(LOAD_ENV) cd backend && go run ./cmd/manage admin reset-password --email "$(EMAIL)"

.PHONY: admin-list
admin-list: check-env ## Daftar akun admin
	$(LOAD_ENV) cd backend && go run ./cmd/manage admin list

.PHONY: seed-dev
seed-dev: check-env ## Isi data contoh (ditolak jika APP_ENV=production)
	$(LOAD_ENV) cd backend && go run ./cmd/manage seed dev

.PHONY: test-backend
test-backend: check-env ## Test backend (unit + integrasi ke DB *_test). RACE= untuk mematikan -race
	$(LOAD_ENV) cd backend && go test -count=1 -p 1 $(RACE) ./...

.PHONY: lint-backend
lint-backend: ## golangci-lint backend
	cd backend && golangci-lint run ./...

# ------------------------------------------------------------ frontend ---
.PHONY: dev-frontend
dev-frontend: check-env ## Jalankan Next.js di host (http://localhost:3000)
	$(LOAD_ENV) cd frontend && pnpm dev

.PHONY: test-frontend
test-frontend: ## Unit test frontend (Vitest)
	cd frontend && pnpm test

.PHONY: lint-frontend
lint-frontend: ## ESLint + TypeScript check frontend
	cd frontend && pnpm lint && pnpm typecheck

.PHONY: e2e-reset
e2e-reset: check-env ## HAPUS semua data DB dev lalu seed ulang (ditolak di produksi)
	$(LOAD_ENV) cd backend && go run ./cmd/manage seed reset

.PHONY: e2e
e2e: ## E2E Playwright (stack harus sudah berjalan)
	cd frontend && pnpm e2e

# ----------------------------------------------------------------- QA ---
.PHONY: check
check: lint-backend test-backend lint-frontend test-frontend ## Semua lint + test (wajib hijau di setiap task)
	@echo "✓ semua pemeriksaan lulus"

# ------------------------------------------------------------- operasi ---
.PHONY: backup
backup: ## Backup database + media stack produksi ke backups/
	bash infra/scripts/backup.sh

.PHONY: restore
restore: ## Pulihkan backup: make restore FILE=backups/db/x.dump
	@bash infra/scripts/restore.sh "$(FILE)"
