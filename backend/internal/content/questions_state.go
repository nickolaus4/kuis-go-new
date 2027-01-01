package content

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

func (h *Handler) publishQuestion(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var req struct {
		IsPublished *bool `json:"is_published" binding:"required"`
	}
	if err := httpx.BindJSON(c, &req); err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	err = h.write(ctx, func(q *sqlcdb.Queries) error {
		row, err := q.GetQuestionByID(ctx, id)
		if err != nil {
			return notFound(err)
		}
		if row.ArchivedAt != nil {
			return httpx.NotFound()
		}
		if *req.IsPublished {
			sub, err := q.GetSubchapterByID(ctx, row.SubchapterID)
			if err != nil {
				return err
			}
			options, err := q.ListOptionsByQuestion(ctx, id)
			if err != nil {
				return err
			}
			details := explanationErrors(row.ExplanationMd)
			if sub.Subchapter.ArchivedAt != nil || sub.ChapterArchivedAt != nil {
				details = append(details, httpx.FieldError{Field: "subchapter_id", Message: "subbab atau bab sudah diarsipkan"})
			}
			correct := 0
			for _, o := range options {
				if o.IsCorrect {
					correct++
				}
			}
			if len(options) < 2 || len(options) > 5 || correct != 1 {
				details = append(details, httpx.FieldError{Field: "options", Message: "harus 2–5 opsi dengan tepat satu kunci"})
			}
			if err := publishRequirements(details); err != nil {
				return err
			}
		}
		_, err = q.SetQuestionPublished(ctx, sqlcdb.SetQuestionPublishedParams{ID: id, IsPublished: *req.IsPublished})
		return notFound(err)
	})
	if err != nil {
		return err
	}
	return respondQuestion(ctx, c, sqlcdb.New(h.pool), http.StatusOK, id)
}

func (h *Handler) archiveQuestion(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	if _, err := q.GetQuestionByID(ctx, id); err != nil {
		return notFound(err)
	}
	if _, err := q.ArchiveQuestion(ctx, id); err != nil { // idempoten
		return err
	}
	httpx.NoContent(c)
	return nil
}

func (h *Handler) restoreQuestion(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	q := sqlcdb.New(h.pool)
	if _, err := q.RestoreQuestion(ctx, id); err != nil {
		return err
	}
	return respondQuestion(ctx, c, q, http.StatusOK, id)
}
