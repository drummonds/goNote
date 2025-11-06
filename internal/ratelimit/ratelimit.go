package ratelimit

import (
	"context"

	"golang.org/x/time/rate"
)

// Limiter wraps rate limiting functionality
type Limiter interface {
	// Wait blocks until the rate limiter allows an action to proceed
	Wait(ctx context.Context) error
	// Allow returns true if an action can proceed immediately
	Allow() bool
}

// TokenBucketLimiter implements rate limiting using a token bucket algorithm
type TokenBucketLimiter struct {
	limiter *rate.Limiter
}

// NewTokenBucketLimiter creates a new rate limiter
// requestsPerSecond: maximum sustained rate
// burstSize: maximum burst size (number of requests that can happen simultaneously)
func NewTokenBucketLimiter(requestsPerSecond float64, burstSize int) *TokenBucketLimiter {
	return &TokenBucketLimiter{
		limiter: rate.NewLimiter(rate.Limit(requestsPerSecond), burstSize),
	}
}

// Wait blocks until the rate limiter allows an action to proceed
func (l *TokenBucketLimiter) Wait(ctx context.Context) error {
	return l.limiter.Wait(ctx)
}

// Allow returns true if an action can proceed immediately
func (l *TokenBucketLimiter) Allow() bool {
	return l.limiter.Allow()
}

// SetLimit updates the rate limit
func (l *TokenBucketLimiter) SetLimit(requestsPerSecond float64) {
	l.limiter.SetLimit(rate.Limit(requestsPerSecond))
}

// SetBurst updates the burst size
func (l *TokenBucketLimiter) SetBurst(burstSize int) {
	l.limiter.SetBurst(burstSize)
}

// NoOpLimiter is a limiter that doesn't actually limit (useful for testing)
type NoOpLimiter struct{}

// NewNoOpLimiter creates a limiter that allows all requests immediately
func NewNoOpLimiter() *NoOpLimiter {
	return &NoOpLimiter{}
}

// Wait always returns immediately
func (l *NoOpLimiter) Wait(ctx context.Context) error {
	return nil
}

// Allow always returns true
func (l *NoOpLimiter) Allow() bool {
	return true
}
