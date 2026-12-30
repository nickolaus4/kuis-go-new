package content

import (
	"net/http"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

type catalogGrade struct {
	ID           int16  `json:"id"`
	Name         string `json:"name"`
	ChapterCount int64  `json:"chapter_count"`
}

type catalogCounts struct {
	Easy   int64 `json:"EASY"`
	Medium int64 `json:"MEDIUM"`
	Hots   int64 `json:"HOTS"`
	Total  int64 `json:"total"`
}

type catalogChapter struct {
	ID             uuid.UUID     `json:"id"`
	Title          string        `json:"title"`
	SortOrder      int32         `json:"sort_order"`
	HasVideo       bool          `json:"has_video"`
	QuestionCounts catalogCounts `json:"question_counts"`
}

type chapterLink struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
}

type catalogDetail struct {
	ID             uuid.UUID     `json:"id"`
	GradeID        int16         `json:"grade_id"`
	GradeName      string        `json:"grade_name"`
	Title          string        `json:"title"`
	SummaryMd      string        `json:"summary_md"`
	YoutubeVideoID *string       `json:"youtube_video_id"`
	QuestionCounts catalogCounts `json:"question_counts"`
	Prev           *chapterLink  `json:"prev_chapter"`
	Next           *chapterLink  `json:"next_chapter"`
}

// RegisterCatalog memasang route katalog pada grup yang sudah dilindungi RequireAuth.
func (h *Handler) RegisterCatalog(g *gin.RouterGroup) {
	g.GET("/grades", httpx.H(h.catalogGrades))
	g.GET("/grades/:gradeId/chapters", httpx.H(h.catalogChapters))
	g.GET("/chapters/:id", httpx.H(h.catalogChapter))
}

func (h *Handler) catalogGrades(c *gin.Context) error {
	ctx, cancel := queryCtx(c)
	defer cancel()
	rows, err := sqlcdb.New(h.pool).ListCatalogGrades(ctx)
	if err != nil {
		return err
	}
	out := make([]catalogGrade, len(rows))
	for i, r := range rows {
		out[i] = catalogGrade{r.ID, r.Name, r.ChapterCount}
	}
	httpx.OK(c, http.StatusOK, out)
	return nil
}

func countsOf(r sqlcdb.ListCatalogChaptersRow) catalogCounts {
	return catalogCounts{Easy: r.Easy, Medium: r.Medium, Hots: r.Hots, Total: r.Total}
}

func (h *Handler) catalogChapters(c *gin.Context) error {
	n, err := strconv.ParseInt(c.Param("gradeId"), 10, 16)
	if err != nil || !validGrade(int16(n)) {
		return httpx.NotFound()
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	rows, err := sqlcdb.New(h.pool).ListCatalogChapters(ctx, int16(n))
	if err != nil {
		return err
	}
	out := make([]catalogChapter, len(rows))
	for i, r := range rows {
		out[i] = catalogChapter{r.ID, r.Title, r.SortOrder, r.HasVideo, countsOf(r)}
	}
	httpx.OK(c, http.StatusOK, out)
	return nil
}

func (h *Handler) catalogChapter(c *gin.Context) error {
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
	// Daftar bab terbit sekelas: sumber hitungan sekaligus tetangga sebelum/sesudah.
	rows, err := q.ListCatalogChapters(ctx, ch.GradeID)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(rows, func(r sqlcdb.ListCatalogChaptersRow) bool { return r.ID == id })
	if i < 0 { // draf atau diarsipkan
		return httpx.NotFound()
	}
	grades, err := q.ListGrades(ctx)
	if err != nil {
		return err
	}
	out := catalogDetail{
		ID: ch.ID, GradeID: ch.GradeID, Title: ch.Title, SummaryMd: ch.SummaryMd,
		YoutubeVideoID: ch.YoutubeVideoID, QuestionCounts: countsOf(rows[i]),
	}
	for _, g := range grades {
		if g.ID == ch.GradeID {
			out.GradeName = g.Name
		}
	}
	if i > 0 {
		out.Prev = &chapterLink{rows[i-1].ID, rows[i-1].Title}
	}
	if i < len(rows)-1 {
		out.Next = &chapterLink{rows[i+1].ID, rows[i+1].Title}
	}
	httpx.OK(c, http.StatusOK, out)
	return nil
}
