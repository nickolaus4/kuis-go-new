package auth

import (
	"context"
	"errors"
	"hash/crc32"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

type userDTO struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Role       string    `json:"role"`
	GradeLevel *int16    `json:"grade_level"`
	CreatedAt  time.Time `json:"created_at"`
}

func userResponse(u sqlcdb.User) gin.H {
	return gin.H{"user": userDTO{u.ID, u.Name, u.Email, u.Role, u.GradeLevel, u.CreatedAt.UTC()}}
}

func client(c *gin.Context) clientInfo {
	return clientInfo{userAgent: c.Request.UserAgent(), ip: c.ClientIP()}
}

func (h *Handler) register(c *gin.Context) error {
	var req struct {
		Name            string `json:"name"`
		Email           string `json:"email"`
		Password        string `json:"password"`
		GradeLevel      *int16 `json:"grade_level"`
		GuardianConsent bool   `json:"guardian_consent"`
	}
	if err := httpx.BindJSON(c, &req); err != nil {
		return err
	}
	name, email := strings.TrimSpace(req.Name), normalizeEmail(req.Email)
	errs := identityErrors(name, email, req.Password)
	if req.GradeLevel == nil || *req.GradeLevel < 7 || *req.GradeLevel > 9 {
		errs = append(errs, httpx.FieldError{Field: "grade_level", Message: "pilih kelas 7, 8, atau 9"})
	}
	if !req.GuardianConsent {
		errs = append(errs, httpx.FieldError{Field: "guardian_consent", Message: "persetujuan orang tua/wali wajib diberikan"})
	}
	if len(errs) > 0 {
		return httpx.Validation(errs...)
	}

	hash, err := hashPassword(req.Password)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()
	now := time.Now()
	var user sqlcdb.User
	var token string
	err = db.WithTx(ctx, h.svc.pool, func(q *sqlcdb.Queries) (err error) {
		user, err = createUser(ctx, q, sqlcdb.CreateUserParams{
			Name: name, Email: email, Role: RoleStudent, GradeLevel: req.GradeLevel, GuardianConsentAt: &now, PasswordHash: hash,
		})
		if err != nil {
			return err
		}
		token, err = h.svc.createSession(ctx, q, user.ID, client(c))
		return err
	})
	if err != nil {
		return err
	}
	h.setCookie(c, token, int(h.svc.ttl.Seconds()))
	httpx.OK(c, http.StatusCreated, userResponse(user))
	return nil
}

func (h *Handler) login(c *gin.Context) error {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
		Portal   string `json:"portal" binding:"omitempty,oneof=student admin"`
	}
	if err := httpx.BindJSON(c, &req); err != nil {
		return err
	}
	email := normalizeEmail(req.Email)
	lock := &h.loginLocks[crc32.ChecksumIEEE([]byte(email))%uint32(len(h.loginLocks))]
	lock.Lock()
	defer lock.Unlock()
	if wait := h.failures.peek(email); wait > 0 {
		return rateLimited(c, wait)
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancel()
	q := sqlcdb.New(h.svc.pool)
	user, err := q.GetUserByEmail(ctx, email)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	found := err == nil
	hash := dummyHash
	if found {
		hash = []byte(user.PasswordHash)
	}
	if bcrypt.CompareHashAndPassword(hash, []byte(req.Password)) != nil || !found {
		h.failures.take(email)
		return errInvalidCredentials
	}
	if !user.IsActive {
		return errAccountDisabled
	}
	if req.Portal == "admin" && user.Role != RoleAdmin {
		return errNotAdmin
	}

	// Context baru: perbandingan bcrypt di atas tidak boleh memakan jatah timeout query.
	ctx, cancelSession := context.WithTimeout(c.Request.Context(), queryTimeout)
	defer cancelSession()
	token, err := h.svc.createSession(ctx, q, user.ID, client(c))
	if err != nil {
		return err
	}
	if err := q.UpdateUserLastLogin(ctx, user.ID); err != nil {
		return err
	}
	h.setCookie(c, token, int(h.svc.ttl.Seconds()))
	httpx.OK(c, http.StatusOK, userResponse(user))
	return nil
}

func (h *Handler) logout(c *gin.Context) error {
	if token, err := c.Cookie(CookieName); err == nil && token != "" {
		ctx, cancel := context.WithTimeout(c.Request.Context(), queryTimeout)
		defer cancel()
		if err := sqlcdb.New(h.svc.pool).DeleteSessionByTokenHash(ctx, hashToken(token)); err != nil {
			return err
		}
	}
	h.setCookie(c, "", -1)
	httpx.NoContent(c)
	return nil
}
