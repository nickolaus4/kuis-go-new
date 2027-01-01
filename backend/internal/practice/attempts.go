package practice

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mathsmp/backend/internal/db"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

// Sengaja tanpa is_correct dan pembahasan: kunci tidak boleh keluar sebelum submit.
type optionDTO struct {
	ID        uuid.UUID `json:"id"`
	Label     string    `json:"label"`
	ContentMd string    `json:"content_md"`
}

type questionDTO struct {
	ID               uuid.UUID   `json:"id"`
	Position         int16       `json:"position"`
	Difficulty       string      `json:"difficulty"`
	QuestionMd       string      `json:"question_md"`
	ImageURL         *string     `json:"image_url"`
	Options          []optionDTO `json:"options"`
	SelectedOptionID *uuid.UUID  `json:"selected_option_id"`
}

type subchapterDTO struct {
	ID             uuid.UUID `json:"id"`
	Title          string    `json:"title"`
	ChapterID      uuid.UUID `json:"chapter_id"`
	ChapterTitle   string    `json:"chapter_title"`
	GradeID        int16     `json:"grade_id"`
	YoutubeVideoID *string   `json:"youtube_video_id,omitempty"`
}

type resultDTO struct {
	Score        int16     `json:"score"`
	CorrectCount int16     `json:"correct_count"`
	CompletedAt  time.Time `json:"completed_at"`
}

type attemptDTO struct {
	ID               uuid.UUID     `json:"id"`
	Subchapter       subchapterDTO `json:"subchapter"`
	DifficultyMode   string        `json:"difficulty_mode"`
	Status           string        `json:"status"`
	TotalQuestions   int16         `json:"total_questions"`
	TimeLimitSeconds *int32        `json:"time_limit_seconds"`
	StartedAt        time.Time     `json:"started_at"`
	ExpiresAt        *time.Time    `json:"expires_at"`
	ServerTime       time.Time     `json:"server_time"`
	RevealAnswers    bool          `json:"reveal_answers"`

	Questions []questionDTO `json:"questions"`
	Result    *resultDTO    `json:"result"`
}

func (h *Handler) respondAttempt(ctx context.Context, c *gin.Context, status int, id uuid.UUID) error {
	q := sqlcdb.New(h.pool)
	row, err := q.GetAttemptForUser(ctx, sqlcdb.GetAttemptForUserParams{ID: id, UserID: userOf(c).ID})
	if err != nil {
		return notFound(err)
	}
	items, err := q.ListAttemptItems(ctx, id)
	if err != nil {
		return err
	}
	options, err := q.ListAttemptOptions(ctx, id)
	if err != nil {
		return err
	}
	byQuestion := map[uuid.UUID][]optionDTO{}
	for _, o := range options {
		byQuestion[o.QuestionID] = append(byQuestion[o.QuestionID], optionDTO{o.ID, label(o.Position), o.ContentMd})
	}
	a := row.QuizAttempt
	out := attemptDTO{
		ID:             a.ID,
		Subchapter:     subchapterDTO{ID: a.SubchapterID, Title: row.SubchapterTitle, ChapterID: row.ChapterID, ChapterTitle: row.ChapterTitle, GradeID: row.GradeID},
		DifficultyMode: a.DifficultyMode, Status: a.Status, TotalQuestions: a.TotalQuestions,
		TimeLimitSeconds: a.TimeLimitSeconds, StartedAt: a.StartedAt.UTC(), ExpiresAt: utc(a.ExpiresAt),
		ServerTime: row.ServerTime.UTC(), Questions: make([]questionDTO, len(items)),
	}
	out.RevealAnswers = row.RevealAnswers
	for i, it := range items {
		out.Questions[i] = questionDTO{
			ID: it.QuestionID, Position: it.Position, Difficulty: it.Difficulty, QuestionMd: it.QuestionMd,
			ImageURL: imageURL(it.ImageAssetID), Options: byQuestion[it.QuestionID],
			SelectedOptionID: optional(it.SelectedOptionID),
		}
	}
	if a.Status == statusSubmitted {
		out.Result = &resultDTO{*a.Score, *a.CorrectCount, a.CompletedAt.UTC()}
	}
	httpx.OK(c, status, out)
	return nil
}

func (h *Handler) get(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	return h.respondAttempt(ctx, c, http.StatusOK, id)
}

func (h *Handler) active(c *gin.Context) error {
	subchapterID, err := uuid.Parse(c.Query("subchapter_id"))
	if err != nil {
		return httpx.Validation(httpx.FieldError{Field: "subchapter_id", Message: "format UUID tidak valid"})
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	a, err := sqlcdb.New(h.pool).GetActiveAttempt(ctx, sqlcdb.GetActiveAttemptParams{UserID: userOf(c).ID, SubchapterID: subchapterID})
	if errors.Is(err, pgx.ErrNoRows) {
		httpx.OK(c, http.StatusOK, nil)
		return nil
	}
	if err != nil {
		return err
	}
	return h.respondAttempt(ctx, c, http.StatusOK, a.ID)
}

type answerInput struct {
	SelectedOptionID *uuid.UUID `json:"selected_option_id"`
}

func (h *Handler) saveAnswer(c *gin.Context) error {
	id, err := param(c, "id")
	if err != nil {
		return err
	}
	questionID, err := param(c, "questionId")
	if err != nil {
		return err
	}
	var in answerInput
	if err := httpx.BindJSON(c, &in); err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	// Kunci baris attempt agar simpan tidak menyalip submit yang sedang berjalan.
	err = db.WithTx(ctx, h.pool, func(q *sqlcdb.Queries) error {
		row, err := q.LockAttemptForUpdate(ctx, sqlcdb.LockAttemptForUpdateParams{ID: id, UserID: userOf(c).ID})
		if err != nil {
			return notFound(err)
		}
		if row.QuizAttempt.Status == statusSubmitted {
			return httpx.Conflict("ATTEMPT_ALREADY_SUBMITTED", "Latihan ini sudah dikumpulkan.")
		}
		items, err := q.ListAttemptItems(ctx, id)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(items, func(it sqlcdb.ListAttemptItemsRow) bool { return it.QuestionID == questionID }) {
			return httpx.NotFound()
		}
		if row.Expired {
			return httpx.Conflict("ATTEMPT_EXPIRED", "Waktu latihan sudah habis.")
		}
		var selected uuid.NullUUID
		if in.SelectedOptionID != nil {
			selected = uuid.NullUUID{UUID: *in.SelectedOptionID, Valid: true}
			ok, err := q.OptionBelongsToQuestion(ctx, sqlcdb.OptionBelongsToQuestionParams{ID: selected.UUID, QuestionID: questionID})
			if err != nil {
				return err
			}
			if !ok {
				return httpx.Validation(httpx.FieldError{Field: "selected_option_id", Message: "opsi bukan milik soal ini"})
			}
		}
		_, err = q.SaveAnswer(ctx, sqlcdb.SaveAnswerParams{AttemptID: id, QuestionID: questionID, SelectedOptionID: selected})
		return err
	})
	if err != nil {
		return err
	}
	httpx.OK(c, http.StatusOK, gin.H{"question_id": questionID, "selected_option_id": in.SelectedOptionID})
	return nil
}
