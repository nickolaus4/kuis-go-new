package content

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

type difficultyCounts struct {
	Easy   int64 `json:"EASY"`
	Medium int64 `json:"MEDIUM"`
	Hots   int64 `json:"HOTS"`
}

type questionCounts struct {
	Total        int64            `json:"total"`
	Published    int64            `json:"published"`
	ByDifficulty difficultyCounts `json:"by_difficulty"` // hanya soal terbit
}

type chapterDTO struct {
	ID             uuid.UUID      `json:"id"`
	GradeID        int16          `json:"grade_id"`
	Title          string         `json:"title"`
	SummaryMd      string         `json:"summary_md"`
	YoutubeVideoID *string        `json:"youtube_video_id"`
	SortOrder      int32          `json:"sort_order"`
	IsPublished    bool           `json:"is_published"`
	ArchivedAt     *time.Time     `json:"archived_at"`
	QuestionCounts questionCounts `json:"question_counts"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
}

func toDTOs(ctx context.Context, q *sqlcdb.Queries, chapters []sqlcdb.Chapter) ([]chapterDTO, error) {
	ids := make([]uuid.UUID, len(chapters))
	for i, ch := range chapters {
		ids[i] = ch.ID
	}
	rows, err := q.CountQuestionsByChapter(ctx, ids)
	if err != nil {
		return nil, err
	}
	counts := map[uuid.UUID]questionCounts{}
	for _, r := range rows {
		n := counts[r.ChapterID]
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
		counts[r.ChapterID] = n
	}
	out := make([]chapterDTO, len(chapters))
	for i, ch := range chapters {
		out[i] = chapterDTO{
			ID: ch.ID, GradeID: ch.GradeID, Title: ch.Title, SummaryMd: ch.SummaryMd,
			YoutubeVideoID: ch.YoutubeVideoID, SortOrder: ch.SortOrder, IsPublished: ch.IsPublished,
			ArchivedAt: ch.ArchivedAt, QuestionCounts: counts[ch.ID],
			CreatedAt: ch.CreatedAt.UTC(), UpdatedAt: ch.UpdatedAt.UTC(),
		}
	}
	return out, nil
}

func respond(ctx context.Context, c *gin.Context, q *sqlcdb.Queries, status int, ch sqlcdb.Chapter) error {
	dtos, err := toDTOs(ctx, q, []sqlcdb.Chapter{ch})
	if err != nil {
		return err
	}
	httpx.OK(c, status, dtos[0])
	return nil
}

func (h *Handler) list(c *gin.Context) error {
	params := sqlcdb.ListChaptersAdminParams{Status: c.DefaultQuery("status", "active")}
	var details []httpx.FieldError
	if !slices.Contains([]string{"active", "published", "draft", "archived"}, params.Status) {
		details = append(details, httpx.FieldError{Field: "status", Message: "nilai tidak valid"})
	}
	if raw := c.Query("grade_id"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 16)
		g := int16(n)
		if err != nil || !validGrade(g) {
			details = append(details, gradeError())
		}
		params.GradeID = &g
	}
	if details != nil {
		return httpx.Validation(details...)
	}
	search := strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(c.Query("q"), ""), "\x00", ""))
	if search != "" {
		// % dan _ dicari apa adanya, bukan sebagai wildcard.
		search = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(search)
		params.Search = &search
	}

	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	rows, err := q.ListChaptersAdmin(ctx, params)
	if err != nil {
		return err
	}
	dtos, err := toDTOs(ctx, q, rows)
	if err != nil {
		return err
	}
	httpx.OK(c, http.StatusOK, dtos)
	return nil
}

func (h *Handler) get(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	ch, err := q.GetChapterByID(ctx, id)
	if err != nil {
		return notFound(err)
	}
	return respond(ctx, c, q, http.StatusOK, ch)
}
