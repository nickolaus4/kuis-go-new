// Package migrations menyimpan file migrasi SQL yang di-embed ke binary.
//
// Format nama: NNNNNN_nama.up.sql dan NNNNNN_nama.down.sql (kompatibel golang-migrate).
// Jangan pernah mengubah file migrasi yang sudah di-commit; buat migrasi baru.
package migrations

import "embed"

// FS berisi seluruh file *.sql di direktori ini.
//
//go:embed *.sql
var FS embed.FS
