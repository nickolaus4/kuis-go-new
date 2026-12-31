package content

import (
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
	"mathsmp/backend/internal/youtube"
)

type chapterInput struct {
	GradeID      *int16  `json:"grade_id"`
	Title        string  `json:"title"`
	SummaryMd    string  `json:"summary_md"`
	YoutubeInput *string `json:"youtube_input"`
	IsPremium    *bool   `json:"is_premium"`
}

func bindChapter(c *gin.Context) (in chapterInput, videoID *string, err error) {
	if err := httpx.BindJSON(c, &in); err != nil {
		return in, nil, err
	}
	in.Title = strings.TrimSpace(in.Title)
	var details []httpx.FieldError
	if in.GradeID == nil || !validGrade(*in.GradeID) {
		details = append(details, gradeError())
	}
	// PostgreSQL menolak byte NUL di kolom teks.
	if n := utf8.RuneCountInString(in.Title); n < 3 || n > 150 || strings.ContainsRune(in.Title, 0) {
		details = append(details, httpx.FieldError{Field: "title", Message: "judul harus 3–150 karakter"})
	}
	if utf8.RuneCountInString(in.SummaryMd) > 20000 || strings.ContainsRune(in.SummaryMd, 0) {
		details = append(details, httpx.FieldError{Field: "summary_md", Message: "maksimal 20000 karakter"})
	}
	if in.YoutubeInput != nil {
		id, verr := youtube.Field("youtube_input", *in.YoutubeInput)
		if verr != nil {
			details = append(details, httpx.AsAppError(verr).Details...)
		}
		videoID = id
	}
	if details != nil {
		return in, nil, httpx.Validation(details...)
	}
	return in, videoID, nil
}

func (h *Handler) create(c *gin.Context) error {
	in, videoID, err := bindChapter(c)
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
			SummaryMd: in.SummaryMd, YoutubeVideoID: videoID, CreatedBy: author,
			IsPremium: in.IsPremium != nil && *in.IsPremium,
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
	in, videoID, err := bindChapter(c)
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
		// Bab yang sudah terbit tidak boleh diubah menjadi tidak memenuhi syarat.
		if old.IsPublished {
			if err := publishErrors(in.Title, in.SummaryMd); err != nil {
				return err
			}
		}
		order := old.SortOrder
		// Field yang tidak dikirim tidak boleh membuka kunci bab.
		isPremium := old.IsPremium
		if in.IsPremium != nil {
			isPremium = *in.IsPremium
		}
		if *in.GradeID != old.GradeID {
			last, err := q.MaxChapterSortOrder(ctx, *in.GradeID)
			if err != nil {
				return err
			}
			order = last + 1
		}
		ch, err = q.UpdateChapter(ctx, sqlcdb.UpdateChapterParams{
			ID: id, GradeID: *in.GradeID, Title: in.Title, SortOrder: order,
			SummaryMd: in.SummaryMd, YoutubeVideoID: videoID, IsPremium: isPremium,
		})
		return err
	})
	if err != nil {
		return err
	}
	return respond(ctx, c, sqlcdb.New(h.pool), http.StatusOK, ch)
}
