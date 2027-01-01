package practice

// ponytail: progres tetap di package practice (bukan internal/progress): dua handler, helper sama.
// Pisahkan bila logika progres bertambah.

import (
	"math"
	"net/http"
	"slices"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

const reviewThreshold = 70

type subchapterProgress struct {
	SubchapterID    uuid.UUID  `json:"subchapter_id"`
	SubchapterTitle string     `json:"subchapter_title"`
	ChapterID       uuid.UUID  `json:"chapter_id"`
	ChapterTitle    string     `json:"chapter_title"`
	GradeID         int16      `json:"grade_id"`
	BestScore       int16      `json:"best_score"`
	LastScore       int16      `json:"last_score"`
	AccuracyPct     float64    `json:"accuracy_pct"`
	AttemptsCount   int32      `json:"attempts_count"`
	LastAttemptAt   time.Time  `json:"last_attempt_at"`
	NeedsReview     bool       `json:"needs_review"`
	CanRetry        bool       `json:"can_retry"`
	LastAttemptID   *uuid.UUID `json:"last_attempt_id"`
}

type notStarted struct {
	SubchapterID uuid.UUID `json:"subchapter_id"`
	Title        string    `json:"title"`
	ChapterID    uuid.UUID `json:"chapter_id"`
	ChapterTitle string    `json:"chapter_title"`
}

type progressSummary struct {
	ChaptersAttempted  int     `json:"chapters_attempted"`
	TotalAttempts      int32   `json:"total_attempts"`
	AvgBestScore       float64 `json:"avg_best_score"`
	OverallAccuracyPct float64 `json:"overall_accuracy_pct"`
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func (h *Handler) progress(c *gin.Context) error {
	user := userOf(c)
	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	rows, err := q.ListProgressForUser(ctx, user.ID)
	if err != nil {
		return err
	}
	summary := progressSummary{ChaptersAttempted: len(rows)}
	subchapters := make([]subchapterProgress, len(rows))
	review := []subchapterProgress{}
	var best, correct, answered int
	for i, r := range rows {
		subchapters[i] = subchapterProgress{
			SubchapterID: r.SubchapterID, SubchapterTitle: r.SubchapterTitle, ChapterID: r.ChapterID, ChapterTitle: r.ChapterTitle, GradeID: r.GradeID, BestScore: r.BestScore,
			LastScore: r.LastScore, AccuracyPct: r.AccuracyPct, AttemptsCount: r.AttemptsCount,
			LastAttemptAt: r.LastAttemptAt.UTC(), NeedsReview: r.LastScore < reviewThreshold,
			CanRetry:      !r.RevealAnswers || user.Role == auth.RoleAdmin,
			LastAttemptID: optional(uuid.NullUUID{UUID: r.LastAttemptID, Valid: r.LastAttemptID != uuid.Nil}),
		}
		if subchapters[i].NeedsReview {
			review = append(review, subchapters[i])
		}
		summary.TotalAttempts += r.AttemptsCount
		best += int(r.BestScore)
		correct += int(r.TotalCorrect)
		answered += int(r.TotalAnswered)
	}
	if len(rows) > 0 {
		summary.AvgBestScore = round2(float64(best) / float64(len(rows)))
		summary.OverallAccuracyPct = round2(float64(correct) * 100 / float64(answered))
	}
	slices.SortStableFunc(review, func(a, b subchapterProgress) int { return int(a.LastScore) - int(b.LastScore) })

	todo := []notStarted{}
	if user.GradeLevel != nil {
		list, err := q.ListNotStartedSubchapters(ctx, sqlcdb.ListNotStartedSubchaptersParams{GradeID: *user.GradeLevel, UserID: user.ID})
		if err != nil {
			return err
		}
		for _, r := range list {
			todo = append(todo, notStarted{r.ID, r.Title, r.ChapterID, r.ChapterTitle})
		}
	}
	httpx.OK(c, http.StatusOK, gin.H{"summary": summary, "subchapters": subchapters, "needs_review": review, "not_started": todo})
	return nil
}

type historyItem struct {
	ID              uuid.UUID `json:"id"`
	SubchapterID    uuid.UUID `json:"subchapter_id"`
	SubchapterTitle string    `json:"subchapter_title"`
	ChapterTitle    string    `json:"chapter_title"`
	DifficultyMode  string    `json:"difficulty_mode"`
	Score           int16     `json:"score"`
	CorrectCount    int16     `json:"correct_count"`
	TotalQuestions  int16     `json:"total_questions"`
	CompletedAt     time.Time `json:"completed_at"`
}

func (h *Handler) history(c *gin.Context) error {
	var details []httpx.FieldError
	number := func(field string, def, limit int) int {
		n, err := strconv.Atoi(c.DefaultQuery(field, strconv.Itoa(def)))
		if err != nil || n < 1 || n > limit {
			details = append(details, httpx.FieldError{Field: field, Message: "nilai tidak valid"})
			return def
		}
		return n
	}
	page, size := number("page", 1, math.MaxInt32/100), number("page_size", 20, 100)
	p := sqlcdb.ListSubmittedAttemptsParams{UserID: userOf(c).ID}
	if raw := c.Query("subchapter_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			details = append(details, httpx.FieldError{Field: "subchapter_id", Message: "format UUID tidak valid"})
		}
		p.SubchapterID = uuid.NullUUID{UUID: id, Valid: true}
	}
	if details != nil {
		return httpx.Validation(details...)
	}
	p.RowLimit, p.RowOffset = int32(size), int32((page-1)*size) //nolint:gosec // dibatasi di atas
	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	rows, err := q.ListSubmittedAttempts(ctx, p)
	if err != nil {
		return err
	}
	var total int64
	if len(rows) > 0 {
		total = rows[0].Total
	} else if page > 1 {
		p.RowLimit, p.RowOffset = 1, 0
		first, err := q.ListSubmittedAttempts(ctx, p)
		if err != nil {
			return err
		}
		if len(first) > 0 {
			total = first[0].Total
		}
	}
	items := make([]historyItem, len(rows))
	for i, r := range rows {
		a := r.QuizAttempt
		items[i] = historyItem{a.ID, a.SubchapterID, r.SubchapterTitle, r.ChapterTitle, a.DifficultyMode, *a.Score, *a.CorrectCount, a.TotalQuestions, a.CompletedAt.UTC()}
	}
	httpx.Page(c, items, httpx.PageMeta{Page: page, PageSize: size, Total: total})
	return nil
}
