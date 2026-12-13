package db

import (
	"context"
	"errors"
	"testing"
	"time"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/testutil"
)

func TestPingQueryViaSqlc(t *testing.T) {
	pool := testutil.NewTestDB(t)
	ok, err := sqlcdb.New(pool).Ping(context.Background())
	if err != nil || ok != 1 {
		t.Fatalf("Ping() = %d, %v", ok, err)
	}
}

func TestWithTxCommitAndRollback(t *testing.T) {
	ctx := context.Background()
	pool := testutil.NewTestDB(t)
	if _, err := pool.Exec(ctx, "CREATE TABLE IF NOT EXISTS tx_probe (v int)"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), "DROP TABLE IF EXISTS tx_probe") })

	sentinel := errors.New("batal")
	err := WithTx(ctx, pool, func(q *sqlcdb.Queries) error {
		if _, err := pool.Exec(ctx, "SELECT 1"); err != nil { // koneksi lain tetap jalan
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("WithTx harus mengembalikan error fn, dapat %v", err)
	}

	// Commit: pakai sqlc Queries yang terikat transaksi.
	if err := WithTx(ctx, pool, func(q *sqlcdb.Queries) error {
		_, err := q.Ping(ctx)
		return err
	}); err != nil {
		t.Fatalf("WithTx commit: %v", err)
	}

	defer func() {
		if recover() == nil {
			t.Fatal("panic di dalam fn harus diteruskan setelah rollback")
		}
	}()
	_ = WithTx(ctx, pool, func(q *sqlcdb.Queries) error { panic("boom") })
}

func TestRetryStopsAtTimeout(t *testing.T) {
	start := time.Now()
	err := Retry(context.Background(), 500*time.Millisecond, func(context.Context) error { return errors.New("belum siap") })
	if err == nil {
		t.Fatal("Retry harus error setelah timeout")
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("Retry terlalu lama: %s", d)
	}
	calls := 0
	if err := Retry(context.Background(), time.Second, func(context.Context) error {
		calls++
		if calls < 2 {
			return errors.New("belum")
		}
		return nil
	}); err != nil || calls != 2 {
		t.Fatalf("Retry harus sukses di percobaan ke-2: calls=%d err=%v", calls, err)
	}
}
