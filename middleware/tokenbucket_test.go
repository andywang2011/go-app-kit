package middleware

import (
	"sync"
	"testing"
	"time"
)

func TestTokenBucketStartsFullAndDrains(t *testing.T) {
	b := newTokenBucket(time.Hour, 3) // no refill during the test
	if got := b.available(); got != 3 {
		t.Fatalf("available = %d, want 3", got)
	}
	if got := b.takeAvailable(2); got != 2 {
		t.Fatalf("take 2 = %d", got)
	}
	if got := b.takeAvailable(5); got != 1 {
		t.Fatalf("take 5 with 1 left = %d, want 1", got)
	}
	if got := b.takeAvailable(1); got != 0 {
		t.Fatalf("empty bucket gave %d tokens", got)
	}
}

func TestTokenBucketRefillsAndCaps(t *testing.T) {
	b := newTokenBucket(10*time.Millisecond, 2)
	b.takeAvailable(2)
	time.Sleep(35 * time.Millisecond)
	if got := b.available(); got != 2 {
		t.Fatalf("after 3 intervals available = %d, want the capacity 2", got)
	}
	time.Sleep(50 * time.Millisecond)
	if got := b.available(); got != 2 {
		t.Fatalf("bucket exceeded its capacity: %d", got)
	}
}

func TestTokenBucketNeverNegativeOrOversold(t *testing.T) {
	b := newTokenBucket(time.Hour, 100)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var granted int64
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 10 {
				n := b.takeAvailable(1)
				mu.Lock()
				granted += n
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if granted != 100 {
		t.Fatalf("granted %d tokens from a 100-token bucket", granted)
	}
	if b.takeAvailable(-4) != 0 {
		t.Fatal("negative take returned tokens")
	}
}

func TestTokenBucketZeroIntervalDoesNotPanic(t *testing.T) {
	b := newTokenBucket(0, 5)
	if b.takeAvailable(1) != 1 {
		t.Fatal("zero-interval bucket refused a token")
	}
}
