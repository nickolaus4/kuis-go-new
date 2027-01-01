package admin

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

func (h *Handler) create(c *gin.Context) error {
	var req struct {
		Name            string `json:"name"`
		Email           string `json:"email"`
		GradeLevel      *int16 `json:"grade_level"`
		Password        string `json:"password"`
		GuardianConsent bool   `json:"guardian_consent"`
	}
	if err := httpx.BindJSON(c, &req); err != nil {
		return err
	}
	password, temporary := req.Password, (*string)(nil)
	if password == "" {
		generated, err := temporaryPassword()
		if err != nil {
			return err
		}
		password, temporary = generated, &generated
	}
	errs := auth.ValidateStudent(req.Name, req.Email, password, req.GradeLevel)
	if !req.GuardianConsent {
		errs = append(errs, httpx.FieldError{Field: "guardian_consent", Message: "persetujuan orang tua/wali wajib dikonfirmasi"})
	}
	if len(errs) > 0 {
		return httpx.Validation(errs...)
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	user, err := auth.CreateStudentAccount(ctx, q, req.Name, req.Email, req.GradeLevel, hash)
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	httpx.OK(c, http.StatusCreated, gin.H{
		"student":            student{user.ID, user.Name, user.Email, user.GradeLevel, user.IsActive, user.CreatedAt.UTC(), user.LastLoginAt, 0},
		"temporary_password": temporary,
	})
	return nil
}
