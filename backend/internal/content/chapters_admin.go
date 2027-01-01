// Package content mengelola konten belajar (bab & soal).
package content

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

const (
	queryTimeout   = 5 * time.Second
	minSummaryRune = 20
)

// Handler melayani /admin/chapters, /admin/subchapters, dan /admin/questions.
type Handler struct{ pool *pgxpool.Pool }

// NewHandler membuat Handler.
func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool: pool} }

// Register memasang route pada grup admin (sudah dilindungi RequireAuth + RequireRole).
func (h *Handler) Register(admin *gin.RouterGroup) {
	g := admin.Group("/chapters")
	g.GET("", httpx.H(h.list))
	g.POST("", httpx.H(h.create))
	g.PUT("/reorder", httpx.H(h.reorder))
	g.GET("/:id", httpx.H(h.get))
	g.PUT("/:id", httpx.H(h.update))
	g.DELETE("/:id", httpx.H(h.archive))
	g.PATCH("/:id/publish", httpx.H(h.publish))
	g.POST("/:id/restore", httpx.H(h.restore))
	h.registerSubchapters(admin)
	h.registerQuestions(admin)
}

func queryCtx(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), queryTimeout)
}

func pathID(c *gin.Context) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return uuid.Nil, httpx.NotFound()
	}
	return id, nil
}

func notFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.NotFound()
	}
	return err
}

func validGrade(g int16) bool { return g >= 7 && g <= 9 }

func gradeError() httpx.FieldError {
	return httpx.FieldError{Field: "grade_id", Message: "pilih kelas 7, 8, atau 9"}
}

// write menjalankan fn dalam transaksi yang memegang kunci tulis konten, sehingga urutan
// (sort_order) dan syarat terbit tidak balapan antar admin.
func (h *Handler) write(ctx context.Context, fn func(q *sqlcdb.Queries) error) error {
	return db.WithTx(ctx, h.pool, func(q *sqlcdb.Queries) error {
		if err := q.LockContentWrites(ctx); err != nil {
			return err
		}
		return fn(q)
	})
}

func titleErrors(title string) error {
	if n := utf8.RuneCountInString(title); n < 3 || n > 150 {
		return publishRequirements([]httpx.FieldError{{Field: "title", Message: "judul harus 3–150 karakter"}})
	}
	return nil
}

func publishErrors(title, summary string) error {
	var details []httpx.FieldError
	if n := utf8.RuneCountInString(title); n < 3 || n > 150 {
		details = append(details, httpx.FieldError{Field: "title", Message: "judul harus 3–150 karakter"})
	}
	if utf8.RuneCountInString(strings.TrimSpace(summary)) < minSummaryRune {
		details = append(details, httpx.FieldError{Field: "summary_md", Message: "ringkasan minimal 20 karakter"})
	}
	if details == nil {
		return nil
	}
	return &httpx.AppError{
		Status: http.StatusUnprocessableEntity, Code: httpx.CodePublishRequirements,
		Message: "Syarat terbit belum terpenuhi.", Details: details,
	}
}
