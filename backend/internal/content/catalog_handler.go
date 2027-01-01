package content

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
	"mathsmp/backend/internal/premium"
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
	ID              uuid.UUID `json:"id"`
	Title           string    `json:"title"`
	SortOrder       int32     `json:"sort_order"`
	SubchapterCount int64     `json:"subchapter_count"`
	HasVideo        bool      `json:"has_video"`
	LockedCount     int64     `json:"locked_count"`
}

type catalogSubchapter struct {
	ID             uuid.UUID     `json:"id"`
	Title          string        `json:"title"`
	SortOrder      int32         `json:"sort_order"`
	HasVideo       bool          `json:"has_video"`
	IsPremium      bool          `json:"is_premium"`
	Locked         bool          `json:"locked"`
	QuestionCounts catalogCounts `json:"question_counts"`
}

type catalogDetail struct {
	ID            uuid.UUID           `json:"id"`
	GradeID       int16               `json:"grade_id"`
	GradeName     string              `json:"grade_name"`
	Title         string              `json:"title"`
	DescriptionMd string              `json:"description_md"`
	Subchapters   []catalogSubchapter `json:"subchapters"`
}

type link struct {
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title"`
}

type practiceSettings struct {
	TimeLimitMinutes int16        `json:"time_limit_minutes"`
	RevealAnswers    bool         `json:"reveal_answers"`
	CanStart         bool         `json:"can_start"`
	LastAttempt      *lastAttempt `json:"last_attempt"`
}

type lastAttempt struct {
	ID             uuid.UUID `json:"id"`
	Score          int16     `json:"score"`
	CorrectCount   int16     `json:"correct_count"`
	TotalQuestions int16     `json:"total_questions"`
	CompletedAt    time.Time `json:"completed_at"`
}

type subchapterDetail struct {
	ID             uuid.UUID        `json:"id"`
	Chapter        link             `json:"chapter"`
	GradeID        int16            `json:"grade_id"`
	GradeName      string           `json:"grade_name"`
	Title          string           `json:"title"`
	SummaryMd      *string          `json:"summary_md"`
	YoutubeVideoID *string          `json:"youtube_video_id"`
	IsPremium      bool             `json:"is_premium"`
	Locked         bool             `json:"locked"`
	QuestionCounts catalogCounts    `json:"question_counts"`
	Position       int              `json:"position"`
	TotalInChapter int              `json:"total_in_chapter"`
	Prev           *link            `json:"prev_subchapter"`
	Next           *link            `json:"next_subchapter"`
	Practice       practiceSettings `json:"practice"`
}

// RegisterCatalog memasang route katalog pada grup yang sudah dilindungi RequireAuth.
func (h *Handler) RegisterCatalog(g *gin.RouterGroup) {
	g.GET("/grades", httpx.H(h.catalogGrades))
	g.GET("/grades/:gradeId/chapters", httpx.H(h.catalogChapters))
	g.GET("/chapters/:id", httpx.H(h.catalogChapter))
	g.GET("/subchapters/:id", httpx.H(h.catalogSubchapter))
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

func (h *Handler) premiumStatus(ctx context.Context, c *gin.Context) (premium.Status, error) {
	user, _ := auth.CurrentUser(c)
	return premium.Of(ctx, sqlcdb.New(h.pool), user)
}

func countsOf(r sqlcdb.ListCatalogSubchaptersRow) catalogCounts {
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
	status, err := h.premiumStatus(ctx, c)
	if err != nil {
		return err
	}
	out := make([]catalogChapter, len(rows))
	for i, r := range rows {
		out[i] = catalogChapter{r.ID, r.Title, r.SortOrder, r.SubchapterCount, r.HasVideo, 0}
		if !status.Active {
			out[i].LockedCount = r.PremiumCount
		}
	}
	httpx.OK(c, http.StatusOK, out)
	return nil
}

// visibleChapter mengembalikan bab terbit beserta subbab tampilnya dan nama kelas; selain itu 404.
func visibleChapter(ctx context.Context, q *sqlcdb.Queries, id uuid.UUID) (sqlcdb.Chapter, []sqlcdb.ListCatalogSubchaptersRow, string, error) {
	ch, err := q.GetChapterByID(ctx, id)
	if err != nil {
		return ch, nil, "", notFound(err)
	}
	rows, err := q.ListCatalogSubchapters(ctx, id)
	if err != nil {
		return ch, nil, "", err
	}
	if !ch.IsPublished || ch.ArchivedAt != nil || len(rows) == 0 {
		return ch, nil, "", httpx.NotFound()
	}
	grades, err := q.ListGrades(ctx)
	if err != nil {
		return ch, nil, "", err
	}
	name := ""
	for _, g := range grades {
		if g.ID == ch.GradeID {
			name = g.Name
		}
	}
	return ch, rows, name, nil
}

func (h *Handler) catalogChapter(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	ch, rows, grade, err := visibleChapter(ctx, sqlcdb.New(h.pool), id)
	if err != nil {
		return err
	}
	status, err := h.premiumStatus(ctx, c)
	if err != nil {
		return err
	}
	out := catalogDetail{
		ID: ch.ID, GradeID: ch.GradeID, GradeName: grade, Title: ch.Title, DescriptionMd: ch.DescriptionMd,
		Subchapters: make([]catalogSubchapter, len(rows)),
	}
	for i, r := range rows {
		out.Subchapters[i] = catalogSubchapter{r.ID, r.Title, r.SortOrder, r.HasVideo, r.IsPremium, r.IsPremium && !status.Active, countsOf(r)}
	}
	httpx.OK(c, http.StatusOK, out)
	return nil
}

func (h *Handler) catalogSubchapter(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	row, err := q.GetSubchapterByID(ctx, id)
	if err != nil {
		return notFound(err)
	}
	s := row.Subchapter
	ch, rows, grade, err := visibleChapter(ctx, q, s.ChapterID)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(rows, func(r sqlcdb.ListCatalogSubchaptersRow) bool { return r.ID == id })
	if i < 0 { // draf atau diarsipkan
		return httpx.NotFound()
	}
	status, err := h.premiumStatus(ctx, c)
	if err != nil {
		return err
	}
	out := subchapterDetail{
		ID: s.ID, Chapter: link{ch.ID, ch.Title}, GradeID: ch.GradeID, GradeName: grade, Title: s.Title,
		IsPremium: s.IsPremium, QuestionCounts: countsOf(rows[i]), Position: i + 1, TotalInChapter: len(rows),
		Practice: practiceSettings{TimeLimitMinutes: s.PracticeTimeLimitMinutes, RevealAnswers: s.RevealAnswers, CanStart: true},
	}
	user, _ := auth.CurrentUser(c)
	last, err := q.GetLastSubmittedAttempt(ctx, sqlcdb.GetLastSubmittedAttemptParams{UserID: user.ID, SubchapterID: id})
	switch {
	case err == nil:
		out.Practice.LastAttempt = &lastAttempt{last.ID, *last.Score, *last.CorrectCount, last.TotalQuestions, last.CompletedAt.UTC()}
		out.Practice.CanStart = !s.RevealAnswers || user.Role == auth.RoleAdmin
	case !errors.Is(err, pgx.ErrNoRows):
		return err
	}
	if out.Locked = s.IsPremium && !status.Active; !out.Locked {
		out.SummaryMd, out.YoutubeVideoID = &s.SummaryMd, s.YoutubeVideoID
	}
	if i > 0 {
		out.Prev = &link{rows[i-1].ID, rows[i-1].Title}
	}
	if i < len(rows)-1 {
		out.Next = &link{rows[i+1].ID, rows[i+1].Title}
	}
	httpx.OK(c, http.StatusOK, out)
	return nil
}
