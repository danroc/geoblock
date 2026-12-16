package main

import (
	"context"
	"time"
)

// retryPolicy configures retryWithBackoff.
type retryPolicy struct {
	attempts  int
	baseDelay time.Duration
}

// defaultRetryPolicy is the retry policy used for database updates: 3 attempts
// starting at a 2s delay that doubles after each attempt.
var defaultRetryPolicy = retryPolicy{attempts: 3, baseDelay: 2 * time.Second}

// retryWithBackoff calls fn, retrying with exponential backoff while it returns an
// error. Before each retry it calls onRetry with the error and the upcoming
// delay. It stops on success, when the attempts are exhausted, or when the
// context is canceled. The last error is returned, or the context error if
// cancellation came first.
func retryWithBackoff(
	ctx context.Context,
	policy retryPolicy,
	fn func(context.Context) error,
	onRetry func(err error, delay time.Duration),
) error {
	delay := policy.baseDelay

	for attempt := 1; ; attempt++ {
		if err := ctx.Err(); err != nil {
			return err
		}

		err := fn(ctx)
		if err == nil {
			return nil
		}

		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}

		if attempt >= policy.attempts {
			return err
		}

		onRetry(err, delay)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}

		delay *= 2
	}
}
