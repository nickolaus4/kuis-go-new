package auth

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestTakeConcurrentNeverExceedsBurst(t *testing.T) {
	for range 200 {
		l := newLimiter(5, time.Hour)
		var ok atomic.Int32
		var wg sync.WaitGroup
		start := make(chan struct{})
		for range 50 {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				if l.take("k") == 0 {
					ok.Add(1)
				}
			}()
		}
		close(start)
		wg.Wait()
		if n := ok.Load(); n != 5 {
			t.Fatalf("lolos %d, harus 5", n)
		}
	}
}
