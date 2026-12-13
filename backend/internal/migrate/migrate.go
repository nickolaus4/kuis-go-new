// Package migrate adalah runner migrasi SQL sederhana untuk PostgreSQL.
//
// Format file kompatibel dengan golang-migrate (NNNNNN_nama.up.sql / .down.sql) dan
// tabel status yang sama (schema_migrations: version bigint, dirty boolean), sehingga
// bisa berpindah ke golang-migrate kapan saja tanpa migrasi data.
//
// Setiap migrasi dijalankan dalam satu transaksi bersama pembaruan status, jadi kegagalan
// tidak meninggalkan database setengah termigrasi. Konsekuensinya, perintah yang tidak boleh
// berada di dalam transaksi (mis. CREATE INDEX CONCURRENTLY) tidak didukung.
package migrate

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"sort"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// lockID adalah kunci pg_advisory_lock agar dua proses tidak migrasi bersamaan.
const lockID int64 = 7_315_204_811

var fileRe = regexp.MustCompile(`^(\d+)_([a-z0-9_]+)\.(up|down)\.sql$`)

// Migration adalah satu pasangan up/down.
type Migration struct {
	Version int64
	Name    string
	Up      string
	Down    string
}

// State adalah status migrasi di database.
type State struct {
	Version int64
	Dirty   bool
	// Applied bernilai false jika belum ada migrasi yang pernah dijalankan.
	Applied bool
}

// Load membaca dan memvalidasi seluruh migrasi dari fsys (urut naik berdasarkan versi).
func Load(fsys fs.FS) ([]Migration, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("migrate: membaca direktori: %w", err)
	}
	byVersion := map[int64]*Migration{}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		m := fileRe.FindStringSubmatch(e.Name())
		if m == nil {
			if len(e.Name()) > 4 && e.Name()[len(e.Name())-4:] == ".sql" {
				return nil, fmt.Errorf("migrate: nama file tidak valid %q (format: NNNNNN_nama.up.sql)", e.Name())
			}
			continue
		}
		v, err := strconv.ParseInt(m[1], 10, 64)
		if err != nil || v <= 0 {
			return nil, fmt.Errorf("migrate: versi tidak valid pada %q", e.Name())
		}
		body, err := fs.ReadFile(fsys, e.Name())
		if err != nil {
			return nil, fmt.Errorf("migrate: membaca %q: %w", e.Name(), err)
		}
		mg := byVersion[v]
		if mg == nil {
			mg = &Migration{Version: v, Name: m[2]}
			byVersion[v] = mg
		} else if mg.Name != m[2] {
			return nil, fmt.Errorf("migrate: versi %d dipakai dua nama berbeda (%q dan %q)", v, mg.Name, m[2])
		}
		if m[3] == "up" {
			mg.Up = string(body)
		} else {
			mg.Down = string(body)
		}
	}

	out := make([]Migration, 0, len(byVersion))
	for _, mg := range byVersion {
		if mg.Up == "" || mg.Down == "" {
			return nil, fmt.Errorf("migrate: versi %06d_%s harus punya file .up.sql dan .down.sql yang tidak kosong", mg.Version, mg.Name)
		}
		out = append(out, *mg)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

// Runner menjalankan migrasi pada satu database.
type Runner struct {
	pool       *pgxpool.Pool
	migrations []Migration
	// Logf (opsional) dipanggil untuk setiap langkah.
	Logf func(format string, args ...any)
}

// New membuat Runner. migrations harus berasal dari Load.
func New(pool *pgxpool.Pool, migrations []Migration) *Runner {
	return &Runner{pool: pool, migrations: migrations, Logf: func(string, ...any) {}}
}

// Migrations mengembalikan daftar migrasi yang dikenal.
func (r *Runner) Migrations() []Migration { return r.migrations }

// withLock menjalankan fn pada satu koneksi yang memegang advisory lock.
func (r *Runner) withLock(ctx context.Context, fn func(conn *pgxpool.Conn) error) error {
	conn, err := r.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("migrate: koneksi database: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "SELECT pg_advisory_lock($1)", lockID); err != nil {
		return fmt.Errorf("migrate: mengambil lock: %w", err)
	}
	defer func() {
		// Pakai context baru agar unlock tetap jalan walau ctx dibatalkan.
		_, _ = conn.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", lockID)
	}()

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version bigint NOT NULL PRIMARY KEY,
		dirty   boolean NOT NULL
	)`); err != nil {
		return fmt.Errorf("migrate: membuat schema_migrations: %w", err)
	}
	return fn(conn)
}

func readState(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}) (State, error) {
	var st State
	err := q.QueryRow(ctx, "SELECT version, dirty FROM schema_migrations LIMIT 1").Scan(&st.Version, &st.Dirty)
	if errors.Is(err, pgx.ErrNoRows) {
		return State{}, nil
	}
	if err != nil {
		return State{}, fmt.Errorf("migrate: membaca status: %w", err)
	}
	st.Applied = true
	return st, nil
}

func writeState(ctx context.Context, tx pgx.Tx, version int64, applied bool) error {
	if _, err := tx.Exec(ctx, "DELETE FROM schema_migrations"); err != nil {
		return err
	}
	if !applied {
		return nil
	}
	_, err := tx.Exec(ctx, "INSERT INTO schema_migrations (version, dirty) VALUES ($1, false)", version)
	return err
}

func (r *Runner) index(version int64) int {
	for i, m := range r.migrations {
		if m.Version == version {
			return i
		}
	}
	return -1
}

func (r *Runner) checkState(st State) error {
	if st.Dirty {
		return fmt.Errorf("migrate: database dalam status dirty pada versi %d; perbaiki manual lalu jalankan `manage migrate force %d`", st.Version, st.Version)
	}
	if st.Applied && r.index(st.Version) < 0 {
		return fmt.Errorf("migrate: versi database %d tidak dikenal oleh binary ini (binary terlalu lama?)", st.Version)
	}
	return nil
}

// Status mengembalikan status database saat ini.
func (r *Runner) Status(ctx context.Context) (State, error) {
	var st State
	err := r.withLock(ctx, func(conn *pgxpool.Conn) error {
		var err error
		st, err = readState(ctx, conn)
		return err
	})
	return st, err
}

// Up menjalankan semua migrasi yang belum diterapkan. Mengembalikan jumlah migrasi yang dijalankan.
func (r *Runner) Up(ctx context.Context) (int, error) {
	applied := 0
	err := r.withLock(ctx, func(conn *pgxpool.Conn) error {
		st, err := readState(ctx, conn)
		if err != nil {
			return err
		}
		if err := r.checkState(st); err != nil {
			return err
		}
		for _, m := range r.migrations {
			if st.Applied && m.Version <= st.Version {
				continue
			}
			if err := r.apply(ctx, conn, m.Up, m.Version, true); err != nil {
				return fmt.Errorf("migrate: up %06d_%s: %w", m.Version, m.Name, err)
			}
			r.Logf("up   %06d_%s", m.Version, m.Name)
			applied++
		}
		return nil
	})
	return applied, err
}

// Down membatalkan n migrasi terakhir (n >= 1). Mengembalikan jumlah migrasi yang dibatalkan.
func (r *Runner) Down(ctx context.Context, n int) (int, error) {
	if n < 1 {
		return 0, errors.New("migrate: jumlah langkah down minimal 1")
	}
	reverted := 0
	err := r.withLock(ctx, func(conn *pgxpool.Conn) error {
		st, err := readState(ctx, conn)
		if err != nil {
			return err
		}
		if err := r.checkState(st); err != nil {
			return err
		}
		if !st.Applied {
			return nil
		}
		for i := r.index(st.Version); i >= 0 && reverted < n; i-- {
			m := r.migrations[i]
			prevVersion, prevApplied := int64(0), false
			if i > 0 {
				prevVersion, prevApplied = r.migrations[i-1].Version, true
			}
			if err := r.apply(ctx, conn, m.Down, prevVersion, prevApplied); err != nil {
				return fmt.Errorf("migrate: down %06d_%s: %w", m.Version, m.Name, err)
			}
			r.Logf("down %06d_%s", m.Version, m.Name)
			reverted++
		}
		return nil
	})
	return reverted, err
}

// Force menetapkan versi database tanpa menjalankan SQL (untuk memulihkan status dirty).
// version < 0 berarti "belum ada migrasi".
func (r *Runner) Force(ctx context.Context, version int64) error {
	if version >= 0 && r.index(version) < 0 {
		return fmt.Errorf("migrate: versi %d tidak ada di daftar migrasi", version)
	}
	return r.withLock(ctx, func(conn *pgxpool.Conn) error {
		return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			return writeState(ctx, tx, max(version, 0), version >= 0)
		})
	})
}

// apply menjalankan sql dan memperbarui status dalam satu transaksi.
func (r *Runner) apply(ctx context.Context, conn *pgxpool.Conn, sql string, newVersion int64, applied bool) error {
	return pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
		// Tanpa argumen, pgx memakai simple protocol sehingga file berisi banyak statement didukung.
		if _, err := tx.Exec(ctx, sql); err != nil {
			return err
		}
		return writeState(ctx, tx, newVersion, applied)
	})
}
