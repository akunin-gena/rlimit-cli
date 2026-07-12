package main

import (
	"errors"
	"sort"
	"sync"
	"time"
)

var (
	ErrInvalidRate  = errors.New("rate must be positive")
	ErrInvalidBurst = errors.New("burst must be positive")
)

type Limiter struct {
	mu      sync.Mutex
	rate    float64
	burst   float64
	buckets map[string]*bucket
	now     func() time.Time
}

type bucket struct {
	tokens   float64
	last     time.Time
	allowed  uint64
	rejected uint64
}

type Decision struct {
	Key       string
	Allowed   bool
	Remaining float64
	Rejected  uint64
}

type KeyStat struct {
	Key       string  `json:"key"`
	Allowed   uint64  `json:"allowed"`
	Rejected  uint64  `json:"rejected"`
	Remaining float64 `json:"remaining"`
}

type Snapshot struct {
	Rate     float64   `json:"rate"`
	Burst    float64   `json:"burst"`
	Allowed  uint64    `json:"allowed"`
	Rejected uint64    `json:"rejected"`
	Keys     []KeyStat `json:"keys"`
}

func NewLimiter(rate, burst float64) (*Limiter, error) {
	if rate <= 0 {
		return nil, ErrInvalidRate
	}
	if burst <= 0 {
		return nil, ErrInvalidBurst
	}
	return &Limiter{
		rate:    rate,
		burst:   burst,
		buckets: make(map[string]*bucket),
		now:     time.Now,
	}, nil
}

func (l *Limiter) Allow(key string) Decision {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	b, ok := l.buckets[key]
	if !ok {
		b = &bucket{tokens: l.burst, last: now}
		l.buckets[key] = b
	}
	l.refill(b, now)

	if b.tokens >= 1 {
		b.tokens--
		b.allowed++
		return Decision{Key: key, Allowed: true, Remaining: b.tokens, Rejected: b.rejected}
	}
	b.rejected++
	return Decision{Key: key, Allowed: false, Remaining: b.tokens, Rejected: b.rejected}
}

func (l *Limiter) Snapshot() Snapshot {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	keys := make([]string, 0, len(l.buckets))
	for key := range l.buckets {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	snap := Snapshot{Rate: l.rate, Burst: l.burst, Keys: make([]KeyStat, 0, len(keys))}
	for _, key := range keys {
		b := l.buckets[key]
		l.refill(b, now)
		snap.Allowed += b.allowed
		snap.Rejected += b.rejected
		snap.Keys = append(snap.Keys, KeyStat{
			Key:       key,
			Allowed:   b.allowed,
			Rejected:  b.rejected,
			Remaining: b.tokens,
		})
	}
	return snap
}

func (l *Limiter) refill(b *bucket, now time.Time) {
	if !now.After(b.last) {
		return
	}
	b.tokens += now.Sub(b.last).Seconds() * l.rate
	if b.tokens > l.burst {
		b.tokens = l.burst
	}
	b.last = now
}
