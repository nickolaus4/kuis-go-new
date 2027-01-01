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

func (h *Handler) publishSubchapter(c *gin.Context) error {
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
		row, err := q.GetSubchapterByID(ctx, id)
		if err != nil {
			return notFound(err)
		}
		s := row.Subchapter
		if s.ArchivedAt != nil {
			return httpx.NotFound()
		}
		if *req.IsPublished {
			if err := publishErrors(s.Title, s.SummaryMd); err != nil {
				return err
			}
		}
		_, err = q.SetSubchapterPublished(ctx, sqlcdb.SetSubchapterPublishedParams{ID: id, IsPublished: *req.IsPublished})
		return err
	})
	if err != nil {
		return err
	}
	return respondSubchapter(ctx, c, sqlcdb.New(h.pool), http.StatusOK, id)
}

func (h *Handler) reorderSubchapters(c *gin.Context) error {
	var req struct {
		ChapterID     *uuid.UUID  `json:"chapter_id" binding:"required"`
		SubchapterIDs []uuid.UUID `json:"subchapter_ids" binding:"required"`
	}
	if err := httpx.BindJSON(c, &req); err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	err := h.write(ctx, func(q *sqlcdb.Queries) error {
		active, err := q.ListActiveSubchapterIDsByChapter(ctx, *req.ChapterID)
		if err != nil {
			return err
		}
		compare := func(a, b uuid.UUID) int { return strings.Compare(a.String(), b.String()) }
		want := slices.Clone(req.SubchapterIDs)
		slices.SortFunc(want, compare)
		slices.SortFunc(active, compare)
		if !slices.Equal(want, active) {
			return httpx.Validation(httpx.FieldError{
				Field: "subchapter_ids", Message: "harus berisi tepat semua subbab aktif di bab ini",
			})
		}
		for i, id := range req.SubchapterIDs {
			err := q.UpdateSubchapterSortOrder(ctx, sqlcdb.UpdateSubchapterSortOrderParams{ID: id, SortOrder: int32(i + 1)}) //nolint:gosec // jumlah subbab kecil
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

func (h *Handler) archiveSubchapter(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	err = h.write(ctx, func(q *sqlcdb.Queries) error {
		if _, err := q.GetSubchapterByID(ctx, id); err != nil {
			return notFound(err)
		}
		_, err := q.ArchiveSubchapter(ctx, id) // idempoten
		return err
	})
	if err != nil {
		return err
	}
	httpx.NoContent(c)
	return nil
}

func (h *Handler) restoreSubchapter(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	err = h.write(ctx, func(q *sqlcdb.Queries) error {
		row, err := q.GetSubchapterByID(ctx, id)
		if err != nil {
			return notFound(err)
		}
		if row.Subchapter.ArchivedAt == nil {
			return nil
		}
		last, err := q.MaxSubchapterSortOrder(ctx, row.Subchapter.ChapterID)
		if err != nil {
			return err
		}
		_, err = q.RestoreSubchapter(ctx, sqlcdb.RestoreSubchapterParams{ID: id, SortOrder: last + 1})
		return err
	})
	if err != nil {
		return err
	}
	return respondSubchapter(ctx, c, sqlcdb.New(h.pool), http.StatusOK, id)
}
