package ratelimit_test

import (
	"context"
	"fmt"
	"time"

	"github.com/helix-acme-corp-demo/ratelimit"
)

func ExampleTokenBucket() {
	limiter := ratelimit.TokenBucket(
		ratelimit.WithRate(100, time.Minute),
		ratelimit.WithBurst(10),
	)

	decision := limiter.Allow(context.Background(), "user:123")
	fmt.Println("allowed:", decision.Allowed)
	// Output: allowed: true
}

func ExampleSlidingWindow() {
	limiter := ratelimit.SlidingWindow(
		ratelimit.WithRate(50, time.Minute),
	)

	decision := limiter.Allow(context.Background(), "api:/users")
	fmt.Println("allowed:", decision.Allowed)
	// Output: allowed: true
}
