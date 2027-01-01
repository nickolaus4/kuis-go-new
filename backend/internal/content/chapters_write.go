package content

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
)

type chapterInput struct {
	GradeID       *int16 `json:"grade_id"`
	Title         string `json:"title"`
	DescriptionMd string `json:"description_md"`
}

func bindChapter(c *gin.Context) (in chapterInput, err error) {
	if err := httpx.BindJSON(c, &in); err != nil {
		return in, err
	}
	in.Title = strings.TrimSpace(in.Title)
	var details []httpx.FieldError
	if in.GradeID == nil || !validGrade(*in.GradeID) {
		details = append(details, gradeError())
	}
	// PostgreSQL menolak byte NUL di kolom teks.
	if !validText(in.Title, 3, 150) {
		details = append(details, httpx.FieldError{Field: "title", Message: "judul harus 3–150 karakter"})
	}
	if !validText(in.DescriptionMd, 0, 5000) {
		details = append(details, httpx.FieldError{Field: "description_md", Message: "maksimal 5000 karakter"})
	}
	if details != nil {
		return in, httpx.Validation(details...)
	}
	return in, nil
}

func (h *Handler) create(c *gin.Context) error {
	in, err := bindChapter(c)
	if err != nil {
		return err
	}
	var author uuid.NullUUID
	if user, ok := auth.CurrentUser(c); ok {
		author = uuid.NullUUID{UUID: user.ID, Valid: true}
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	var ch sqlcdb.Chapter
	err = h.write(ctx, func(q *sqlcdb.Queries) error {
		last, err := q.MaxChapterSortOrder(ctx, *in.GradeID)
		if err != nil {
			return err
		}
		ch, err = q.CreateChapter(ctx, sqlcdb.CreateChapterParams{
			GradeID: *in.GradeID, Title: in.Title, SortOrder: last + 1,
			DescriptionMd: in.DescriptionMd, CreatedBy: author,
		})
		return err
	})
	if err != nil {
		return err
	}
	return respond(ctx, c, sqlcdb.New(h.pool), http.StatusCreated, ch)
}

func (h *Handler) update(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	in, err := bindChapter(c)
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
		order := old.SortOrder
		if *in.GradeID != old.GradeID {
			last, err := q.MaxChapterSortOrder(ctx, *in.GradeID)
			if err != nil {
				return err
			}
			order = last + 1
		}
		ch, err = q.UpdateChapter(ctx, sqlcdb.UpdateChapterParams{
			ID: id, GradeID: *in.GradeID, Title: in.Title, SortOrder: order,
			DescriptionMd: in.DescriptionMd,
		})
		return err
	})
	if err != nil {
		return err
	}
	return respond(ctx, c, sqlcdb.New(h.pool), http.StatusOK, ch)
}
