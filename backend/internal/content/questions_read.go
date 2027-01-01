package content

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

type optionDTO struct {
	ID        uuid.UUID `json:"id"`
	Position  int16     `json:"position"`
	Label     string    `json:"label"`
	ContentMd string    `json:"content_md"`
	IsCorrect bool      `json:"is_correct"`
}

type imageDTO struct {
	ID  uuid.UUID `json:"id"`
	URL string    `json:"url"`
}

type questionDTO struct {
	ID                   uuid.UUID   `json:"id"`
	SubchapterID         uuid.UUID   `json:"subchapter_id"`
	ChapterID            uuid.UUID   `json:"chapter_id"`
	Difficulty           string      `json:"difficulty"`
	QuestionMd           string      `json:"question_md"`
	Image                *imageDTO   `json:"image"`
	ExplanationMd        string      `json:"explanation_md"`
	ExplanationYoutubeID *string     `json:"explanation_youtube_id"`
	Options              []optionDTO `json:"options"`
	IsPublished          bool        `json:"is_published"`
	ArchivedAt           *time.Time  `json:"archived_at"`
	CreatedAt            time.Time   `json:"created_at"`
	UpdatedAt            time.Time   `json:"updated_at"`
}

func respondQuestion(ctx context.Context, c *gin.Context, q *sqlcdb.Queries, status int, id uuid.UUID) error {
	row, err := q.GetQuestionByID(ctx, id)
	if err != nil {
		return notFound(err)
	}
	options, err := q.ListOptionsByQuestion(ctx, id)
	if err != nil {
		return err
	}
	sub, err := q.GetSubchapterByID(ctx, row.SubchapterID)
	if err != nil {
		return err
	}
	dto := questionDTO{
		SubchapterID: row.SubchapterID,
		ID:           row.ID, ChapterID: sub.Subchapter.ChapterID, Difficulty: row.Difficulty, QuestionMd: row.QuestionMd,
		ExplanationMd: row.ExplanationMd, ExplanationYoutubeID: row.ExplanationYoutubeID,
		Options: make([]optionDTO, len(options)), IsPublished: row.IsPublished, ArchivedAt: row.ArchivedAt,
		CreatedAt: row.CreatedAt.UTC(), UpdatedAt: row.UpdatedAt.UTC(),
	}
	if row.ImageAssetID.Valid {
		dto.Image = &imageDTO{ID: row.ImageAssetID.UUID, URL: "/api/v1/media/" + row.ImageAssetID.UUID.String()}
	}
	for i, o := range options {
		dto.Options[i] = optionDTO{
			ID: o.ID, Position: o.Position, Label: string(rune('A' + o.Position - 1)),
			ContentMd: o.ContentMd, IsCorrect: o.IsCorrect,
		}
	}
	httpx.OK(c, status, dto)
	return nil
}

func (h *Handler) getQuestion(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	return respondQuestion(ctx, c, sqlcdb.New(h.pool), http.StatusOK, id)
}
