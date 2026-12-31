package admin

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

type grantItem struct {
	ID        uuid.UUID  `json:"id"`
	StartsAt  time.Time  `json:"starts_at"`
	EndsAt    time.Time  `json:"ends_at"`
	Note      string     `json:"note"`
	RevokedAt *time.Time `json:"revoked_at"`
	CreatedAt time.Time  `json:"created_at"`
}

func (h *Handler) grantPremium(c *gin.Context) error {
	id, err := pathID(c, "id")
	if err != nil {
		return err
	}
	var req struct {
		Months int32  `json:"months" binding:"required,min=1,max=12"`
		Note   string `json:"note" binding:"max=500"`
	}
	if err := httpx.BindJSON(c, &req); err != nil {
		return err
	}
	// PostgreSQL menolak byte NUL di kolom teks.
	if strings.ContainsRune(req.Note, 0) {
		return httpx.Validation(httpx.FieldError{Field: "note", Message: "karakter tidak valid"})
	}
	var admin uuid.NullUUID
	if user, ok := auth.CurrentUser(c); ok {
		admin = uuid.NullUUID{UUID: user.ID, Valid: true}
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	err = db.WithTx(ctx, h.pool, func(q *sqlcdb.Queries) error {
		// Kunci baris siswa agar dua grant bersamaan tetap menumpuk.
		if _, err := q.LockStudent(ctx, id); err != nil {
			return notFound(err)
		}
		return q.CreatePremiumGrant(ctx, sqlcdb.CreatePremiumGrantParams{
			UserID: id, Months: req.Months, Note: strings.TrimSpace(req.Note), GrantedBy: admin,
		})
	})
	if err != nil {
		return err
	}
	return respondStudent(ctx, c, sqlcdb.New(h.pool), id)
}

func (h *Handler) revokePremium(c *gin.Context) error {
	id, err := pathID(c, "id")
	if err != nil {
		return err
	}
	grant, err := pathID(c, "grantId")
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	n, err := q.RevokePremiumGrant(ctx, sqlcdb.RevokePremiumGrantParams{ID: grant, UserID: id})
	if err != nil {
		return err
	}
	if n == 0 {
		return httpx.NotFound()
	}
	return respondStudent(ctx, c, q, id)
}
