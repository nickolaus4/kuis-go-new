package auth

import (
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// limiter adalah token bucket per key.
// ponytail: in-memory, cukup untuk 1 instance; pindah ke store bersama jika API diskalakan.
type limiter struct {
	mu      sync.Mutex
	every   time.Duration
	burst   int
	entries map[string]*entry
	purged  time.Time
}

type entry struct {
	bucket *rate.Limiter
	seen   time.Time
}

const idleAfter = 30 * time.Minute

func newLimiter(n int, per time.Duration) *limiter {
	return &limiter{every: per / time.Duration(n), burst: n, entries: map[string]*entry{}, purged: time.Now()}
}

func (l *limiter) get(key string) *rate.Limiter {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := time.Now()
	if now.Sub(l.purged) > idleAfter {
		for k, e := range l.entries {
			if now.Sub(e.seen) > idleAfter {
				delete(l.entries, k)
			}
		}
		l.purged = now
	}
	e := l.entries[key]
	if e == nil {
		e = &entry{bucket: rate.NewLimiter(rate.Every(l.every), l.burst)}
		l.entries[key] = e
	}
	e.seen = now
	return e.bucket
}

// peek mengembalikan lama tunggu tanpa memakai jatah (0 = boleh).
func (l *limiter) peek(key string) time.Duration {
	if t := l.get(key).Tokens(); t < 1 {
		return time.Duration((1 - t) * float64(l.every))
	}
	return 0
}

// take memakai satu jatah; mengembalikan lama tunggu jika habis.
func (l *limiter) take(key string) time.Duration {
	// Allow memeriksa dan memakai jatah secara atomik; cek terpisah bisa ditembus request paralel.
	if l.get(key).Allow() {
		return 0
	}
	return max(l.peek(key), time.Millisecond)
}
