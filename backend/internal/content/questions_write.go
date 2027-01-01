package content

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

// optionInUse memetakan pelanggaran FK attempt_answers (RESTRICT: 23001 di PostgreSQL 18, 23503 sebelumnya).
func optionInUse(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && (pgErr.Code == "23503" || pgErr.Code == "23001") {
		return httpx.Conflict("OPTION_IN_USE", "Opsi ini sudah pernah dipilih siswa sehingga tidak dapat dihapus. Ubah teksnya atau arsipkan soal.")
	}
	return err
}

// saveOptions menyamakan opsi di database dengan masukan; urutan array menentukan position.
func saveOptions(ctx context.Context, q *sqlcdb.Queries, questionID uuid.UUID, options []optionInput) error {
	old, err := q.ListOptionsByQuestion(ctx, questionID)
	if err != nil {
		return err
	}
	// Kunci lama dilepas dulu agar index unik "satu kunci" tidak bentrok.
	if err := q.ClearCorrectFlags(ctx, questionID); err != nil {
		return err
	}
	keep := map[uuid.UUID]bool{}
	for _, o := range options {
		if o.ID != nil {
			keep[*o.ID] = true
		}
	}
	for _, o := range old {
		if !keep[o.ID] {
			if _, err := q.DeleteOption(ctx, sqlcdb.DeleteOptionParams{ID: o.ID, QuestionID: questionID}); err != nil {
				return optionInUse(err)
			}
		}
	}
	for i, o := range options {
		position := int16(i + 1) //nolint:gosec // maksimal 5 opsi
		if o.ID == nil {
			_, err := q.InsertOption(ctx, sqlcdb.InsertOptionParams{
				QuestionID: questionID, Position: position, ContentMd: o.ContentMd, IsCorrect: o.IsCorrect,
			})
			if err != nil {
				return err
			}
			continue
		}
		n, err := q.UpdateOption(ctx, sqlcdb.UpdateOptionParams{
			ID: *o.ID, QuestionID: questionID, Position: position, ContentMd: o.ContentMd, IsCorrect: o.IsCorrect,
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return httpx.Validation(httpx.FieldError{Field: "options", Message: "opsi bukan milik soal ini"})
		}
	}
	return nil
}

func (h *Handler) createQuestion(c *gin.Context) error {
	in, videoID, err := bindQuestion(c)
	if err != nil {
		return err
	}
	for i := range in.Options {
		in.Options[i].ID = nil
	}
	var author uuid.NullUUID
	if user, ok := auth.CurrentUser(c); ok {
		author = uuid.NullUUID{UUID: user.ID, Valid: true}
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	var id uuid.UUID
	err = h.write(ctx, func(q *sqlcdb.Queries) error {
		if err := checkRefs(ctx, q, in); err != nil {
			return err
		}
		row, err := q.CreateQuestion(ctx, sqlcdb.CreateQuestionParams{
			SubchapterID: *in.SubchapterID, Difficulty: in.Difficulty, QuestionMd: in.QuestionMd,
			ImageAssetID: nullID(in.ImageAssetID), ExplanationMd: in.ExplanationMd,
			ExplanationYoutubeID: videoID, CreatedBy: author,
		})
		if err != nil {
			return err
		}
		id = row.ID
		return saveOptions(ctx, q, id, in.Options)
	})
	if err != nil {
		return err
	}
	return respondQuestion(ctx, c, sqlcdb.New(h.pool), http.StatusCreated, id)
}

func (h *Handler) updateQuestion(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	in, videoID, err := bindQuestion(c)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	err = h.write(ctx, func(q *sqlcdb.Queries) error {
		old, err := q.GetQuestionByID(ctx, id)
		if err != nil {
			return notFound(err)
		}
		if err := checkRefs(ctx, q, in); err != nil {
			return err
		}
		// Soal terbit tidak boleh diubah hingga melanggar syarat terbit.
		if old.IsPublished {
			if err := publishRequirements(explanationErrors(in.ExplanationMd)); err != nil {
				return err
			}
		}
		if _, err := q.UpdateQuestion(ctx, sqlcdb.UpdateQuestionParams{
			ID: id, SubchapterID: *in.SubchapterID, Difficulty: in.Difficulty, QuestionMd: in.QuestionMd,
			ImageAssetID: nullID(in.ImageAssetID), ExplanationMd: in.ExplanationMd,
			ExplanationYoutubeID: videoID, SortOrder: old.SortOrder,
		}); err != nil {
			return err
		}
		return saveOptions(ctx, q, id, in.Options)
	})
	if err != nil {
		return err
	}
	return respondQuestion(ctx, c, sqlcdb.New(h.pool), http.StatusOK, id)
}
