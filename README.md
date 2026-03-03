# ratelimit

Production-ready rate limiting for Go services. Provides token bucket and sliding window algorithms with per-key tracking and goroutine-safe operation.

Rate limiting is essential for protecting APIs and services from abuse, enforcing usage quotas, and ensuring fair resource allocation. This library provides two industry-standard algorithms — **token bucket** for burst-tolerant rate limiting and **sliding window** for strict request counting — both with zero external dependencies.

Designed for use in HTTP middleware, gRPC interceptors, message queue consumers, and any system that needs to throttle operations by key (user ID, IP address, API key, endpoint, etc.). The `Limiter` interface makes it easy to swap implementations or add custom backends like Redis for distributed rate limiting.

## Installation

```bash
go get github.com/helix-acme-corp-demo/ratelimit
```

## Quick Start

```go
package main

import (
    "context"
    "fmt"
    "time"

    "github.com/helix-acme-corp-demo/ratelimit"
)

func main() {
    // Create a token bucket limiter: 100 requests per minute, burst of 10
    limiter := ratelimit.TokenBucket(
        ratelimit.WithRate(100, time.Minute),
        ratelimit.WithBurst(10),
    )

    decision := limiter.Allow(context.Background(), "user:123")
    if !decision.Allowed {
        fmt.Printf("Rate limited. Retry after %v\n", decision.RetryAfter)
        return
    }
    fmt.Println("Request allowed")
}
```

## API Reference

### Types

- `Limiter` — Interface for rate limiters with `Allow(ctx, key) Decision` and `Reset(ctx, key)`
- `Decision` — Result of a rate limit check: `Allowed bool`, `Remaining int`, `RetryAfter time.Duration`
- `Option` — Functional option for configuring limiters

### Constructors

- `TokenBucket(opts ...Option) Limiter` — Creates a token bucket rate limiter
- `SlidingWindow(opts ...Option) Limiter` — Creates a sliding window rate limiter

### Options

- `WithRate(count int, window time.Duration)` — Set the rate limit (e.g., 100 requests per minute)
- `WithBurst(n int)` — Set the burst size for token bucket (max tokens available at once)

## Configuration

```go
// High-throughput API endpoint
limiter := ratelimit.TokenBucket(
    ratelimit.WithRate(1000, time.Minute),
    ratelimit.WithBurst(50),
)

// Strict per-user limit
limiter := ratelimit.SlidingWindow(
    ratelimit.WithRate(10, time.Second),
)
```

## HTTP Middleware Example

```go
func RateLimitMiddleware(limiter ratelimit.Limiter) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            key := r.RemoteAddr
            decision := limiter.Allow(r.Context(), key)
            if !decision.Allowed {
                http.Error(w, "Too Many Requests", http.StatusTooManyRequests)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

## License

MIT
