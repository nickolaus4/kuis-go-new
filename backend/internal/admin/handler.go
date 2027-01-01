// Package admin melayani statistik dan manajemen siswa.
package admin

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

// Handler melayani /admin/stats dan /admin/students.
type Handler struct{ pool *pgxpool.Pool }

// NewHandler membuat Handler.
func NewHandler(pool *pgxpool.Pool) *Handler { return &Handler{pool} }

// Register memasang route pada grup admin (sudah dilindungi RequireAuth + RequireRole).
func (h *Handler) Register(g *gin.RouterGroup) {
	g.GET("/stats", httpx.H(h.stats))
	g.GET("/students", httpx.H(h.list))
	g.POST("/students", httpx.H(h.create))
	g.GET("/students/:id", httpx.H(h.detail))
	g.PATCH("/students/:id", httpx.H(h.update))
	g.POST("/students/:id/reset-password", httpx.H(h.resetPassword))
	g.POST("/students/:id/premium", httpx.H(h.grantPremium))
	g.DELETE("/students/:id/premium/:grantId", httpx.H(h.revokePremium))
}

func queryCtx(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), 5*time.Second)
}

func pathID(c *gin.Context, name string) (uuid.UUID, error) {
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

type hardQuestion struct {
	QuestionID      uuid.UUID `json:"question_id"`
	Excerpt         string    `json:"excerpt"`
	SubchapterTitle string    `json:"subchapter_title"`
	ChapterTitle    string    `json:"chapter_title"`
	Answers         int64     `json:"answers"`
	CorrectRate     float64   `json:"correct_rate"`
}

func (h *Handler) stats(c *gin.Context) error {
	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	s, err := q.AdminStats(ctx)
	if err != nil {
		return err
	}
	grades, err := q.AdminQuestionsByGrade(ctx)
	if err != nil {
		return err
	}
	byGrade := map[string]int64{"7": 0, "8": 0, "9": 0}
	for _, g := range grades {
		byGrade[strconv.Itoa(int(g.GradeID))] = g.Total
	}
	rows, err := q.AdminHardestQuestions(ctx)
	if err != nil {
		return err
	}
	hardest := make([]hardQuestion, len(rows))
	for i, r := range rows {
		hardest[i] = hardQuestion{r.QuestionID, r.Excerpt, r.SubchapterTitle, r.ChapterTitle, r.Answers, r.CorrectRate}
	}
	httpx.OK(c, http.StatusOK, gin.H{
		"students_total":     s.StudentsTotal,
		"students_active_7d": s.StudentsActive7d,
		"attempts_7d":        s.Attempts7d,
		"chapters":           gin.H{"published": s.ChaptersPublished, "draft": s.ChaptersDraft},
		"subchapters":        gin.H{"published": s.SubchaptersPublished, "draft": s.SubchaptersDraft},
		"questions":          gin.H{"published": s.QuestionsPublished, "draft": s.QuestionsDraft, "by_grade": byGrade},
		"hardest_questions":  hardest,
	})
	return nil
}
