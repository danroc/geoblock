package main

import (
	"context"
	"time"
)

// Default retry policy: 3 attempts with a 2s initial backoff delay.
const (
	retryAttempts  = 3
	retryBaseDelay = 2 * time.Second
)

// retryPolicy configures retryWithBackoff.
type retryPolicy struct {
	attempts  int
	baseDelay time.Duration
}

// defaultRetryPolicy is the retry policy used for database updates.
var defaultRetryPolicy = retryPolicy{
	attempts:  retryAttempts,
	baseDelay: retryBaseDelay,
}

// retryWithBackoff calls fn, retrying with exponential backoff while it returns an
// error. Before each retry it calls onRetry (if non-nil) with the error and the
// upcoming delay. It stops on success, when the attempts are exhausted, or when
// the context is canceled. The last error is returned, or the context error if
// cancellation came first. An attempts value < 1 is normalized to 1, so a
// zero-value policy still calls fn once.
func retryWithBackoff(
	ctx context.Context,
	policy retryPolicy,
	fn func(context.Context) error,
	onRetry func(err error, delay time.Duration),
) error {
	// Normalize a zero-value policy so fn is called at least once.
	if policy.attempts < 1 {
		policy.attempts = 1
	}
	delay := policy.baseDelay

	var err error
	for attempt := 1; attempt <= policy.attempts; attempt++ {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err = fn(ctx); err == nil {
			return nil
		}

		if ctx.Err() != nil {
			return ctx.Err()
		}

		if attempt == policy.attempts {
			break
		}

		if onRetry != nil {
			onRetry(err, delay)
		}

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}

		delay *= 2
	}

	return err
}
