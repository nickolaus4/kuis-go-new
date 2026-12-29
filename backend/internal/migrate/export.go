package migrate

import (
	"fmt"
	"slices"
	"strings"
)

const rule = "-- ---------------------------------------------------------------------\n"
const banner = "-- =====================================================================\n"

// Export menghasilkan SQL siap psql untuk migrasi setelah versi from (0 = database kosong).
// down=true menghasilkan rollback penuh dari versi terbaru (from diabaikan).
func Export(ms []Migration, from int64, down bool) (string, error) {
	if len(ms) == 0 {
		return "", fmt.Errorf("migrate: tidak ada migrasi")
	}
	last := ms[len(ms)-1]
	var pending []Migration
	for _, m := range ms {
		if down || m.Version > from {
			pending = append(pending, m)
		}
	}
	if len(pending) == 0 {
		return "", fmt.Errorf("migrate: tidak ada migrasi setelah versi %d", from)
	}

	var b strings.Builder
	b.WriteString(banner)
	if down {
		fmt.Fprintf(&b, "-- MathSMP — ROLLBACK penuh: menghapus SEMUA tabel & data aplikasi.\n"+
			"-- Dibuat otomatis dari backend/migrations (`make db-export`).\n"+
			"-- Hanya berjalan jika database berada di versi %d (%06d_%s).\n", last.Version, last.Version, last.Name)
	} else {
		b.WriteString("-- MathSMP — skema database (dibuat otomatis dari backend/migrations).\n" +
			"-- JANGAN diedit manual; jalankan `make db-export` untuk membuat ulang.\n--\n")
		if from == 0 {
			fmt.Fprintf(&b, "-- Untuk database KOSONG. Hasil: versi migrasi %d (%06d_%s).\n", last.Version, last.Version, last.Name)
		} else {
			fmt.Fprintf(&b, "-- Upgrade dari versi %d ke versi %d (%06d_%s).\n", from, last.Version, last.Version, last.Name)
		}
		b.WriteString("-- Berisi:\n")
		for _, m := range pending {
			fmt.Fprintf(&b, "--   %06d_%s\n", m.Version, m.Name)
		}
	}
	b.WriteString(banner + "\nBEGIN;\n\n")

	if !down {
		b.WriteString("CREATE TABLE IF NOT EXISTS schema_migrations (\n" +
			"  version bigint NOT NULL PRIMARY KEY,\n  dirty   boolean NOT NULL\n);\n\n")
	}
	expected, cond := from, "v IS DISTINCT FROM %d"
	if down {
		expected = last.Version
	}
	message := fmt.Sprintf("'File ini untuk database versi %d, versi saat ini: %%.', coalesce(v::text, 'kosong')", expected)
	if expected == 0 {
		cond = "v IS NOT NULL"
		message = "'Database sudah berisi migrasi (versi %). File ini hanya untuk database kosong; gunakan file upgrade atau `make migrate-up`.', v"
	} else {
		cond = fmt.Sprintf(cond, expected)
	}
	fmt.Fprintf(&b, "DO $guard$\nDECLARE v bigint;\nBEGIN\n  SELECT version INTO v FROM schema_migrations LIMIT 1;\n"+
		"  IF %s THEN\n    RAISE EXCEPTION %s;\n  END IF;\nEND\n$guard$;\n\n", cond, message)

	if down {
		slices.Reverse(pending)
		for _, m := range pending {
			fmt.Fprintf(&b, "-- %06d_%s (down)\n%s\n\n", m.Version, m.Name, strings.TrimSpace(m.Down))
		}
		b.WriteString("DELETE FROM schema_migrations;\n\n")
	} else {
		for _, m := range pending {
			fmt.Fprintf(&b, "%s-- %06d_%s\n%s%s\n\n", rule, m.Version, m.Name, rule, strings.TrimSpace(m.Up))
		}
		fmt.Fprintf(&b, "DELETE FROM schema_migrations;\nINSERT INTO schema_migrations (version, dirty) VALUES (%d, false);\n\n", last.Version)
	}
	b.WriteString("COMMIT;\n")
	return b.String(), nil
}
