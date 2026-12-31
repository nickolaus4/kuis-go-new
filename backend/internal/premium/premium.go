// Package premium menentukan siapa yang boleh membuka bab premium.
package premium

import (
	"context"
	"time"

	"mathsmp/backend/internal/db/sqlcdb"
)

// Status adalah status premium seorang pengguna.
type Status struct {
	Active bool       `json:"active"`
	EndsAt *time.Time `json:"ends_at"`
}

// Of mengembalikan status premium. ADMIN selalu aktif tanpa batas waktu.
func Of(ctx context.Context, q *sqlcdb.Queries, user sqlcdb.User) (Status, error) {
	if user.Role == "ADMIN" {
		return Status{Active: true}, nil
	}
	row, err := q.PremiumStatus(ctx, user.ID)
	if err != nil || !row.Active {
		return Status{}, err
	}
	ends := row.EndsAt.UTC()
	return Status{Active: true, EndsAt: &ends}, nil
}
