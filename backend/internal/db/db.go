// Package db menyediakan koneksi pool PostgreSQL dan helper transaksi.
package db

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mathsmp/backend/internal/db/sqlcdb"
)

// NewPool membuat pool koneksi. Tidak menunggu database siap; gunakan WaitReady.
func NewPool(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("db: DATABASE_URL tidak valid: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MinConns = 0
	cfg.MaxConnIdleTime = 5 * time.Minute
	cfg.MaxConnLifetime = time.Hour
	cfg.HealthCheckPeriod = 30 * time.Second
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("db: membuat pool: %w", err)
	}
	return pool, nil
}

// WaitReady mencoba Ping berulang hingga sukses atau timeout habis.
// Berguna saat container database baru menyala.
func WaitReady(ctx context.Context, pool *pgxpool.Pool, timeout time.Duration) error {
	return Retry(ctx, timeout, func(ctx context.Context) error { return pool.Ping(ctx) })
}

// Retry menjalankan fn sampai sukses, dengan jeda bertahap (maks 2 detik) hingga timeout.
func Retry(ctx context.Context, timeout time.Duration, fn func(ctx context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	delay := 200 * time.Millisecond
	for {
		attemptCtx, attemptCancel := context.WithTimeout(ctx, 3*time.Second)
		err := fn(attemptCtx)
		attemptCancel()
		if err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("menyerah setelah %s: %w", timeout, err)
		case <-time.After(delay):
		}
		delay = min(delay*2, 2*time.Second)
	}
}

// WithTx menjalankan fn di dalam transaksi. Commit jika fn sukses, rollback jika error/panic.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(q *sqlcdb.Queries) error) (err error) {
	tx, err := pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return fmt.Errorf("db: mulai transaksi: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(context.Background())
			panic(p)
		}
		if err != nil {
			if rbErr := tx.Rollback(context.Background()); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
				err = errors.Join(err, fmt.Errorf("db: rollback: %w", rbErr))
			}
		}
	}()

	if err = fn(sqlcdb.New(tx)); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("db: commit: %w", err)
	}
	return nil
}
