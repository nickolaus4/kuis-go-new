package practice

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
	"mathsmp/backend/internal/premium"
)

const (
	defaultQuestions   = 10
	secondsPerQuestion = 90
)

type startInput struct {
	SubchapterID   *uuid.UUID `json:"subchapter_id" binding:"required"`
	DifficultyMode string     `json:"difficulty_mode" binding:"required,oneof=EASY MEDIUM HOTS MIXED"`
	QuestionCount  *int32     `json:"question_count" binding:"omitempty,min=5,max=20"`
	Timed          bool       `json:"timed"`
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
	if in.DifficultyMode != "MIXED" {
		pick.Difficulty = &in.DifficultyMode
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	var id uuid.UUID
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
		questions, err := q.PickQuestions(ctx, pick)
		if err != nil {
			return err
		}
		if len(questions) == 0 {
			return httpx.Conflict("NO_QUESTIONS_AVAILABLE", "Belum ada soal untuk pilihan ini.")
		}
		total := int16(len(questions)) //nolint:gosec // maksimal 20
		params := sqlcdb.CreateAttemptParams{
			UserID: userOf(c).ID, SubchapterID: sub.ID, DifficultyMode: in.DifficultyMode, TotalQuestions: total,
		}
		if in.Timed {
			limit := int32(total) * secondsPerQuestion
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
	return h.respondAttempt(ctx, c, http.StatusCreated, id)
}
