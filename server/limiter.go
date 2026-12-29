package main

import (
	"sync"
	"time"
)

// attemptLimiter slows down repeated failed sign-in attempts per client.
type attemptLimiter struct {
	mu      sync.Mutex
	buckets map[string]*limitBucket
}

type limitBucket struct {
	fails int
	reset time.Time
}

func newAttemptLimiter() *attemptLimiter { return &attemptLimiter{buckets: map[string]*limitBucket{}} }

// allow reports whether the key may attempt another sign-in.
func (l *attemptLimiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.buckets[key]
	if b == nil || time.Now().After(b.reset) {
		return true
	}
	return b.fails < 12
}

func (l *attemptLimiter) fail(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	b := l.buckets[key]
	if b == nil || time.Now().After(b.reset) {
		b = &limitBucket{reset: time.Now().Add(10 * time.Minute)}
		l.buckets[key] = b
	}
	b.fails++
}

func (l *attemptLimiter) clear(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.buckets, key)
}
