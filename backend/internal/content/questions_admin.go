package content

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

const excerptRunes = 120

var (
	difficulties = []string{"EASY", "MEDIUM", "HOTS"}
	statuses     = []string{"active", "published", "draft", "archived"}
)

func (h *Handler) registerQuestions(admin *gin.RouterGroup) {
	g := admin.Group("/questions")
	g.GET("", httpx.H(h.listQuestions))
	g.POST("", httpx.H(h.createQuestion))
	g.GET("/:id", httpx.H(h.getQuestion))
	g.PUT("/:id", httpx.H(h.updateQuestion))
	g.DELETE("/:id", httpx.H(h.archiveQuestion))
	g.PATCH("/:id/publish", httpx.H(h.publishQuestion))
	g.POST("/:id/restore", httpx.H(h.restoreQuestion))
}

type questionItem struct {
	ID              uuid.UUID  `json:"id"`
	SubchapterID    uuid.UUID  `json:"subchapter_id"`
	SubchapterTitle string     `json:"subchapter_title"`
	ChapterID       uuid.UUID  `json:"chapter_id"`
	ChapterName     string     `json:"chapter_title"`
	GradeID         int16      `json:"grade_id"`
	Difficulty      string     `json:"difficulty"`
	Excerpt         string     `json:"question_excerpt"`
	HasImage        bool       `json:"has_image"`
	IsPublished     bool       `json:"is_published"`
	ArchivedAt      *time.Time `json:"archived_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func excerpt(s string) string {
	if r := []rune(s); len(r) > excerptRunes {
		return string(r[:excerptRunes])
	}
	return s
}

// searchPattern membersihkan kata kunci; % dan _ dicari apa adanya. nil = tanpa pencarian.
func searchPattern(raw string) *string {
	s := strings.TrimSpace(strings.ReplaceAll(strings.ToValidUTF8(raw, ""), "\x00", ""))
	if s == "" {
		return nil
	}
	s = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
	return &s
}

func (h *Handler) listQuestions(c *gin.Context) error {
	p := sqlcdb.ListQuestionsAdminParams{Status: c.DefaultQuery("status", "active"), Search: searchPattern(c.Query("q"))}
	var details []httpx.FieldError
	invalid := func(field string) {
		details = append(details, httpx.FieldError{Field: field, Message: "nilai tidak valid"})
	}
	if !slices.Contains(statuses, p.Status) {
		invalid("status")
	}
	if raw := c.Query("difficulty"); raw != "" {
		if !slices.Contains(difficulties, raw) {
			invalid("difficulty")
		}
		p.Difficulty = &raw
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
			invalid("chapter_id")
		}
		p.ChapterID = uuid.NullUUID{UUID: id, Valid: true}
	}
	if raw := c.Query("subchapter_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			invalid("subchapter_id")
		}
		p.SubchapterID = uuid.NullUUID{UUID: id, Valid: true}
	}
	positive := func(field string, def, limit int) int {
		n, err := strconv.Atoi(c.DefaultQuery(field, strconv.Itoa(def)))
		if err != nil || n < 1 || n > limit {
			invalid(field)
			return def
		}
		return n
	}
	page, size := positive("page", 1, math.MaxInt32/100), positive("page_size", 20, 100)
	if details != nil {
		return httpx.Validation(details...)
	}
	p.RowLimit, p.RowOffset = int32(size), int32((page-1)*size) //nolint:gosec // dibatasi di atas

	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	rows, err := q.ListQuestionsAdmin(ctx, p)
	if err != nil {
		return err
	}
	var total int64
	if len(rows) > 0 {
		total = rows[0].Total
	} else if page > 1 {
		// Halaman di luar jangkauan: ambil total dari halaman pertama.
		p.RowLimit, p.RowOffset = 1, 0
		first, err := q.ListQuestionsAdmin(ctx, p)
		if err != nil {
			return err
		}
		if len(first) > 0 {
			total = first[0].Total
		}
	}
	items := make([]questionItem, len(rows))
	for i, r := range rows {
		items[i] = questionItem{
			ID: r.Question.ID, SubchapterID: r.Question.SubchapterID, SubchapterTitle: r.SubchapterTitle, ChapterID: r.ChapterID, ChapterName: r.ChapterTitle, GradeID: r.GradeID,
			Difficulty: r.Question.Difficulty, Excerpt: excerpt(r.Question.QuestionMd),
			HasImage: r.Question.ImageAssetID.Valid, IsPublished: r.Question.IsPublished,
			ArchivedAt: r.Question.ArchivedAt, UpdatedAt: r.Question.UpdatedAt.UTC(),
		}
	}
	httpx.Page(c, items, httpx.PageMeta{Page: page, PageSize: size, Total: total})
	return nil
}
