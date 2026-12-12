package middleware

import (
	"sync"
	"time"

	"github.com/juju/ratelimit"
)

// maxRateLimitKeys bounds the memory of one process-local keyed limiter.
const maxRateLimitKeys = 100_000

// bucketSet holds one token bucket per key. A bucket that has refilled
// completely behaves like a new one, so it can be dropped.
type bucketSet struct {
	mu       sync.Mutex
	rate     int64
	interval time.Duration
	max      int
	buckets  map[string]*ratelimit.Bucket
	overflow *ratelimit.Bucket // shared by new keys while the set is full
	swept    time.Time
}

func newBucketSet(rate int64, interval time.Duration, maxKeys int) *bucketSet {
	return &bucketSet{rate: rate, interval: interval, max: maxKeys,
		buckets: map[string]*ratelimit.Bucket{}, overflow: ratelimit.NewBucket(interval, rate)}
}

func (s *bucketSet) get(key string) *ratelimit.Bucket {
	s.mu.Lock()
	defer s.mu.Unlock()
	if b, ok := s.buckets[key]; ok {
		return b
	}
	// Sweep once a minute, or when full (at most once per refill period).
	now := time.Now()
	full := len(s.buckets) >= s.max
	if now.Sub(s.swept) >= time.Minute || (full && now.Sub(s.swept) >= s.interval) {
		s.swept = now
		for k, b := range s.buckets {
			if b.Available() >= s.rate {
				delete(s.buckets, k)
			}
		}
		full = len(s.buckets) >= s.max
	}
	if full {
		return s.overflow
	}
	b := ratelimit.NewBucket(s.interval, s.rate)
	s.buckets[key] = b
	return b
}

func (s *bucketSet) size() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.buckets)
}
