// Package storage menyediakan abstraksi object storage (SeaweedFS via S3 API).
package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

// ErrNotFound dikembalikan jika object tidak ada.
var ErrNotFound = errors.New("storage: object tidak ditemukan")

// ErrBucketMissing dikembalikan Ping jika bucket belum dibuat.
var ErrBucketMissing = errors.New("storage: bucket tidak ditemukan")

// ObjectInfo adalah metadata object.
type ObjectInfo struct {
	Key          string
	Size         int64
	ContentType  string
	ETag         string
	LastModified time.Time
}

// ObjectStorage adalah kontrak penyimpanan object yang dipakai aplikasi.
// Implementasi: S3 (produksi/dev) dan Memory (test).
type ObjectStorage interface {
	Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
	// Get mengembalikan isi object; pemanggil wajib menutup ReadCloser.
	Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error)
	Delete(ctx context.Context, key string) error
	// Ping memastikan storage dapat dijangkau dan bucket tersedia.
	Ping(ctx context.Context) error
}
