package content

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
	"mathsmp/backend/internal/youtube"
)

type optionInput struct {
	ID        *uuid.UUID `json:"id"`
	ContentMd string     `json:"content_md"`
	IsCorrect bool       `json:"is_correct"`
}

type questionInput struct {
	SubchapterID            *uuid.UUID    `json:"subchapter_id"`
	Difficulty              string        `json:"difficulty"`
	QuestionMd              string        `json:"question_md"`
	ImageAssetID            *uuid.UUID    `json:"image_asset_id"`
	ExplanationMd           string        `json:"explanation_md"`
	ExplanationYoutubeInput *string       `json:"explanation_youtube_input"`
	Options                 []optionInput `json:"options"`
}

// validText: panjang min..max rune dan tanpa byte NUL (ditolak PostgreSQL).
func validText(s string, minLen, maxLen int) bool {
	n := utf8.RuneCountInString(s)
	return n >= minLen && n <= maxLen && !strings.ContainsRune(s, 0)
}

func bindQuestion(c *gin.Context) (in questionInput, videoID *string, err error) {
	if err := httpx.BindJSON(c, &in); err != nil {
		return in, nil, err
	}
	var details []httpx.FieldError
	add := func(field, message string) {
		details = append(details, httpx.FieldError{Field: field, Message: message})
	}
	if in.SubchapterID == nil {
		add("subchapter_id", "wajib diisi")
	}
	if !slices.Contains(difficulties, in.Difficulty) {
		add("difficulty", "nilai tidak valid")
	}
	if strings.TrimSpace(in.QuestionMd) == "" || !validText(in.QuestionMd, 1, 10000) {
		add("question_md", "harus 1–10000 karakter")
	}
	if !validText(in.ExplanationMd, 0, 20000) {
		add("explanation_md", "maksimal 20000 karakter")
	}
	if n := len(in.Options); n < 2 || n > 5 {
		add("options", "harus 2–5 opsi")
	}
	correct := 0
	seen := map[uuid.UUID]bool{}
	for i, o := range in.Options {
		if strings.TrimSpace(o.ContentMd) == "" || !validText(o.ContentMd, 1, 2000) {
			add(fmt.Sprintf("options.%d.content_md", i), "harus 1–2000 karakter")
		}
		if o.ID != nil {
			if seen[*o.ID] {
				add("options", "opsi ganda")
			}
			seen[*o.ID] = true
		}
		if o.IsCorrect {
			correct++
		}
	}
	if correct != 1 {
		add("options", "pilih tepat satu kunci jawaban")
	}
	if in.ExplanationYoutubeInput != nil {
		id, verr := youtube.Field("explanation_youtube_input", *in.ExplanationYoutubeInput)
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

// checkRefs memastikan subbab (beserta babnya aktif) dan gambar yang dirujuk ada.
func checkRefs(ctx context.Context, q *sqlcdb.Queries, in questionInput) error {
	row, err := q.GetSubchapterByID(ctx, *in.SubchapterID)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return httpx.Validation(httpx.FieldError{Field: "subchapter_id", Message: "subbab tidak ditemukan"})
	case err != nil:
		return err
	case row.Subchapter.ArchivedAt != nil || row.ChapterArchivedAt != nil:
		return httpx.Validation(httpx.FieldError{Field: "subchapter_id", Message: "subbab atau bab sudah diarsipkan"})
	}
	if in.ImageAssetID != nil {
		_, err := q.GetMediaAsset(ctx, *in.ImageAssetID)
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.Validation(httpx.FieldError{Field: "image_asset_id", Message: "gambar tidak ditemukan"})
		}
		return err
	}
	return nil
}

func publishRequirements(details []httpx.FieldError) error {
	if details == nil {
		return nil
	}
	return &httpx.AppError{
		Status: http.StatusUnprocessableEntity, Code: httpx.CodePublishRequirements,
		Message: "Syarat terbit belum terpenuhi.", Details: details,
	}
}

func explanationErrors(explanation string) []httpx.FieldError {
	if strings.TrimSpace(explanation) != "" {
		return nil
	}
	return []httpx.FieldError{{Field: "explanation_md", Message: "pembahasan wajib diisi"}}
}

func nullID(id *uuid.UUID) uuid.NullUUID {
	if id == nil {
		return uuid.NullUUID{}
	}
	return uuid.NullUUID{UUID: *id, Valid: true}
}
