package content

import (
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

func (h *Handler) publish(c *gin.Context) error {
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
	var ch sqlcdb.Chapter
	err = h.write(ctx, func(q *sqlcdb.Queries) error {
		old, err := q.GetChapterByID(ctx, id)
		if err != nil {
			return notFound(err)
		}
		if *req.IsPublished && old.ArchivedAt == nil {
			if err := publishErrors(old.Title, old.SummaryMd); err != nil {
				return err
			}
		}
		// Bab diarsipkan tidak cocok dengan WHERE → 404.
		ch, err = q.SetChapterPublished(ctx, sqlcdb.SetChapterPublishedParams{ID: id, IsPublished: *req.IsPublished})
		return notFound(err)
	})
	if err != nil {
		return err
	}
	return respond(ctx, c, sqlcdb.New(h.pool), http.StatusOK, ch)
}

func (h *Handler) reorder(c *gin.Context) error {
	var req struct {
		GradeID    *int16      `json:"grade_id" binding:"required"`
		ChapterIDs []uuid.UUID `json:"chapter_ids" binding:"required"`
	}
	if err := httpx.BindJSON(c, &req); err != nil {
		return err
	}
	if !validGrade(*req.GradeID) {
		return httpx.Validation(gradeError())
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	err := h.write(ctx, func(q *sqlcdb.Queries) error {
		active, err := q.ListActiveChapterIDsByGrade(ctx, *req.GradeID)
		if err != nil {
			return err
		}
		compare := func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) }
		want := slices.Clone(req.ChapterIDs)
		slices.SortFunc(want, compare)
		slices.SortFunc(active, compare)
		if !slices.Equal(want, active) {
			return httpx.Validation(httpx.FieldError{
				Field: "chapter_ids", Message: "harus berisi tepat semua bab aktif di kelas ini",
			})
		}
		for i, id := range req.ChapterIDs {
			err := q.UpdateChapterSortOrder(ctx, sqlcdb.UpdateChapterSortOrderParams{ID: id, SortOrder: int32(i + 1)}) //nolint:gosec // jumlah bab kecil
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	httpx.NoContent(c)
	return nil
}

func (h *Handler) archive(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	err = h.write(ctx, func(q *sqlcdb.Queries) error {
		if _, err := q.GetChapterByID(ctx, id); err != nil {
			return notFound(err)
		}
		_, err := q.ArchiveChapter(ctx, id) // idempoten
		return err
	})
	if err != nil {
		return err
	}
	httpx.NoContent(c)
	return nil
}

func (h *Handler) restore(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	var ch sqlcdb.Chapter
	err = h.write(ctx, func(q *sqlcdb.Queries) error {
		old, err := q.GetChapterByID(ctx, id)
		if err != nil {
			return notFound(err)
		}
		if old.ArchivedAt != nil {
			last, err := q.MaxChapterSortOrder(ctx, old.GradeID)
			if err != nil {
				return err
			}
			if _, err := q.RestoreChapter(ctx, sqlcdb.RestoreChapterParams{ID: id, SortOrder: last + 1}); err != nil {
				return err
			}
		}
		ch, err = q.GetChapterByID(ctx, id)
		return err
	})
	if err != nil {
		return err
	}
	return respond(ctx, c, sqlcdb.New(h.pool), http.StatusOK, ch)
}
