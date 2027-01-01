package content

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

func (h *Handler) registerSubchapters(admin *gin.RouterGroup) {
	g := admin.Group("/subchapters")
	g.GET("", httpx.H(h.listSubchapters))
	g.POST("", httpx.H(h.createSubchapter))
	g.PUT("/reorder", httpx.H(h.reorderSubchapters))
	g.GET("/:id", httpx.H(h.getSubchapter))
	g.PUT("/:id", httpx.H(h.updateSubchapter))
	g.DELETE("/:id", httpx.H(h.archiveSubchapter))
	g.PATCH("/:id/publish", httpx.H(h.publishSubchapter))
	g.POST("/:id/restore", httpx.H(h.restoreSubchapter))
}

type subchapterDTO struct {
	ID                       uuid.UUID      `json:"id"`
	ChapterID                uuid.UUID      `json:"chapter_id"`
	ChapterTitle             string         `json:"chapter_title"`
	GradeID                  int16          `json:"grade_id"`
	Title                    string         `json:"title"`
	SummaryMd                string         `json:"summary_md"`
	YoutubeVideoID           *string        `json:"youtube_video_id"`
	SortOrder                int32          `json:"sort_order"`
	IsPublished              bool           `json:"is_published"`
	IsPremium                bool           `json:"is_premium"`
	PracticeTimeLimitMinutes int16          `json:"practice_time_limit_minutes"`
	RevealAnswers            bool           `json:"reveal_answers"`
	ArchivedAt               *time.Time     `json:"archived_at"`
	QuestionCounts           questionCounts `json:"question_counts"`
	CreatedAt                time.Time      `json:"created_at"`
	UpdatedAt                time.Time      `json:"updated_at"`
}

func subchapterDTOs(ctx context.Context, q *sqlcdb.Queries, rows []sqlcdb.ListSubchaptersAdminRow) ([]subchapterDTO, error) {
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.Subchapter.ID
	}
	counted, err := q.CountQuestionsBySubchapter(ctx, ids)
	if err != nil {
		return nil, err
	}
	counts := map[uuid.UUID]questionCounts{}
	for _, r := range counted {
		n := counts[r.SubchapterID]
		n.Total += r.Total
		n.Published += r.Published
		switch r.Difficulty {
		case "EASY":
			n.ByDifficulty.Easy = r.Published
		case "MEDIUM":
			n.ByDifficulty.Medium = r.Published
		case "HOTS":
			n.ByDifficulty.Hots = r.Published
		}
		counts[r.SubchapterID] = n
	}
	out := make([]subchapterDTO, len(rows))
	for i, r := range rows {
		s := r.Subchapter
		out[i] = subchapterDTO{
			ID: s.ID, ChapterID: s.ChapterID, ChapterTitle: r.ChapterTitle, GradeID: r.GradeID, Title: s.Title,
			SummaryMd: s.SummaryMd, YoutubeVideoID: s.YoutubeVideoID, SortOrder: s.SortOrder,
			IsPublished: s.IsPublished, IsPremium: s.IsPremium, PracticeTimeLimitMinutes: s.PracticeTimeLimitMinutes,
			RevealAnswers: s.RevealAnswers, ArchivedAt: s.ArchivedAt, QuestionCounts: counts[s.ID],
			CreatedAt: s.CreatedAt.UTC(), UpdatedAt: s.UpdatedAt.UTC(),
		}
	}
	return out, nil
}

func respondSubchapter(ctx context.Context, c *gin.Context, q *sqlcdb.Queries, status int, id uuid.UUID) error {
	row, err := q.GetSubchapterByID(ctx, id)
	if err != nil {
		return notFound(err)
	}
	dtos, err := subchapterDTOs(ctx, q, []sqlcdb.ListSubchaptersAdminRow{
		{Subchapter: row.Subchapter, ChapterTitle: row.ChapterTitle, GradeID: row.GradeID},
	})
	if err != nil {
		return err
	}
	httpx.OK(c, status, dtos[0])
	return nil
}

func (h *Handler) listSubchapters(c *gin.Context) error {
	p := sqlcdb.ListSubchaptersAdminParams{Status: c.DefaultQuery("status", "active"), Search: searchPattern(c.Query("q"))}
	var details []httpx.FieldError
	if !slices.Contains(statuses, p.Status) {
		details = append(details, httpx.FieldError{Field: "status", Message: "nilai tidak valid"})
	}
	if raw := c.Query("grade_id"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 16)
		g := int16(n)
		if err != nil || !validGrade(g) {
			details = append(details, gradeError())
		}
		p.GradeID = &g
	}
	if raw := c.Query("chapter_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			details = append(details, httpx.FieldError{Field: "chapter_id", Message: "nilai tidak valid"})
		}
		p.ChapterID = uuid.NullUUID{UUID: id, Valid: true}
	}
	if details != nil {
		return httpx.Validation(details...)
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	rows, err := q.ListSubchaptersAdmin(ctx, p)
	if err != nil {
		return err
	}
	dtos, err := subchapterDTOs(ctx, q, rows)
	if err != nil {
		return err
	}
	httpx.OK(c, http.StatusOK, dtos)
	return nil
}

func (h *Handler) getSubchapter(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	return respondSubchapter(ctx, c, sqlcdb.New(h.pool), http.StatusOK, id)
}
