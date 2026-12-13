package migrate_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"mathsmp/backend/internal/migrate"
	"mathsmp/backend/internal/testutil"
	"mathsmp/backend/migrations"
)

func TestLoadRealMigrations(t *testing.T) {
	ms, err := migrate.Load(migrations.FS)
	if err != nil {
		t.Fatalf("migrate.Load(migrations.FS) = %v", err)
	}
	if len(ms) == 0 || ms[0].Version != 1 {
		t.Fatalf("migrasi pertama harus versi 1, dapat %+v", ms)
	}
	for i := 1; i < len(ms); i++ {
		if ms[i].Version <= ms[i-1].Version {
			t.Fatalf("migrasi tidak terurut: %d setelah %d", ms[i].Version, ms[i-1].Version)
		}
	}
}

func TestLoadRejectsInvalidSets(t *testing.T) {
	cases := map[string]fstest.MapFS{
		"tanpa down":  {"000001_a.up.sql": {Data: []byte("SELECT 1;")}},
		"down kosong": {"000001_a.up.sql": {Data: []byte("SELECT 1;")}, "000001_a.down.sql": {Data: []byte("")}},
		"nama salah":  {"1-a.up.sql": {Data: []byte("SELECT 1;")}},
		"nama ganda":  {"000001_a.up.sql": {Data: []byte("x")}, "000001_b.down.sql": {Data: []byte("x")}},
		"versi nol":   {"000000_a.up.sql": {Data: []byte("x")}, "000000_a.down.sql": {Data: []byte("x")}},
	}
	for name, fsys := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := migrate.Load(fsys); err == nil {
				t.Fatal("Load seharusnya error")
			}
		})
	}
}

// isolatedPool membuat schema sementara agar test runner tidak mengganggu schema public.
func isolatedPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	dsn := testutil.DatabaseURL(t)
	schema := fmt.Sprintf("migtest_%d", time.Now().UnixNano())
	ctx := context.Background()

	admin, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
	})

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	p, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return p
}

func fixture() fstest.MapFS {
	return fstest.MapFS{
		"000001_a.up.sql":   {Data: []byte("CREATE TABLE a (id int); CREATE TABLE a2 (id int);")},
		"000001_a.down.sql": {Data: []byte("DROP TABLE a2; DROP TABLE a;")},
		"000002_b.up.sql":   {Data: []byte("CREATE TABLE b (id int);")},
		"000002_b.down.sql": {Data: []byte("DROP TABLE b;")},
		"000003_c.up.sql":   {Data: []byte("CREATE TABLE c (id int);")},
		"000003_c.down.sql": {Data: []byte("DROP TABLE c;")},
	}
}

func tableExists(t *testing.T, p *pgxpool.Pool, name string) bool {
	t.Helper()
	var ok bool
	err := p.QueryRow(context.Background(),
		"SELECT EXISTS (SELECT 1 FROM information_schema.tables WHERE table_schema = current_schema() AND table_name = $1)", name).Scan(&ok)
	if err != nil {
		t.Fatal(err)
	}
	return ok
}

func TestRunnerUpDownForce(t *testing.T) {
	ctx := context.Background()
	p := isolatedPool(t)
	ms, err := migrate.Load(fixture())
	if err != nil {
		t.Fatal(err)
	}
	r := migrate.New(p, ms)

	if n, err := r.Up(ctx); err != nil || n != 3 {
		t.Fatalf("Up() = %d, %v; ingin 3, nil", n, err)
	}
	if st, _ := r.Status(ctx); st.Version != 3 || !st.Applied || st.Dirty {
		t.Fatalf("status setelah Up = %+v", st)
	}
	if n, err := r.Up(ctx); err != nil || n != 0 {
		t.Fatalf("Up() kedua harus no-op, dapat %d, %v", n, err)
	}

	if n, err := r.Down(ctx, 2); err != nil || n != 2 {
		t.Fatalf("Down(2) = %d, %v", n, err)
	}
	if st, _ := r.Status(ctx); st.Version != 1 {
		t.Fatalf("versi setelah Down(2) = %d", st.Version)
	}
	if tableExists(t, p, "b") || tableExists(t, p, "c") || !tableExists(t, p, "a") {
		t.Fatal("tabel tidak sesuai setelah Down(2)")
	}

	if n, err := r.Down(ctx, 5); err != nil || n != 1 {
		t.Fatalf("Down(5) dari versi 1 = %d, %v; ingin 1", n, err)
	}
	if st, _ := r.Status(ctx); st.Applied {
		t.Fatalf("setelah semua down, status harus kosong: %+v", st)
	}

	if _, err := r.Up(ctx); err != nil {
		t.Fatalf("Up() ulang: %v", err)
	}
	if err := r.Force(ctx, 2); err != nil {
		t.Fatal(err)
	}
	if st, _ := r.Status(ctx); st.Version != 2 {
		t.Fatalf("Force(2) → versi %d", st.Version)
	}
	if err := r.Force(ctx, 99); err == nil {
		t.Fatal("Force ke versi tak dikenal harus error")
	}
}

func TestRunnerFailedMigrationRollsBack(t *testing.T) {
	ctx := context.Background()
	p := isolatedPool(t)
	fsys := fixture()
	fsys["000002_b.up.sql"] = &fstest.MapFile{Data: []byte("CREATE TABLE b (id int); SELECT * FROM tabel_tidak_ada;")}
	ms, err := migrate.Load(fsys)
	if err != nil {
		t.Fatal(err)
	}
	r := migrate.New(p, ms)

	n, err := r.Up(ctx)
	if err == nil || !strings.Contains(err.Error(), "000002_b") {
		t.Fatalf("Up() harus gagal di 000002_b, dapat %v", err)
	}
	if n != 1 {
		t.Fatalf("hanya 1 migrasi yang boleh sukses, dapat %d", n)
	}
	if tableExists(t, p, "b") {
		t.Fatal("tabel b harus di-rollback")
	}
	if st, _ := r.Status(ctx); st.Version != 1 || st.Dirty {
		t.Fatalf("status setelah gagal = %+v; ingin versi 1, tidak dirty", st)
	}
}

func TestRunnerRejectsUnknownDatabaseVersion(t *testing.T) {
	ctx := context.Background()
	p := isolatedPool(t)
	ms, _ := migrate.Load(fixture())
	if _, err := migrate.New(p, ms).Up(ctx); err != nil {
		t.Fatal(err)
	}
	older, _ := migrate.Load(fstest.MapFS{
		"000001_a.up.sql":   {Data: []byte("SELECT 1;")},
		"000001_a.down.sql": {Data: []byte("SELECT 1;")},
	})
	if _, err := migrate.New(p, older).Up(ctx); err == nil || !strings.Contains(err.Error(), "tidak dikenal") {
		t.Fatalf("binary lama harus menolak versi DB yang lebih baru, dapat %v", err)
	}
}

func TestRealMigrationsUpDownUp(t *testing.T) {
	ctx := context.Background()
	p := isolatedPool(t)
	ms, err := migrate.Load(migrations.FS)
	if err != nil {
		t.Fatal(err)
	}
	r := migrate.New(p, ms)
	if _, err := r.Up(ctx); err != nil {
		t.Fatalf("up: %v", err)
	}
	if _, err := r.Down(ctx, len(ms)); err != nil {
		t.Fatalf("down: %v", err)
	}
	if _, err := r.Up(ctx); err != nil {
		t.Fatalf("up ulang: %v", err)
	}
}
