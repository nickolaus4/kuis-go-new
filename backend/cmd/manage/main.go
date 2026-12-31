// Command manage adalah CLI operasional MathSMP.
//
//	manage migrate up                 jalankan semua migrasi yang tertunda
//	manage migrate down [N]           batalkan N migrasi terakhir (default 1)
//	manage migrate status             tampilkan versi & daftar migrasi
//	manage migrate force V            set versi tanpa menjalankan SQL (V=-1 → kosong)
//	manage migrate new NAMA           buat pasangan file migrasi baru di ./migrations
//	manage healthcheck [URL]          cek /readyz (dipakai healthcheck Docker; default http://127.0.0.1:8080/readyz)
//
// Perintah migrate membaca DATABASE_URL dari environment (atau flag -database).
// Subcommand akun admin & seeder ditambahkan pada task T-103 dan T-207.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"time"

	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/migrate"
	"mathsmp/backend/migrations"
)

const usage = `Pemakaian:
  manage migrate up
  manage migrate down [N]
  manage migrate status
  manage migrate force V
  manage migrate new NAMA [-dir migrations]
  manage migrate export [-from V] [-down]
  manage healthcheck [URL]
  manage admin create --name "..." --email ...
  manage admin reset-password --email ...
  manage admin list
  manage seed dev
  manage seed reset
  manage seed load

Flag global untuk migrate:
  -database URL   override DATABASE_URL`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Println(usage)
		return errors.New("subcommand wajib diisi")
	}
	switch args[0] {
	case "migrate":
		return runMigrate(args[1:])
	case "admin":
		return runAdmin(args[1:])
	case "seed":
		return runSeed(args[1:])
	case "healthcheck":
		return runHealthcheck(args[1:])
	case "help", "-h", "--help":
		fmt.Println(usage)
		return nil
	default:
		fmt.Println(usage)
		return fmt.Errorf("subcommand tidak dikenal: %q", args[0])
	}
}

func runMigrate(args []string) error {
	fs := flag.NewFlagSet("migrate", flag.ContinueOnError)
	dsn := fs.String("database", os.Getenv("DATABASE_URL"), "URL database (default dari DATABASE_URL)")
	dir := fs.String("dir", "migrations", "direktori file migrasi (khusus `migrate new`)")
	from := fs.Int64("from", 0, "versi awal (khusus `migrate export`)")
	down := fs.Bool("down", false, "SQL rollback penuh (khusus `migrate export`)")
	// -down tidak bernilai; jadikan -down=true agar reorderFlags tidak memakan argumen berikutnya.
	for i, a := range args {
		if a == "-down" {
			args[i] = "-down=true"
		}
	}
	if err := fs.Parse(reorderFlags(args)); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		return errors.New("perintah migrate wajib diisi: up | down | status | force | new")
	}

	if rest[0] == "new" {
		if len(rest) != 2 {
			return errors.New("pemakaian: manage migrate new NAMA (huruf kecil, angka, underscore)")
		}
		return newMigration(*dir, rest[1])
	}

	if rest[0] == "export" { // tidak butuh database
		ms, err := migrate.Load(migrations.FS)
		if err != nil {
			return err
		}
		sql, err := migrate.Export(ms, *from, *down)
		if err != nil {
			return err
		}
		fmt.Print(sql)
		return nil
	}

	if *dsn == "" {
		return errors.New("DATABASE_URL belum di-set (atau gunakan -database)")
	}

	ms, err := migrate.Load(migrations.FS)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	pool, err := db.NewPool(ctx, *dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := db.WaitReady(ctx, pool, 30*time.Second); err != nil {
		return fmt.Errorf("database tidak dapat dijangkau: %w", err)
	}

	r := migrate.New(pool, ms)
	r.Logf = func(format string, a ...any) { fmt.Printf(format+"\n", a...) }

	switch rest[0] {
	case "up":
		n, err := r.Up(ctx)
		if err != nil {
			return err
		}
		fmt.Printf("selesai: %d migrasi diterapkan\n", n)
		return printStatus(ctx, r)
	case "down":
		steps := 1
		if len(rest) > 1 {
			if steps, err = strconv.Atoi(rest[1]); err != nil || steps < 1 {
				return errors.New("nilai N harus bilangan bulat >= 1")
			}
		}
		n, err := r.Down(ctx, steps)
		if err != nil {
			return err
		}
		fmt.Printf("selesai: %d migrasi dibatalkan\n", n)
		return printStatus(ctx, r)
	case "status", "version":
		return printStatus(ctx, r)
	case "force":
		if len(rest) != 2 {
			return errors.New("pemakaian: manage migrate force V")
		}
		v, err := strconv.ParseInt(rest[1], 10, 64)
		if err != nil {
			return errors.New("nilai V harus bilangan bulat")
		}
		if err := r.Force(ctx, v); err != nil {
			return err
		}
		return printStatus(ctx, r)
	default:
		return fmt.Errorf("perintah migrate tidak dikenal: %q", rest[0])
	}
}

func printStatus(ctx context.Context, r *migrate.Runner) error {
	st, err := r.Status(ctx)
	if err != nil {
		return err
	}
	if st.Applied {
		dirty := ""
		if st.Dirty {
			dirty = " (DIRTY)"
		}
		fmt.Printf("versi database: %d%s\n", st.Version, dirty)
	} else {
		fmt.Println("versi database: (belum ada migrasi)")
	}
	for _, m := range r.Migrations() {
		mark := "[ ]"
		if st.Applied && m.Version <= st.Version {
			mark = "[x]"
		}
		fmt.Printf("  %s %06d_%s\n", mark, m.Version, m.Name)
	}
	return nil
}

var nameRe = regexp.MustCompile(`^[a-z0-9_]+$`)

func newMigration(dir, name string) error {
	if !nameRe.MatchString(name) {
		return errors.New("nama migrasi hanya boleh huruf kecil, angka, dan underscore")
	}
	ms, err := migrate.Load(os.DirFS(dir))
	if err != nil {
		return err
	}
	next := int64(1)
	if len(ms) > 0 {
		next = ms[len(ms)-1].Version + 1
	}
	base := fmt.Sprintf("%06d_%s", next, name)
	for _, suffix := range []string{".up.sql", ".down.sql"} {
		path := filepath.Join(dir, base+suffix)
		content := fmt.Sprintf("-- %s%s\n-- Tulis SQL di sini. File .down.sql harus membatalkan .up.sql secara penuh.\n", base, suffix)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil { //nolint:gosec // file migrasi harus bisa dibaca
			return err
		}
		fmt.Println("dibuat:", path)
	}
	return nil
}

func runHealthcheck(args []string) error {
	url := "http://127.0.0.1:8080/readyz"
	if len(args) > 0 {
		url = args[0]
	}
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil) //nolint:gosec // URL dari operator CLI
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(req) //nolint:gosec // URL dari operator CLI
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s mengembalikan status %d", url, resp.StatusCode)
	}
	return nil
}

// reorderFlags memindahkan flag (-x nilai) ke depan agar `migrate new nama -dir x` juga bekerja.
func reorderFlags(args []string) []string {
	var flags, rest []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if len(a) > 1 && a[0] == '-' && a != "-1" && !isNumber(a) {
			flags = append(flags, a)
			if i+1 < len(args) && !containsEq(a) {
				flags = append(flags, args[i+1])
				i++
			}
			continue
		}
		rest = append(rest, a)
	}
	return append(flags, rest...)
}

func isNumber(s string) bool {
	_, err := strconv.ParseInt(s, 10, 64)
	return err == nil
}

func containsEq(s string) bool {
	for _, r := range s {
		if r == '=' {
			return true
		}
	}
	return false
}
