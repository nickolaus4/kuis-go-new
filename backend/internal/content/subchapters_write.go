package content

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
	"mathsmp/backend/internal/youtube"
)

type subchapterInput struct {
	ChapterID                *uuid.UUID `json:"chapter_id"`
	Title                    string     `json:"title"`
	SummaryMd                string     `json:"summary_md"`
	YoutubeInput             *string    `json:"youtube_input"`
	IsPremium                *bool      `json:"is_premium"`
	PracticeTimeLimitMinutes *int       `json:"practice_time_limit_minutes"`
	RevealAnswers            *bool      `json:"reveal_answers"`
}

func bindSubchapter(c *gin.Context) (in subchapterInput, videoID *string, err error) {
	if err := httpx.BindJSON(c, &in); err != nil {
		return in, nil, err
	}
	in.Title = strings.TrimSpace(in.Title)
	var details []httpx.FieldError
	add := func(field, message string) {
		details = append(details, httpx.FieldError{Field: field, Message: message})
	}
	if in.ChapterID == nil {
		add("chapter_id", "wajib diisi")
	}
	// PostgreSQL menolak byte NUL di kolom teks.
	if !validText(in.Title, 3, 150) {
		add("title", "judul harus 3–150 karakter")
	}
	if !validText(in.SummaryMd, 0, 20000) {
		add("summary_md", "maksimal 20000 karakter")
	}
	if m := in.PracticeTimeLimitMinutes; m != nil && (*m < 0 || *m > 180) {
		add("practice_time_limit_minutes", "harus 0–180 menit")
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

func (in subchapterInput) timeLimit() *int16 {
	if in.PracticeTimeLimitMinutes == nil {
		return nil
	}
	m := int16(*in.PracticeTimeLimitMinutes) //nolint:gosec // 0-180
	return &m
}

// checkChapter memastikan bab tujuan ada dan tidak diarsipkan.
func checkChapter(ctx context.Context, q *sqlcdb.Queries, id uuid.UUID) error {
	ch, err := q.GetChapterByID(ctx, id)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return httpx.Validation(httpx.FieldError{Field: "chapter_id", Message: "bab tidak ditemukan"})
	case err != nil:
		return err
	case ch.ArchivedAt != nil:
		return httpx.Validation(httpx.FieldError{Field: "chapter_id", Message: "bab sudah diarsipkan"})
	}
	return nil
}

func (h *Handler) createSubchapter(c *gin.Context) error {
	in, videoID, err := bindSubchapter(c)
	if err != nil {
		return err
	}
	var author uuid.NullUUID
	if user, ok := auth.CurrentUser(c); ok {
		author = uuid.NullUUID{UUID: user.ID, Valid: true}
	}
	ctx, cancel := queryCtx(c)
	defer cancel()
	var id uuid.UUID
	err = h.write(ctx, func(q *sqlcdb.Queries) error {
		if err := checkChapter(ctx, q, *in.ChapterID); err != nil {
			return err
		}
		last, err := q.MaxSubchapterSortOrder(ctx, *in.ChapterID)
		if err != nil {
			return err
		}
		id, err = q.CreateSubchapter(ctx, sqlcdb.CreateSubchapterParams{
			ChapterID: *in.ChapterID, Title: in.Title, SortOrder: last + 1, SummaryMd: in.SummaryMd,
			YoutubeVideoID: videoID, CreatedBy: author, IsPremium: in.IsPremium != nil && *in.IsPremium,
			TimeLimitMinutes: in.timeLimit(), RevealAnswers: in.RevealAnswers,
		})
		return err
	})
	if err != nil {
		return err
	}
	return respondSubchapter(ctx, c, sqlcdb.New(h.pool), http.StatusCreated, id)
}

func (h *Handler) updateSubchapter(c *gin.Context) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	in, videoID, err := bindSubchapter(c)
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
		old := row.Subchapter
		if err := checkChapter(ctx, q, *in.ChapterID); err != nil {
			return err
		}
		// Subbab yang sudah terbit tidak boleh diubah menjadi tidak memenuhi syarat.
		if old.IsPublished {
			if err := publishErrors(in.Title, in.SummaryMd); err != nil {
				return err
			}
		}
		// Field yang tidak dikirim memakai nilai lama.
		p := sqlcdb.UpdateSubchapterParams{
			ID: id, ChapterID: *in.ChapterID, Title: in.Title, SortOrder: old.SortOrder, SummaryMd: in.SummaryMd,
			YoutubeVideoID: videoID, IsPremium: old.IsPremium,
			PracticeTimeLimitMinutes: old.PracticeTimeLimitMinutes, RevealAnswers: old.RevealAnswers,
		}
		if in.IsPremium != nil {
			p.IsPremium = *in.IsPremium
		}
		if m := in.timeLimit(); m != nil {
			p.PracticeTimeLimitMinutes = *m
		}
		if in.RevealAnswers != nil {
			p.RevealAnswers = *in.RevealAnswers
		}
		if p.ChapterID != old.ChapterID {
			last, err := q.MaxSubchapterSortOrder(ctx, p.ChapterID)
			if err != nil {
				return err
			}
			p.SortOrder = last + 1
		}
		return q.UpdateSubchapter(ctx, p)
	})
	if err != nil {
		return err
	}
	return respondSubchapter(ctx, c, sqlcdb.New(h.pool), http.StatusOK, id)
}
