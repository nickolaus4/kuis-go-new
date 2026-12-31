// Package dbreset mengosongkan database untuk test dan reset E2E.
package dbreset

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// TruncateAll mengosongkan semua tabel aplikasi, kecuali tabel status & referensi.
// Destruktif: hanya untuk test dan reset E2E non-produksi.
func TruncateAll(ctx context.Context, p *pgxpool.Pool) error {
	rows, err := p.Query(ctx, `SELECT tablename FROM pg_tables
		WHERE schemaname = 'public' AND tablename NOT IN ('schema_migrations', 'grades')`)
	if err != nil {
		return err
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil || len(names) == 0 {
		return err
	}
	for i, n := range names {
		names[i] = pgx.Identifier{"public", n}.Sanitize()
	}
	_, err = p.Exec(ctx, "TRUNCATE "+strings.Join(names, ", ")+" RESTART IDENTITY CASCADE")
	return err
}
