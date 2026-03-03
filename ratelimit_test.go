package ratelimit_test

import (
	"context"
	"testing"
	"time"

	"github.com/helix-acme-corp-demo/ratelimit"
)

func TestTokenBucketAllow(t *testing.T) {
	limiter := ratelimit.TokenBucket(
		ratelimit.WithRate(5, time.Second),
		ratelimit.WithBurst(5),
	)
	ctx := context.Background()

	for i := 0; i < 5; i++ {
		d := limiter.Allow(ctx, "test-key")
		if !d.Allowed {
			t.Fatalf("request %d should be allowed", i)
		}
	}
	d := limiter.Allow(ctx, "test-key")
	if d.Allowed {
		t.Fatal("6th request should be denied")
	}
	if d.RetryAfter <= 0 {
		t.Fatal("RetryAfter should be positive")
	}
}

func TestTokenBucketSeparateKeys(t *testing.T) {
	limiter := ratelimit.TokenBucket(
		ratelimit.WithRate(1, time.Second),
		ratelimit.WithBurst(1),
	)
	ctx := context.Background()

	d1 := limiter.Allow(ctx, "key-a")
	d2 := limiter.Allow(ctx, "key-b")
	if !d1.Allowed || !d2.Allowed {
		t.Fatal("different keys should be independent")
	}
}

func TestTokenBucketReset(t *testing.T) {
	limiter := ratelimit.TokenBucket(
		ratelimit.WithRate(1, time.Minute),
		ratelimit.WithBurst(1),
	)
	ctx := context.Background()

	limiter.Allow(ctx, "key")
	limiter.Reset(ctx, "key")
	d := limiter.Allow(ctx, "key")
	if !d.Allowed {
		t.Fatal("should be allowed after reset")
	}
}

func TestSlidingWindowAllow(t *testing.T) {
	limiter := ratelimit.SlidingWindow(
		ratelimit.WithRate(3, time.Second),
	)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		d := limiter.Allow(ctx, "test-key")
		if !d.Allowed {
			t.Fatalf("request %d should be allowed", i)
		}
	}
	d := limiter.Allow(ctx, "test-key")
	if d.Allowed {
		t.Fatal("4th request should be denied")
	}
}

func TestSlidingWindowReset(t *testing.T) {
	limiter := ratelimit.SlidingWindow(
		ratelimit.WithRate(1, time.Minute),
	)
	ctx := context.Background()

	limiter.Allow(ctx, "key")
	limiter.Reset(ctx, "key")
	d := limiter.Allow(ctx, "key")
	if !d.Allowed {
		t.Fatal("should be allowed after reset")
	}
}
