package server

import (
	"bytes"
	"log/slog"
	"os"
	"regexp"
	"testing"

	"github.com/gin-gonic/gin"

	"mathsmp/backend/internal/admin"
	"mathsmp/backend/internal/auth"
	"mathsmp/backend/internal/content"
	"mathsmp/backend/internal/media"
	"mathsmp/backend/internal/practice"
)

var (
	docRow    = regexp.MustCompile("(?m)^\\|\\s*(GET|POST|PUT|PATCH|DELETE)\\s*\\|\\s*`([^`?]+)")
	pathParam = regexp.MustCompile(`:\w+|\{\w+\}`)
)

// Setiap route harus ada di tabel endpoint docs/api.md.
func TestRoutesDocumented(t *testing.T) {
	raw, err := os.ReadFile("../../../docs/api.md")
	if err != nil {
		t.Skipf("docs/api.md tidak tersedia: %v", err)
	}
	documented := map[string]bool{}
	for _, m := range docRow.FindAllStringSubmatch(string(raw), -1) {
		documented[m[1]+" "+pathParam.ReplaceAllString(m[2], "{}")] = true
	}
	h, err := New(Deps{
		Logger:   slog.New(slog.NewTextHandler(&bytes.Buffer{}, nil)),
		Auth:     &auth.Handler{},
		Media:    &media.Handler{},
		Content:  &content.Handler{},
		Practice: &practice.Handler{},
		Admin:    &admin.Handler{},
	})
	if err != nil {
		t.Fatal(err)
	}
	var routes gin.RoutesInfo = h.Routes()
	for _, r := range routes {
		if key := r.Method + " " + pathParam.ReplaceAllString(r.Path, "{}"); !documented[key] {
			t.Errorf("route belum didokumentasikan di docs/api.md: %s %s", r.Method, r.Path)
		}
	}
}
