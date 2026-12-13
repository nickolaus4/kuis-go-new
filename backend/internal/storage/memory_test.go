package storage

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestMemoryRoundTrip(t *testing.T) {
	ctx := context.Background()
	m := NewMemory()
	if err := m.Put(ctx, "questions/a.png", strings.NewReader("data"), 4, "image/png"); err != nil {
		t.Fatal(err)
	}
	rc, info, err := m.Get(ctx, "questions/a.png")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rc.Close() }()
	b, _ := io.ReadAll(rc)
	if string(b) != "data" || info.ContentType != "image/png" || info.Size != 4 || info.ETag == "" {
		t.Fatalf("hasil Get salah: %q %+v", b, info)
	}
	if err := m.Delete(ctx, "questions/a.png"); err != nil {
		t.Fatal(err)
	}
	if _, _, err := m.Get(ctx, "questions/a.png"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("setelah Delete harus ErrNotFound, dapat %v", err)
	}
}

func TestMemorySizeMismatch(t *testing.T) {
	if err := NewMemory().Put(context.Background(), "k", strings.NewReader("abc"), 10, "text/plain"); err == nil {
		t.Fatal("ukuran tidak cocok harus error")
	}
}

func TestNewS3DoesNotDialNetwork(t *testing.T) {
	s, err := NewS3(S3Config{Endpoint: "127.0.0.1:1", AccessKey: "a", SecretKey: "b", Bucket: "x", Region: "us-east-1"})
	if err != nil || s == nil {
		t.Fatalf("NewS3 seharusnya sukses tanpa koneksi: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.Ping(ctx); err == nil {
		t.Fatal("Ping ke endpoint mati / context dibatalkan harus error")
	}
}
