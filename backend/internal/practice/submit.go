package practice

import (
	"context"
	"math"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

type progressBrief struct {
	BestScore     int16   `json:"best_score"`
	LastScore     int16   `json:"last_score"`
	AccuracyPct   float64 `json:"accuracy_pct"`
	AttemptsCount int32   `json:"attempts_count"`
}

type submitDTO struct {
	AttemptID       uuid.UUID     `json:"attempt_id"`
	Score           int16         `json:"score"`
	CorrectCount    int16         `json:"correct_count"`
	TotalQuestions  int16         `json:"total_questions"`
	DurationSeconds int64         `json:"duration_seconds"`
	Progress        progressBrief `json:"progress"`
}

func (h *Handler) submit(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	// Body opsional; bila ada harus objek kosong (skor tidak bisa dikirim klien).
	if c.Request.ContentLength != 0 {
		if err := httpx.BindJSON(c, &struct{}{}); err != nil {
			return err
		}
	}
	userID := userOf(c).ID
	ctx, cancel := queryCtx(c)
	defer cancel()
	var out submitDTO
	err = db.WithTx(ctx, h.pool, func(q *sqlcdb.Queries) error {
		// Advisory lock diambil sebelum row lock, urutan yang sama dengan start.
		info, err := q.GetAttemptForUser(ctx, sqlcdb.GetAttemptForUserParams{ID: id, UserID: userID})
		if err != nil {
			return notFound(err)
		}
		subID := info.QuizAttempt.SubchapterID
		if info.RevealAnswers {
			if err := q.LockPracticeSlot(ctx, sqlcdb.LockPracticeSlotParams{UserID: userID, SubchapterID: subID}); err != nil {
				return err
			}
		}
		a, err := finalize(ctx, q, userID, id)
		if err != nil {
			return err
		}
		// Kunci akan terbuka: attempt lain yang masih berjalan ikut ditutup (ADR-019).
		if info.RevealAnswers {
			if err := finalizeOpen(ctx, q, userID, subID, false); err != nil {
				return err
			}
		}
		p, err := q.GetSubchapterProgress(ctx, sqlcdb.GetSubchapterProgressParams{UserID: userID, SubchapterID: a.SubchapterID})
		if err != nil {
			return err
		}
		out = submitDTO{
			AttemptID: a.ID, Score: *a.Score, CorrectCount: *a.CorrectCount, TotalQuestions: a.TotalQuestions,
			DurationSeconds: int64(a.CompletedAt.Sub(a.StartedAt).Seconds()),
			Progress:        progressBrief{p.BestScore, p.LastScore, p.AccuracyPct, p.AttemptsCount},
		}
		return nil
	})
	if err != nil {
		return err
	}
	httpx.OK(c, http.StatusOK, out)
	return nil
}

// finalize menilai attempt dan memperbarui progres; attempt yang sudah SUBMITTED dikembalikan apa adanya.
func finalize(ctx context.Context, q *sqlcdb.Queries, userID, id uuid.UUID) (sqlcdb.QuizAttempt, error) {
	row, err := q.LockAttemptForUpdate(ctx, sqlcdb.LockAttemptForUpdateParams{ID: id, UserID: userID})
	if err != nil {
		return row.QuizAttempt, notFound(err)
	}
	a := row.QuizAttempt
	if a.Status == statusSubmitted {
		return a, nil
	}
	if err := q.GradeAttemptAnswers(ctx, id); err != nil {
		return a, err
	}
	correct, err := q.CountCorrectAnswers(ctx, id)
	if err != nil {
		return a, err
	}
	score := int16(math.Round(float64(correct) * 100 / float64(a.TotalQuestions)))
	a, err = q.FinalizeAttempt(ctx, sqlcdb.FinalizeAttemptParams{ID: id, CorrectCount: int16(correct), Score: score}) //nolint:gosec // maksimal 50
	if err != nil {
		return a, err
	}
	return a, q.UpsertSubchapterProgress(ctx, sqlcdb.UpsertSubchapterProgressParams{
		UserID: userID, SubchapterID: a.SubchapterID, Score: score,
		Correct: int32(correct), Total: int32(a.TotalQuestions), AttemptedAt: *a.CompletedAt, //nolint:gosec // maksimal 50
	})
}

// finalizeOpen memfinalisasi attempt IN_PROGRESS user di subbab; expiredOnly membatasi ke yang kedaluwarsa.
func finalizeOpen(ctx context.Context, q *sqlcdb.Queries, userID, subchapterID uuid.UUID, expiredOnly bool) error {
	open, err := q.ListInProgressAttempts(ctx, sqlcdb.ListInProgressAttemptsParams{UserID: userID, SubchapterID: subchapterID})
	if err != nil {
		return err
	}
	for _, o := range open {
		if expiredOnly && !o.Expired {
			continue
		}
		if _, err := finalize(ctx, q, userID, o.ID); err != nil {
			return err
		}
	}
	return nil
}
