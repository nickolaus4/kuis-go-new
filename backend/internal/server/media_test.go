package server

import (
	"bytes"
	"image"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestMediaUploadAndServe(t *testing.T) {
	a := newAdminApp(t)
	upload := func(data []byte, cookie string, want int) *httptest.ResponseRecorder {
		t.Helper()
		var body bytes.Buffer
		mw := multipart.NewWriter(&body)
		part, err := mw.CreateFormFile("file", "grafik.png")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = part.Write(data)
		_ = mw.Close()
		req := httptest.NewRequest("POST", "/api/v1/admin/media", &body)
		req.Header.Set("Content-Type", mw.FormDataContentType())
		return a.send(req, cookie, want)
	}
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewGray(image.Rect(0, 0, 30, 20))); err != nil {
		t.Fatal(err)
	}
	var asset struct {
		URL    string `json:"url"`
		Width  int    `json:"width"`
		Height int    `json:"height"`
	}
	a.decode(upload(img.Bytes(), a.admin, 201), &asset)

	got := a.send(httptest.NewRequest("GET", asset.URL, nil), "msmp_session=basi", 200)
	if got.Header().Get("Content-Type") != "image/png" || !strings.Contains(got.Header().Get("Cache-Control"), "immutable") ||
		got.Header().Get("Set-Cookie") != "" || got.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("header: %v", got.Header())
	}
	if cfg, err := png.DecodeConfig(got.Body); err != nil || cfg.Width != asset.Width || cfg.Height != asset.Height {
		t.Fatalf("gambar: %+v %v", cfg, err)
	}
	again := httptest.NewRequest("GET", asset.URL, nil)
	again.Header.Set("If-None-Match", got.Header().Get("ETag"))
	a.send(again, "", 304)

	upload([]byte("teks biasa"), a.admin, 415)
	upload(make([]byte, 6<<20), a.admin, 413)
	upload(make([]byte, 5<<20+10), a.admin, 413) // lolos batas body, gagal batas berkas
	upload(img.Bytes(), a.student, 403)
	upload(img.Bytes(), "", 401)
	a.call("POST", "/admin/media", "{}", a.admin, 400)
	a.call("GET", "/media/abc", "", "", 404)
	a.call("GET", "/media/00000000-0000-0000-0000-000000000001", "", "", 404)
}
