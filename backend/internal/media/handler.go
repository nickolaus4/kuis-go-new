package media

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
	"mathsmp/backend/internal/storage"
)

const (
	maxFileBytes      = 5 << 20 // sama dengan check constraint media_assets.size_bytes
	multipartOverhead = 64 << 10
)

// Repo adalah query yang dibutuhkan; dipenuhi *sqlcdb.Queries.
type Repo interface {
	CreateMediaAsset(ctx context.Context, arg sqlcdb.CreateMediaAssetParams) (sqlcdb.MediaAsset, error)
	GetMediaAsset(ctx context.Context, id uuid.UUID) (sqlcdb.MediaAsset, error)
}

// Handler melayani unggah (admin) dan penyajian (publik) gambar.
type Handler struct {
	repo  Repo
	store storage.ObjectStorage
	limit int64
}

// NewHandler membuat Handler. maxUpload di atas 5 MiB dipangkas mengikuti batas database.
func NewHandler(repo Repo, store storage.ObjectStorage, maxUpload int64) *Handler {
	if maxUpload <= 0 || maxUpload > maxFileBytes {
		maxUpload = maxFileBytes
	}
	return &Handler{repo: repo, store: store, limit: maxUpload}
}

// save menyimpan ke storage lalu database; object dihapus lagi jika insert gagal.
func (h *Handler) save(ctx context.Context, data []byte, filename string, uploader uuid.NullUUID) (sqlcdb.MediaAsset, error) {
	var none sqlcdb.MediaAsset
	out, mime, ext, cfg, err := sanitize(data)
	if err != nil {
		return none, err
	}
	// Hasil re-encode bisa lebih besar dari berkas asli.
	if int64(len(out)) > h.limit {
		return none, tooLarge()
	}
	now := time.Now().UTC()
	key := fmt.Sprintf("questions/%04d/%02d/%s.%s", now.Year(), now.Month(), uuid.NewString(), ext)
	if err := h.store.Put(ctx, key, bytes.NewReader(out), int64(len(out)), mime); err != nil {
		return none, err
	}
	sum := sha256.Sum256(out)
	width, height := int32(cfg.Width), int32(cfg.Height) //nolint:gosec // sudah dibatasi maxDimension
	asset, err := h.repo.CreateMediaAsset(ctx, sqlcdb.CreateMediaAssetParams{
		StorageKey: key, OriginalFilename: cleanFilename(filename), MimeType: mime,
		SizeBytes: int32(len(out)), //nolint:gosec // <= maxFileBytes
		Width:     &width, Height: &height, Sha256: hex.EncodeToString(sum[:]), UploadedBy: uploader,
	})
	if err != nil {
		cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if delErr := h.store.Delete(cleanup, key); delErr != nil {
			slog.Error("media_orphan_object", slog.String("key", key), slog.Any("error", delErr))
		}
		return none, fmt.Errorf("media: simpan metadata: %w", err)
	}
	return asset, nil
}

// Save memvalidasi lalu menyimpan gambar di luar HTTP (dipakai seeder).
func (h *Handler) Save(ctx context.Context, data []byte, filename string, uploader uuid.NullUUID) (sqlcdb.MediaAsset, error) {
	return h.save(ctx, data, filename, uploader)
}

// Upload adalah POST /api/v1/admin/media (multipart, field "file").
func (h *Handler) Upload(c *gin.Context) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.limit+multipartOverhead)
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		switch {
		case errors.As(err, &maxErr):
			return tooLarge()
		case errors.Is(err, http.ErrMissingFile):
			return fileError("wajib diisi")
		default:
			return httpx.BadRequest("Body harus berupa multipart/form-data.")
		}
	}
	defer func() {
		_ = file.Close()
		_ = c.Request.MultipartForm.RemoveAll()
	}()
	if header.Size > h.limit {
		return tooLarge()
	}
	data, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	var uploader uuid.NullUUID
	if user, ok := auth.CurrentUser(c); ok {
		uploader = uuid.NullUUID{UUID: user.ID, Valid: true}
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()
	a, err := h.save(ctx, data, header.Filename, uploader)
	if err != nil {
		return err
	}
	httpx.OK(c, http.StatusCreated, gin.H{
		"id": a.ID, "url": "/api/v1/media/" + a.ID.String(), "mime_type": a.MimeType,
		"size_bytes": a.SizeBytes, "width": a.Width, "height": a.Height, "original_filename": a.OriginalFilename,
	})
	return nil
}

// Serve adalah GET /api/v1/media/:id (publik).
func (h *Handler) Serve(c *gin.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return httpx.NotFound()
	}
	ctx, cancel := context.WithTimeout(c.Request.Context(), 20*time.Second)
	defer cancel()
	a, err := h.repo.GetMediaAsset(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return httpx.NotFound()
	}
	if err != nil {
		return err
	}
	etag := `"` + a.Sha256 + `"`
	headers := map[string]string{
		"Cache-Control":       "public, max-age=31536000, immutable",
		"ETag":                etag,
		"Content-Disposition": "inline",
	}
	if strings.Contains(c.GetHeader("If-None-Match"), etag) {
		for k, v := range headers {
			c.Header(k, v)
		}
		c.Status(http.StatusNotModified)
		return nil
	}
	body, _, err := h.store.Get(ctx, a.StorageKey)
	if errors.Is(err, storage.ErrNotFound) {
		return httpx.NotFound().WithCause(err)
	}
	if err != nil {
		return err
	}
	defer func() { _ = body.Close() }()
	c.DataFromReader(http.StatusOK, int64(a.SizeBytes), a.MimeType, body, headers)
	return nil
}
