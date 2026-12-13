package storage

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"sync"
	"time"
)

// Memory adalah ObjectStorage in-memory untuk test. Aman dipakai konkuren.
type Memory struct {
	mu      sync.Mutex
	objects map[string]memObject
	// PingErr, jika diisi, dikembalikan oleh Ping (untuk mensimulasikan storage mati).
	PingErr error
}

type memObject struct {
	data []byte
	info ObjectInfo
}

var _ ObjectStorage = (*Memory)(nil)

// NewMemory membuat storage in-memory kosong.
func NewMemory() *Memory {
	return &Memory{objects: map[string]memObject{}}
}

// Put menyimpan object.
func (m *Memory) Put(_ context.Context, key string, r io.Reader, size int64, contentType string) error {
	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	if size >= 0 && int64(len(data)) != size {
		return fmt.Errorf("storage: ukuran tidak cocok: deklarasi %d, aktual %d", size, len(data))
	}
	sum := sha256.Sum256(data)
	m.mu.Lock()
	defer m.mu.Unlock()
	m.objects[key] = memObject{data: data, info: ObjectInfo{
		Key: key, Size: int64(len(data)), ContentType: contentType,
		ETag: hex.EncodeToString(sum[:]), LastModified: time.Now(),
	}}
	return nil
}

// Get membaca object.
func (m *Memory) Get(_ context.Context, key string) (io.ReadCloser, ObjectInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	obj, ok := m.objects[key]
	if !ok {
		return nil, ObjectInfo{}, ErrNotFound
	}
	return io.NopCloser(bytes.NewReader(obj.data)), obj.info, nil
}

// Delete menghapus object.
func (m *Memory) Delete(_ context.Context, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.objects, key)
	return nil
}

// Ping mengembalikan PingErr.
func (m *Memory) Ping(_ context.Context) error { return m.PingErr }

// Len mengembalikan jumlah object (helper test).
func (m *Memory) Len() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.objects)
}
