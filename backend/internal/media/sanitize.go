// Package media menangani unggah dan penyajian gambar soal.
package media

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"path"
	"strings"
	"unicode"

	"golang.org/x/image/webp"

	"mathsmp/backend/internal/httpx"
)

const maxDimension = 4000

func tooLarge() error {
	return httpx.NewError(http.StatusRequestEntityTooLarge, httpx.CodePayloadTooLarge, "Ukuran gambar maksimal 5 MB.")
}

func unsupported() error {
	return httpx.NewError(http.StatusUnsupportedMediaType, httpx.CodeUnsupportedMediaType,
		"Format gambar tidak didukung (gunakan PNG, JPG, atau WEBP).")
}

func fileError(message string) error {
	return httpx.Validation(httpx.FieldError{Field: "file", Message: message})
}

// sanitize memeriksa isi berkas dan membuang metadata (EXIF/GPS) dengan re-encode.
// ponytail: WEBP disimpan apa adanya (stdlib tanpa encoder) dan orientasi EXIF JPEG tidak diterapkan;
// tambahkan pembacaan orientasi bila foto kamera tampil miring.
func sanitize(data []byte) (out []byte, mime, ext string, cfg image.Config, err error) {
	var decodeConfig func(io.Reader) (image.Config, error)
	var decode func(io.Reader) (image.Image, error)
	var encode func(io.Writer, image.Image) error
	switch mime = http.DetectContentType(data); mime {
	case "image/png":
		ext, decodeConfig, decode, encode = "png", png.DecodeConfig, png.Decode, png.Encode
	case "image/jpeg":
		ext, decodeConfig, decode = "jpg", jpeg.DecodeConfig, jpeg.Decode
		encode = func(w io.Writer, m image.Image) error { return jpeg.Encode(w, m, &jpeg.Options{Quality: 90}) }
	case "image/webp":
		ext, decodeConfig = "webp", webp.DecodeConfig
	default:
		return nil, "", "", cfg, unsupported()
	}
	if cfg, err = decodeConfig(bytes.NewReader(data)); err != nil {
		return nil, "", "", cfg, unsupported()
	}
	// Dicek sebelum decode penuh (decompression bomb).
	if cfg.Width > maxDimension || cfg.Height > maxDimension {
		return nil, "", "", cfg, fileError("dimensi gambar maksimal 4000×4000 piksel")
	}
	if encode == nil {
		return data, mime, ext, cfg, nil
	}
	img, err := decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", "", cfg, unsupported()
	}
	var buf bytes.Buffer
	if err := encode(&buf, img); err != nil {
		return nil, "", "", cfg, fmt.Errorf("media: encode: %w", err)
	}
	return buf.Bytes(), mime, ext, cfg, nil
}

func cleanFilename(name string) string {
	name = path.Base(strings.ReplaceAll(strings.ToValidUTF8(name, ""), `\`, "/"))
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	if runes := []rune(name); len(runes) > 255 {
		name = string(runes[:255])
	}
	if name == "" || name == "." || name == "/" {
		return "gambar"
	}
	return name
}
