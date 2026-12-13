// Package testutil menyediakan harness database untuk test integrasi.
//
// Test integrasi memakai database terpisah dari TEST_DATABASE_URL (mis. mathsmp_test).
// Pada pemakaian pertama per proses test, schema public dikosongkan lalu semua migrasi
// dijalankan. Jalankan test dengan `go test -p 1 ./...` karena semua paket berbagi satu DB.
package testutil

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mathsmp/backend/internal/migrate"
	"mathsmp/backend/migrations"
)

var (
	once    sync.Once
	pool    *pgxpool.Pool
	initErr error
)

// keepTables tidak dikosongkan oleh TruncateAll (tabel status & data referensi).
var keepTables = map[string]bool{"schema_migrations": true, "grades": true}

// DatabaseURL mengembalikan TEST_DATABASE_URL dan menggagalkan test jika kosong
// atau jika nama database tidak berakhiran _test (mencegah menghapus DB development).
func DatabaseURL(t testing.TB) string {
	t.Helper()
	raw := os.Getenv("TEST_DATABASE_URL")
	if raw == "" {
		t.Fatal("TEST_DATABASE_URL belum di-set. Jalankan lewat `make test-backend` atau export dari .env " +
			"(contoh: postgres://mathsmp:pass@127.0.0.1:5432/mathsmp_test?sslmode=disable)")
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatalf("TEST_DATABASE_URL tidak valid: %v", err)
	}
	if name := strings.TrimPrefix(u.Path, "/"); !strings.HasSuffix(name, "_test") {
		t.Fatalf("TEST_DATABASE_URL harus menunjuk database berakhiran _test (didapat %q) — "+
			"pengaman agar test tidak menghapus database development", name)
	}
	return raw
}

// NewTestDB mengembalikan pool ke database test yang sudah dimigrasi penuh.
func NewTestDB(t testing.TB) *pgxpool.Pool {
	t.Helper()
	dsn := DatabaseURL(t)
	once.Do(func() { pool, initErr = setup(dsn) })
	if initErr != nil {
		t.Fatalf("menyiapkan database test: %v", initErr)
	}
	return pool
}

func setup(dsn string) (*pgxpool.Pool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	p, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, err
	}
	if err := p.Ping(ctx); err != nil {
		p.Close()
		return nil, fmt.Errorf("koneksi ke database test gagal (sudah `make infra-up`?): %w", err)
	}
	if _, err := p.Exec(ctx, "DROP SCHEMA IF EXISTS public CASCADE; CREATE SCHEMA public;"); err != nil {
		p.Close()
		return nil, fmt.Errorf("reset schema: %w", err)
	}
	ms, err := migrate.Load(migrations.FS)
	if err != nil {
		p.Close()
		return nil, err
	}
	if _, err := migrate.New(p, ms).Up(ctx); err != nil {
		p.Close()
		return nil, err
	}
	return p, nil
}

// TruncateAll mengosongkan semua tabel aplikasi (kecuali tabel status & referensi).
func TruncateAll(t testing.TB, p *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	rows, err := p.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'public'`)
	if err != nil {
		t.Fatalf("daftar tabel: %v", err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("daftar tabel: %v", err)
	}
	var targets []string
	for _, n := range names {
		if !keepTables[n] {
			targets = append(targets, pgx.Identifier{"public", n}.Sanitize())
		}
	}
	if len(targets) == 0 {
		return
	}
	if _, err := p.Exec(ctx, "TRUNCATE "+strings.Join(targets, ", ")+" RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}
