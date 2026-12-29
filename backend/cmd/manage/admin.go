package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"golang.org/x/term"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

func runAdmin(args []string) error {
	if len(args) == 0 {
		return errors.New("perintah admin wajib diisi: create | reset-password | list")
	}
	cmd := args[0]
	fs := flag.NewFlagSet("admin "+cmd, flag.ContinueOnError)
	name := fs.String("name", "", "nama admin")
	email := fs.String("email", "", "email admin")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL belum di-set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()
	svc := auth.NewService(pool, time.Hour)

	switch cmd {
	case "create", "reset-password":
		password, err := readPassword()
		if err != nil {
			return err
		}
		if cmd == "create" {
			err = svc.CreateAdmin(ctx, *name, *email, password)
		} else {
			err = svc.ResetAdminPassword(ctx, *email, password)
		}
		if err != nil {
			return describe(err)
		}
		fmt.Println("berhasil")
		return nil
	case "list":
		admins, err := sqlcdb.New(pool).ListAdmins(ctx)
		if err != nil {
			return err
		}
		w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
		_, _ = fmt.Fprintln(w, "email\tname\tis_active\tlast_login_at")
		for _, a := range admins {
			last := "-"
			if a.LastLoginAt != nil {
				last = a.LastLoginAt.UTC().Format(time.RFC3339)
			}
			_, _ = fmt.Fprintf(w, "%s\t%s\t%t\t%s\n", a.Email, a.Name, a.IsActive, last)
		}
		return w.Flush()
	default:
		return fmt.Errorf("perintah admin tidak dikenal: %q", cmd)
	}
}

// readPassword memakai ADMIN_PASSWORD, atau prompt tersembunyi dengan konfirmasi.
func readPassword() (string, error) {
	if p := os.Getenv("ADMIN_PASSWORD"); p != "" {
		return p, nil
	}
	var values [2]string
	for i, label := range []string{"Kata sandi: ", "Ulangi kata sandi: "} {
		fmt.Fprint(os.Stderr, label)
		b, err := term.ReadPassword(int(os.Stdin.Fd()))
		fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", fmt.Errorf("membaca kata sandi (atau set ADMIN_PASSWORD): %w", err)
		}
		values[i] = string(b)
	}
	if values[0] != values[1] {
		return "", errors.New("konfirmasi kata sandi tidak sama")
	}
	return values[0], nil
}

// describe menampilkan detail validasi agar pesan CLI jelas.
func describe(err error) error {
	var appErr *httpx.AppError
	if !errors.As(err, &appErr) {
		return err
	}
	msg := appErr.Message
	for _, d := range appErr.Details {
		msg += fmt.Sprintf(" %s: %s.", d.Field, d.Message)
	}
	return errors.New(msg)
}
