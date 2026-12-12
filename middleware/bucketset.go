package middleware

import (
	"sync"
	"time"
)

// maxRateLimitKeys bounds the memory of one process-local keyed limiter.
const maxRateLimitKeys = 100_000

// tokenBucket is a process-local token bucket: it starts full, gains one token
// every interval and never holds more than capacity tokens.
type tokenBucket struct {
	mu       sync.Mutex
	capacity int64
	interval time.Duration
	tokens   int64
	last     time.Time // the instant up to which refills are accounted for
}

func newTokenBucket(interval time.Duration, capacity int64) *tokenBucket {
	if interval <= 0 {
		interval = time.Nanosecond
	}
	return &tokenBucket{capacity: capacity, interval: interval, tokens: capacity, last: time.Now()}
}

// refill adds the tokens earned since last. Callers hold b.mu.
func (b *tokenBucket) refill(now time.Time) {
	earned := int64(now.Sub(b.last) / b.interval)
	if earned <= 0 {
		return
	}
	if b.tokens += earned; b.tokens >= b.capacity {
		b.tokens = b.capacity
		b.last = now
		return
	}
	b.last = b.last.Add(time.Duration(earned) * b.interval)
}

// takeAvailable removes up to n tokens and returns how many it removed.
func (b *tokenBucket) takeAvailable(n int64) int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill(time.Now())
	if n > b.tokens {
		n = b.tokens
	}
	if n < 0 {
		n = 0
	}
	b.tokens -= n
	return n
}

// available reports the tokens that could be taken now.
func (b *tokenBucket) available() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refill(time.Now())
	return b.tokens
}

// bucketSet holds one token bucket per key. A bucket that has refilled
// completely behaves like a new one, so it can be dropped.
type bucketSet struct {
	mu       sync.Mutex
	rate     int64
	interval time.Duration
	max      int
	buckets  map[string]*tokenBucket
	overflow *tokenBucket // shared by new keys while the set is full
	swept    time.Time
}

func newBucketSet(rate int64, interval time.Duration, maxKeys int) *bucketSet {
	return &bucketSet{rate: rate, interval: interval, max: maxKeys,
		buckets: map[string]*tokenBucket{}, overflow: newTokenBucket(interval, rate)}
}

func (s *bucketSet) get(key string) *tokenBucket {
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
			if b.available() >= s.rate {
				delete(s.buckets, k)
			}
		}
		full = len(s.buckets) >= s.max
	}
	if full {
		return s.overflow
	}
	b := newTokenBucket(s.interval, s.rate)
	s.buckets[key] = b
	return b
}

func (s *bucketSet) size() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.buckets)
}
