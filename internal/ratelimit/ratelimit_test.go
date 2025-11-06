package ratelimit

import (
	"context"
	"testing"
	"time"
)

func TestTokenBucketLimiter_Wait(t *testing.T) {
	limiter := NewTokenBucketLimiter(10, 1) // 10 requests per second, burst of 1

	ctx := context.Background()
	start := time.Now()

	// First request should be immediate
	if err := limiter.Wait(ctx); err != nil {
		t.Fatalf("Wait failed: %v", err)
	}

	// Second request should be delayed
	if err := limiter.Wait(ctx); err != nil {
		t.Fatalf("Wait failed: %v", err)
	}

	elapsed := time.Since(start)

	// Should take at least ~100ms (1/10 second)
	if elapsed < 50*time.Millisecond {
		t.Errorf("Rate limiting not working properly: elapsed=%v", elapsed)
	}
}

func TestTokenBucketLimiter_Allow(t *testing.T) {
	limiter := NewTokenBucketLimiter(10, 2) // 10 requests per second, burst of 2

	// First two requests should be allowed immediately (burst)
	if !limiter.Allow() {
		t.Error("First request should be allowed")
	}

	if !limiter.Allow() {
		t.Error("Second request should be allowed (burst)")
	}

	// Third request should not be allowed immediately
	if limiter.Allow() {
		t.Error("Third request should not be allowed immediately")
	}

	// Wait for token to be available
	time.Sleep(150 * time.Millisecond)

	// Now it should be allowed
	if !limiter.Allow() {
		t.Error("Request should be allowed after waiting")
	}
}

func TestTokenBucketLimiter_SetLimit(t *testing.T) {
	limiter := NewTokenBucketLimiter(1, 1) // 1 request per second

	// Update to 100 requests per second
	limiter.SetLimit(100)

	start := time.Now()
	ctx := context.Background()

	// These requests should be very fast now
	for i := 0; i < 10; i++ {
		if err := limiter.Wait(ctx); err != nil {
			t.Fatalf("Wait failed: %v", err)
		}
	}

	elapsed := time.Since(start)

	// Should take much less than 1 second
	if elapsed > 500*time.Millisecond {
		t.Errorf("Requests took too long after increasing limit: %v", elapsed)
	}
}

func TestNoOpLimiter(t *testing.T) {
	limiter := NewNoOpLimiter()
	ctx := context.Background()

	start := time.Now()

	// All requests should be immediate
	for i := 0; i < 100; i++ {
		if err := limiter.Wait(ctx); err != nil {
			t.Fatalf("Wait failed: %v", err)
		}

		if !limiter.Allow() {
			t.Error("Allow should always return true")
		}
	}

	elapsed := time.Since(start)

	// Should be very fast (no real limiting)
	if elapsed > 100*time.Millisecond {
		t.Errorf("NoOpLimiter took too long: %v", elapsed)
	}
}

func TestTokenBucketLimiter_ContextCancellation(t *testing.T) {
	limiter := NewTokenBucketLimiter(0.1, 1) // Very slow: 0.1 requests per second

	ctx, cancel := context.WithCancel(context.Background())

	// Cancel immediately
	cancel()

	// Wait should return context error
	err := limiter.Wait(ctx)
	if err == nil {
		t.Error("Wait should return error when context is cancelled")
	}

	if err != context.Canceled {
		t.Errorf("Expected context.Canceled error, got: %v", err)
	}
}
