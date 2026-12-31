package auth

// Akun mandiri (PATCH /me, PUT /me/password) dan helper password untuk package admin.

import (
	"context"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

// HashPassword membuat hash bcrypt dengan cost aplikasi.
func HashPassword(password string) (string, error) { return hashPassword(password) }

func (h *Handler) updateMe(c *gin.Context) error {
	var req struct {
		Name       *string `json:"name"`
		GradeLevel *int16  `json:"grade_level"`
	}
	if err := httpx.BindJSON(c, &req); err != nil {
		return err
	}
	user, _ := CurrentUser(c)
	var errs []httpx.FieldError
	if req.Name != nil {
		name := strings.TrimSpace(*req.Name)
		if n := utf8.RuneCountInString(name); n < 2 || n > 100 || strings.ContainsRune(name, 0) {
			errs = append(errs, httpx.FieldError{Field: "name", Message: "harus 2-100 karakter"})
		}
		req.Name = &name
	}
	if g := req.GradeLevel; g != nil && (user.Role != RoleStudent || *g < 7 || *g > 9) {
		errs = append(errs, httpx.FieldError{Field: "grade_level", Message: "pilih kelas 7, 8, atau 9 (khusus siswa)"})
	}
	if errs != nil {
		return httpx.Validation(errs...)
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()
	updated, err := sqlcdb.New(h.svc.pool).UpdateProfile(ctx, sqlcdb.UpdateProfileParams{ID: user.ID, Name: req.Name, GradeLevel: req.GradeLevel})
	if err != nil {
		return err
	}
	httpx.OK(c, http.StatusOK, userResponse(updated))
	return nil
}

func (h *Handler) changePassword(c *gin.Context) error {
	var req struct {
		Current string `json:"current_password" binding:"required"`
		New     string `json:"new_password" binding:"required"`
	}
	if err := httpx.BindJSON(c, &req); err != nil {
		return err
	}
	user, _ := CurrentUser(c)
	// Batas tebakan yang sama dengan login: sesi curian tidak boleh bisa menebak sandi tanpa henti.
	if wait := h.failures.peek(user.Email); wait > 0 {
		return rateLimited(c, wait)
	}
	if errs := passwordErrors(req.New); errs != nil {
		errs[0].Field = "new_password"
		return httpx.Validation(errs...)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Current)) != nil {
		h.failures.take(user.Email)
		return httpx.Validation(httpx.FieldError{Field: "current_password", Message: "kata sandi saat ini salah"})
	}
	hash, err := hashPassword(req.New)
	if err != nil {
		return err
	}
	token, err := c.Cookie(CookieName)
	if err != nil {
		return httpx.Unauthenticated()
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()
	err = db.WithTx(ctx, h.svc.pool, func(q *sqlcdb.Queries) error {
		if err := q.UpdateUserPassword(ctx, sqlcdb.UpdateUserPasswordParams{ID: user.ID, PasswordHash: hash}); err != nil {
			return err
		}
		return q.DeleteOtherSessions(ctx, sqlcdb.DeleteOtherSessionsParams{UserID: user.ID, KeepTokenHash: hashToken(token)})
	})
	if err != nil {
		return err
	}
	httpx.OK(c, http.StatusOK, gin.H{"ok": true})
	return nil
}
