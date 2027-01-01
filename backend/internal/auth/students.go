package auth

import (
	"context"
	"strings"
	"time"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

// ValidateStudent memakai aturan registrasi untuk data siswa baru (di luar persetujuan wali).
func ValidateStudent(name, email, password string, grade *int16) []httpx.FieldError {
	errs := identityErrors(strings.TrimSpace(name), normalizeEmail(email), password)
	if grade == nil || *grade < 7 || *grade > 9 {
		errs = append(errs, httpx.FieldError{Field: "grade_level", Message: "pilih kelas 7, 8, atau 9"})
	}
	return errs
}

// CreateStudentAccount membuat siswa tanpa sesi; persetujuan wali dicatat sekarang.
func CreateStudentAccount(ctx context.Context, q *sqlcdb.Queries, name, email string, grade *int16, passwordHash string) (sqlcdb.User, error) {
	now := time.Now()
	return createUser(ctx, q, sqlcdb.CreateUserParams{
		Name: strings.TrimSpace(name), Email: normalizeEmail(email), Role: RoleStudent,
		GradeLevel: grade, GuardianConsentAt: &now, PasswordHash: passwordHash,
	})
}
