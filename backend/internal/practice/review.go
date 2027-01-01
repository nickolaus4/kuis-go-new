package practice

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

type reviewAttempt struct {
	ID              uuid.UUID `json:"id"`
	Score           int16     `json:"score"`
	CorrectCount    int16     `json:"correct_count"`
	TotalQuestions  int16     `json:"total_questions"`
	DifficultyMode  string    `json:"difficulty_mode"`
	StartedAt       time.Time `json:"started_at"`
	CompletedAt     time.Time `json:"completed_at"`
	DurationSeconds int64     `json:"duration_seconds"`
	WrongCount      int16     `json:"wrong_count"`
	UnansweredCount int16     `json:"unanswered_count"`
}

type reviewOption struct {
	optionDTO
	IsCorrect bool `json:"is_correct"`
}

type reviewItem struct {
	Position             int16          `json:"position"`
	QuestionID           uuid.UUID      `json:"question_id"`
	Difficulty           string         `json:"difficulty"`
	QuestionMd           string         `json:"question_md"`
	ImageURL             *string        `json:"image_url"`
	Options              []reviewOption `json:"options"`
	SelectedOptionID     *uuid.UUID     `json:"selected_option_id"`
	IsCorrect            bool           `json:"is_correct"`
	KeyChanged           bool           `json:"key_changed"`
	ExplanationMd        string         `json:"explanation_md"`
	ExplanationYoutubeID *string        `json:"explanation_youtube_id"`
}

func (h *Handler) review(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	row, err := q.GetAttemptForUser(ctx, sqlcdb.GetAttemptForUserParams{ID: id, UserID: userOf(c).ID})
	if err != nil {
		return notFound(err)
	}
	a := row.QuizAttempt
	if a.Status != statusSubmitted {
		return httpx.Conflict("ATTEMPT_NOT_SUBMITTED", "Latihan ini belum dikumpulkan.")
	}
	rows, err := q.ListAttemptItems(ctx, id)
	if err != nil {
		return err
	}
	options, err := q.ListAttemptOptions(ctx, id)
	if err != nil {
		return err
	}
	byQuestion := map[uuid.UUID][]reviewOption{}
	currentKey := map[uuid.UUID]bool{}
	for _, o := range options {
		byQuestion[o.QuestionID] = append(byQuestion[o.QuestionID],
			reviewOption{optionDTO{o.ID, label(o.Position), o.ContentMd}, o.IsCorrect})
		currentKey[o.ID] = o.IsCorrect
	}
	items := make([]reviewItem, len(rows))
	var wrong, unanswered int16
	for i, it := range rows {
		correct := it.IsCorrect != nil && *it.IsCorrect
		switch {
		case !it.SelectedOptionID.Valid:
			unanswered++
		case !correct:
			wrong++
		}
		items[i] = reviewItem{
			Position: it.Position, QuestionID: it.QuestionID, Difficulty: it.Difficulty, QuestionMd: it.QuestionMd,
			ImageURL: imageURL(it.ImageAssetID), Options: byQuestion[it.QuestionID],
			SelectedOptionID: optional(it.SelectedOptionID), IsCorrect: correct,
			KeyChanged:    correct != (it.SelectedOptionID.Valid && currentKey[it.SelectedOptionID.UUID]),
			ExplanationMd: it.ExplanationMd, ExplanationYoutubeID: it.ExplanationYoutubeID,
		}
	}
	// Mode sembunyi (ADR-019): hanya ringkasan, tanpa soal, opsi, kunci, atau pembahasan.
	if !row.RevealAnswers {
		items = []reviewItem{}
	}
	httpx.OK(c, http.StatusOK, gin.H{
		"answers_revealed": row.RevealAnswers,
		"attempt": reviewAttempt{
			ID: a.ID, Score: *a.Score, CorrectCount: *a.CorrectCount, TotalQuestions: a.TotalQuestions,
			DifficultyMode: a.DifficultyMode, StartedAt: a.StartedAt.UTC(), CompletedAt: a.CompletedAt.UTC(),
			DurationSeconds: int64(a.CompletedAt.Sub(a.StartedAt).Seconds()),
			WrongCount:      wrong, UnansweredCount: unanswered,
		},
		"subchapter": subchapterDTO{ID: a.SubchapterID, Title: row.SubchapterTitle, ChapterID: row.ChapterID, ChapterTitle: row.ChapterTitle, GradeID: row.GradeID, YoutubeVideoID: row.YoutubeVideoID},
		"items":      items,
	})
	return nil
}
