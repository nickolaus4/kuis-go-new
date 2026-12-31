// Package practice melayani sesi latihan, penilaian, pembahasan, dan progres siswa.
package practice

import (
	"context"
	"errors"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

const statusSubmitted = "SUBMITTED"

// Handler melayani /attempts dan /me/*.
type Handler struct{ pool *pgxpool.Pool }

// NewHandler membuat Handler.
func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool} }

// Register memasang route pada grup yang sudah dilindungi RequireAuth.
func (h *Handler) Register(g *gin.RouterGroup) {
	g.POST("/attempts", httpx.H(h.start))
	g.GET("/attempts/:id", httpx.H(h.get))
	g.PUT("/attempts/:id/answers/:questionId", httpx.H(h.saveAnswer))
	g.POST("/attempts/:id/submit", httpx.H(h.submit))
	g.GET("/attempts/:id/review", httpx.H(h.review))
	g.GET("/me/attempts", httpx.H(h.history))
	g.GET("/me/attempts/active", httpx.H(h.active))
	g.GET("/me/progress", httpx.H(h.progress))
}

func queryCtx(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 5*time.Second)
}

func userOf(c *gin.Context) sqlcdb.User {
	u, _ := auth.CurrentUser(c) // dijamin RequireAuth
	return u
}

func param(c *gin.Context, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		return id, httpx.NotFound()
	}
	return id, nil
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.NotFound()
	}
	return err
}

func imageURL(id uuid.NullUUID) *string {
	if !id.Valid {
		return nil
	}
	url := "/api/v1/media/" + id.UUID.String()
	return &url
}

func label(position int16) string { return string(rune('A' + position - 1)) }

func optional(id uuid.NullUUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	return &id.UUID
}

func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	u := t.UTC()
	return &u
}
