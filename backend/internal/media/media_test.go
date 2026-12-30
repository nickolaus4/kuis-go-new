package media

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/google/uuid"

	"mathsmp/backend/internal/db/sqlcdb"
	"mathsmp/backend/internal/httpx"
	"mathsmp/backend/internal/storage"
)

type failingRepo struct{ Repo }

func (failingRepo) CreateMediaAsset(context.Context, sqlcdb.CreateMediaAssetParams) (sqlcdb.MediaAsset, error) {
	return sqlcdb.MediaAsset{}, errors.New("insert gagal")
}

func encodePNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestSaveCompensatesFailedInsert(t *testing.T) {
	store := storage.NewMemory()
	_, err := NewHandler(failingRepo{}, store, 0).save(context.Background(), encodePNG(t, 2, 2), "a.png", uuid.NullUUID{})
	if err == nil || store.Len() != 0 {
		t.Fatalf("err = %v, object tersisa = %d", err, store.Len())
	}
}

func TestSanitize(t *testing.T) {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 4, 3)), nil); err != nil {
		t.Fatal(err)
	}
	// Sisipkan segmen APP1 EXIF tepat setelah SOI.
	exif := append([]byte{0xFF, 0xE1, 0x00, 0x0B}, "Exif\x00\x00GPS"...)
	withExif := append(append(append([]byte{}, buf.Bytes()[:2]...), exif...), buf.Bytes()[2:]...)
	out, mime, _, cfg, err := sanitize(withExif)
	if err != nil || mime != "image/jpeg" || cfg.Width != 4 || cfg.Height != 3 || bytes.Contains(out, []byte("Exif")) {
		t.Fatalf("jpeg: %s %+v %v", mime, cfg, err)
	}

	webpData, err := base64.StdEncoding.DecodeString("UklGRhoAAABXRUJQVlA4TA0AAAAvAAAAEAcQERGIiP4HAA==")
	if err != nil {
		t.Fatal(err)
	}
	if _, mime, _, _, err := sanitize(webpData); err != nil || mime != "image/webp" {
		t.Fatalf("webp: %s %v", mime, err)
	}

	for name, tc := range map[string]struct {
		data []byte
		code string
	}{
		"teks":          {[]byte("bukan gambar"), httpx.CodeUnsupportedMediaType},
		"svg":           {[]byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`), httpx.CodeUnsupportedMediaType},
		"png rusak":     {encodePNG(t, 2, 2)[:20], httpx.CodeUnsupportedMediaType},
		"terlalu lebar": {encodePNG(t, 5000, 5000), httpx.CodeValidation},
	} {
		_, _, _, _, err := sanitize(tc.data)
		if err == nil || httpx.AsAppError(err).Code != tc.code {
			t.Errorf("%s: %v, ingin %s", name, err, tc.code)
		}
	}
}

func TestCleanFilename(t *testing.T) {
	for in, want := range map[string]string{`C:\x\a.png`: "a.png", "../../b\n.png": "b.png", "": "gambar"} {
		if got := cleanFilename(in); got != want {
			t.Errorf("%q → %q, ingin %q", in, got, want)
		}
	}
}
