package admin

import (
	"context"
	"crypto/rand"
	"math/big"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

type progressItem struct {
	SubchapterID    uuid.UUID `json:"subchapter_id"`
	SubchapterTitle string    `json:"subchapter_title"`
	ChapterID       uuid.UUID `json:"chapter_id"`
	ChapterTitle    string    `json:"chapter_title"`
	GradeID         int16     `json:"grade_id"`
	BestScore       int16     `json:"best_score"`
	LastScore       int16     `json:"last_score"`
	AccuracyPct     float64   `json:"accuracy_pct"`
	AttemptsCount   int32     `json:"attempts_count"`
	LastAttemptAt   time.Time `json:"last_attempt_at"`
}

type attemptItem struct {
	ID              uuid.UUID `json:"id"`
	SubchapterTitle string    `json:"subchapter_title"`
	ChapterTitle    string    `json:"chapter_title"`
	DifficultyMode  string    `json:"difficulty_mode"`
	Score           int16     `json:"score"`
	CorrectCount    int16     `json:"correct_count"`
	TotalQuestions  int16     `json:"total_questions"`
	CompletedAt     time.Time `json:"completed_at"`
}

func (h *Handler) detail(c *gin.Context) error {
	id, err := pathID(c, "id")
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	return respondStudent(ctx, c, sqlcdb.New(h.pool), id)
}

func respondStudent(ctx context.Context, c *gin.Context, q *sqlcdb.Queries, id uuid.UUID) error {
	r, err := q.GetStudent(ctx, id)
	if err != nil {
		return notFound(err)
	}
	progress, err := q.ListProgressForUser(ctx, id)
	if err != nil {
		return err
	}
	attempts, err := q.ListSubmittedAttempts(ctx, sqlcdb.ListSubmittedAttemptsParams{UserID: id, RowLimit: 20})
	if err != nil {
		return err
	}
	grants, err := q.ListPremiumGrants(ctx, id)
	if err != nil {
		return err
	}
	g := make([]grantItem, len(grants))
	for i, x := range grants {
		g[i] = grantItem{x.ID, x.StartsAt.UTC(), x.EndsAt.UTC(), x.Note, x.RevokedAt, x.CreatedAt.UTC()}
	}
	p := make([]progressItem, len(progress))
	for i, x := range progress {
		p[i] = progressItem{x.SubchapterID, x.SubchapterTitle, x.ChapterID, x.ChapterTitle, x.GradeID, x.BestScore, x.LastScore, x.AccuracyPct, x.AttemptsCount, x.LastAttemptAt.UTC()}
	}
	a := make([]attemptItem, len(attempts))
	for i, x := range attempts {
		t := x.QuizAttempt
		a[i] = attemptItem{t.ID, x.SubchapterTitle, x.ChapterTitle, t.DifficultyMode, *t.Score, *t.CorrectCount, t.TotalQuestions, t.CompletedAt.UTC()}
	}
	httpx.OK(c, http.StatusOK, gin.H{
		"student":        student{r.ID, r.Name, r.Email, r.GradeLevel, r.IsActive, r.CreatedAt.UTC(), r.LastLoginAt, r.AttemptsCount},
		"progress":       p,
		"attempts":       a,
		"premium_grants": g,
	})
	return nil
}

func (h *Handler) update(c *gin.Context) error {
	id, err := pathID(c, "id")
	if err != nil {
		return err
	}
	var req struct {
		IsActive   *bool  `json:"is_active"`
		GradeLevel *int16 `json:"grade_level" binding:"omitempty,oneof=7 8 9"`
	}
	if err := httpx.BindJSON(c, &req); err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	err = db.WithTx(ctx, h.pool, func(q *sqlcdb.Queries) error {
		n, err := q.UpdateStudent(ctx, sqlcdb.UpdateStudentParams{ID: id, IsActive: req.IsActive, GradeLevel: req.GradeLevel})
		if err != nil {
			return err
		}
		if n == 0 {
			return httpx.NotFound()
		}
		if req.IsActive != nil && !*req.IsActive {
			return q.DeleteSessionsByUserID(ctx, id)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return respondStudent(ctx, c, sqlcdb.New(h.pool), id)
}

// Tanpa karakter yang mirip (0/O, 1/l/I).
const passwordAlphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func temporaryPassword() (string, error) {
	b := make([]byte, 12)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(passwordAlphabet))))
		if err != nil {
			return "", err
		}
		b[i] = passwordAlphabet[n.Int64()]
	}
	return string(b), nil
}

func (h *Handler) resetPassword(c *gin.Context) error {
	id, err := pathID(c, "id")
	if err != nil {
		return err
	}
	password, err := temporaryPassword()
	if err != nil {
		return err
	}
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	err = db.WithTx(ctx, h.pool, func(q *sqlcdb.Queries) error {
		if _, err := q.GetStudent(ctx, id); err != nil {
			return notFound(err)
		}
		if err := q.UpdateUserPassword(ctx, sqlcdb.UpdateUserPasswordParams{ID: id, PasswordHash: hash}); err != nil {
			return err
		}
		return q.DeleteSessionsByUserID(ctx, id)
	})
	if err != nil {
		return err
	}
	c.Header("Cache-Control", "no-store")
	httpx.OK(c, http.StatusOK, gin.H{"temporary_password": password})
	return nil
}
