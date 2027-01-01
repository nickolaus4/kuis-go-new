package practice

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
	"mathsmp/backend/internal/premium"
)

const defaultQuestions = 10

type startInput struct {
	SubchapterID   *uuid.UUID `json:"subchapter_id" binding:"required"`
	DifficultyMode string     `json:"difficulty_mode" binding:"omitempty,oneof=EASY MEDIUM HOTS MIXED"`
	QuestionCount  *int32     `json:"question_count" binding:"omitempty,min=5,max=20"`
}

func (h *Handler) start(c *gin.Context) error {
	var in startInput
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	pick := sqlcdb.PickQuestionsParams{SubchapterID: *in.SubchapterID, RowLimit: defaultQuestions}
	if in.QuestionCount != nil {
		pick.RowLimit = *in.QuestionCount
	}
	if in.DifficultyMode == "" {
		in.DifficultyMode = "MIXED"
	}
	if in.DifficultyMode != "MIXED" {
		pick.Difficulty = &in.DifficultyMode
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	var id uuid.UUID
	// Penolakan aturan sekali-kerjakan dikembalikan setelah commit agar finalisasi tidak ikut di-rollback.
	var refused error
	err := db.WithTx(ctx, h.pool, func(q *sqlcdb.Queries) error {
		row, err := q.GetSubchapterByID(ctx, *in.SubchapterID)
		if err != nil {
			return notFound(err)
		}
		sub := row.Subchapter
		if !sub.IsPublished || sub.ArchivedAt != nil || !row.ChapterPublished || row.ChapterArchivedAt != nil {
			return httpx.NotFound()
		}
		if sub.IsPremium {
			status, err := premium.Of(ctx, q, userOf(c))
			if err != nil {
				return err
			}
			if !status.Active {
				return httpx.NewError(http.StatusForbidden, "PREMIUM_REQUIRED", "Subbab ini khusus pengguna Premium.")
			}
		}
		user := userOf(c)
		if err := q.LockPracticeSlot(ctx, sqlcdb.LockPracticeSlotParams{UserID: user.ID, SubchapterID: sub.ID}); err != nil {
			return err
		}
		if sub.RevealAnswers && user.Role != auth.RoleAdmin {
			if refused, err = checkSingleAttempt(ctx, q, user.ID, sub.ID); err != nil || refused != nil {
				return err
			}
		}
		questions, err := q.PickQuestions(ctx, pick)
		if err != nil {
			return err
		}
		if len(questions) == 0 {
			return httpx.Conflict("NO_QUESTIONS_AVAILABLE", "Belum ada soal untuk pilihan ini.")
		}
		total := int16(len(questions)) //nolint:gosec // maksimal 20
		params := sqlcdb.CreateAttemptParams{
			UserID: user.ID, SubchapterID: sub.ID, DifficultyMode: in.DifficultyMode, TotalQuestions: total,
		}
		if sub.PracticeTimeLimitMinutes > 0 {
			limit := int32(sub.PracticeTimeLimitMinutes) * 60
			params.TimeLimitSeconds = &limit
		}
		if id, err = q.CreateAttempt(ctx, params); err != nil {
			return err
		}
		for i, question := range questions {
			err := q.InsertAttemptAnswer(ctx, sqlcdb.InsertAttemptAnswerParams{
				AttemptID: id, QuestionID: question, Position: int16(i + 1), //nolint:gosec // maksimal 20
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	if refused != nil {
		return refused
	}
	return h.respondAttempt(ctx, c, http.StatusCreated, id)
}

// checkSingleAttempt memfinalisasi attempt kedaluwarsa, lalu menolak bila subbab sudah atau sedang dikerjakan.
func checkSingleAttempt(ctx context.Context, q *sqlcdb.Queries, userID, subchapterID uuid.UUID) (refused, err error) {
	if err := finalizeOpen(ctx, q, userID, subchapterID, true); err != nil {
		return nil, err
	}
	state, err := q.PracticeState(ctx, sqlcdb.PracticeStateParams{UserID: userID, SubchapterID: subchapterID})
	switch {
	case err != nil:
		return nil, err
	case state.Submitted > 0:
		return httpx.Conflict("RETRY_NOT_ALLOWED", "Latihan subbab ini hanya bisa dikerjakan sekali."), nil
	case state.Open > 0:
		return httpx.Conflict("ATTEMPT_IN_PROGRESS", "Kamu masih punya latihan yang belum dikumpulkan."), nil
	}
	return nil, nil
}
