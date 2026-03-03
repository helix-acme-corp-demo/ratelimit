package ratelimit

import (
	"context"
	"sync"
	"time"
)

// Decision represents the result of a rate limit check.
type Decision struct {
	Allowed    bool
	Remaining  int
	RetryAfter time.Duration
}

// Limiter defines the interface for rate limiters.
type Limiter interface {
	Allow(ctx context.Context, key string) Decision
	Reset(ctx context.Context, key string)
}

// Option is a functional option for configuring limiters.
type Option func(*config)

type config struct {
	count  int
	window time.Duration
	burst  int
}

func defaultConfig() config {
	return config{
		count:  100,
		window: time.Minute,
		burst:  10,
	}
}

// WithRate sets the rate limit: count requests per window duration.
func WithRate(count int, window time.Duration) Option {
	return func(c *config) {
		c.count = count
		c.window = window
	}
}

// WithBurst sets the maximum burst size for token bucket limiters.
func WithBurst(n int) Option {
	return func(c *config) {
		c.burst = n
	}
}

// --- Token Bucket ---

type tokenBucketEntry struct {
	tokens   float64
	lastTime time.Time
}

type tokenBucket struct {
	mu     sync.Mutex
	cfg    config
	states map[string]*tokenBucketEntry
}

// TokenBucket creates a token bucket rate limiter.
// Default: 100 requests per minute, burst of 10.
func TokenBucket(opts ...Option) Limiter {
	cfg := defaultConfig()
	for _, o := range opts {
		o(&cfg)
	}
	return &tokenBucket{
		cfg:    cfg,
		states: make(map[string]*tokenBucketEntry),
	}
}

func (tb *tokenBucket) Allow(_ context.Context, key string) Decision {
	tb.mu.Lock()
	defer tb.mu.Unlock()

	now := time.Now()
	entry, exists := tb.states[key]
	if !exists {
		entry = &tokenBucketEntry{
			tokens:   float64(tb.cfg.burst),
			lastTime: now,
		}
		tb.states[key] = entry
	}

	// Replenish tokens based on elapsed time.
	elapsed := now.Sub(entry.lastTime)
	rate := float64(tb.cfg.count) / tb.cfg.window.Seconds()
	entry.tokens += elapsed.Seconds() * rate
	if entry.tokens > float64(tb.cfg.burst) {
		entry.tokens = float64(tb.cfg.burst)
	}
	entry.lastTime = now

	if entry.tokens >= 1.0 {
		entry.tokens -= 1.0
		return Decision{
			Allowed:   true,
			Remaining: int(entry.tokens),
		}
	}

	// Calculate retry-after: time until one token is available.
	deficit := 1.0 - entry.tokens
	retrySeconds := deficit / rate
	return Decision{
		Allowed:    false,
		Remaining:  0,
		RetryAfter: time.Duration(retrySeconds * float64(time.Second)),
	}
}

func (tb *tokenBucket) Reset(_ context.Context, key string) {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	delete(tb.states, key)
}

// --- Sliding Window ---

type slidingWindowEntry struct {
	timestamps []time.Time
}

type slidingWindow struct {
	mu     sync.Mutex
	cfg    config
	states map[string]*slidingWindowEntry
}

// SlidingWindow creates a sliding window rate limiter.
// Default: 100 requests per minute.
func SlidingWindow(opts ...Option) Limiter {
	cfg := defaultConfig()
	for _, o := range opts {
		o(&cfg)
	}
	return &slidingWindow{
		cfg:    cfg,
		states: make(map[string]*slidingWindowEntry),
	}
}

func (sw *slidingWindow) Allow(_ context.Context, key string) Decision {
	sw.mu.Lock()
	defer sw.mu.Unlock()

	now := time.Now()
	entry, exists := sw.states[key]
	if !exists {
		entry = &slidingWindowEntry{}
		sw.states[key] = entry
	}

	// Remove timestamps outside the current window.
	windowStart := now.Add(-sw.cfg.window)
	pruned := entry.timestamps[:0]
	for _, ts := range entry.timestamps {
		if ts.After(windowStart) {
			pruned = append(pruned, ts)
		}
	}
	entry.timestamps = pruned

	if len(entry.timestamps) < sw.cfg.count {
		entry.timestamps = append(entry.timestamps, now)
		return Decision{
			Allowed:   true,
			Remaining: sw.cfg.count - len(entry.timestamps),
		}
	}

	// Calculate retry-after: time until the oldest timestamp falls out of the window.
	oldest := entry.timestamps[0]
	retryAfter := oldest.Add(sw.cfg.window).Sub(now)
	if retryAfter < 0 {
		retryAfter = 0
	}
	return Decision{
		Allowed:    false,
		Remaining:  0,
		RetryAfter: retryAfter,
	}
}

func (sw *slidingWindow) Reset(_ context.Context, key string) {
	sw.mu.Lock()
	defer sw.mu.Unlock()
	delete(sw.states, key)
}
