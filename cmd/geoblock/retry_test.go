package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

// errTest is the error returned by flakyFn.
var errTest = errors.New("operation failed")

// flakyFn fails the first `failures` calls, then succeeds.
type flakyFn struct {
	failures int
	calls    int
}

func (f *flakyFn) run(context.Context) error {
	f.calls++
	if f.calls <= f.failures {
		return errTest
	}
	return nil
}

// retryCall records one onRetry notification.
type retryCall struct {
	err   error
	delay time.Duration
}

func TestRetryWithBackoff(t *testing.T) {
	testPolicy := retryPolicy{attempts: 3, baseDelay: time.Millisecond}

	// collectRetry returns an onRetry callback that records notifications.
	collectRetry := func(calls *[]retryCall) func(error, time.Duration) {
		return func(err error, delay time.Duration) {
			*calls = append(*calls, retryCall{err: err, delay: delay})
		}
	}

	t.Run("succeeds on first attempt", func(t *testing.T) {
		fn := &flakyFn{failures: 0}
		var calls []retryCall
		err := retryWithBackoff(
			context.Background(),
			testPolicy,
			fn.run,
			collectRetry(&calls),
		)
		if err != nil {
			t.Errorf("retryWithBackoff() unexpected error: %v", err)
		}
		if fn.calls != 1 {
			t.Errorf("calls = %d, want 1", fn.calls)
		}
		if len(calls) != 0 {
			t.Errorf("onRetry calls = %d, want 0", len(calls))
		}
	})

	t.Run("succeeds after transient failures", func(t *testing.T) {
		fn := &flakyFn{failures: testPolicy.attempts - 1}
		var calls []retryCall
		err := retryWithBackoff(
			context.Background(),
			testPolicy,
			fn.run,
			collectRetry(&calls),
		)
		if err != nil {
			t.Errorf("retryWithBackoff() unexpected error: %v", err)
		}
		if fn.calls != testPolicy.attempts {
			t.Errorf("calls = %d, want %d", fn.calls, testPolicy.attempts)
		}
		if len(calls) != testPolicy.attempts-1 {
			t.Errorf("onRetry calls = %d, want %d", len(calls), testPolicy.attempts-1)
		}
	})

	t.Run("fails after all attempts and reports the last error", func(t *testing.T) {
		fn := &flakyFn{failures: testPolicy.attempts}
		var calls []retryCall
		err := retryWithBackoff(
			context.Background(),
			testPolicy,
			fn.run,
			collectRetry(&calls),
		)
		if !errors.Is(err, errTest) {
			t.Errorf("retryWithBackoff() error = %v, want %v", err, errTest)
		}
		if fn.calls != testPolicy.attempts {
			t.Errorf("calls = %d, want %d", fn.calls, testPolicy.attempts)
		}

		wantDelays := []time.Duration{
			testPolicy.baseDelay,
			2 * testPolicy.baseDelay,
		}
		if len(calls) != len(wantDelays) {
			t.Fatalf("onRetry calls = %d, want %d", len(calls), len(wantDelays))
		}
		for i, call := range calls {
			if call.delay != wantDelays[i] {
				t.Errorf("onRetry delay %d = %v, want %v", i, call.delay, wantDelays[i])
			}
			if call.err == nil {
				t.Errorf("onRetry error %d = nil, want non-nil", i)
			}
		}
	})

	t.Run("stops when context is canceled during backoff", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		policy := retryPolicy{attempts: 3, baseDelay: time.Hour}
		fn := &flakyFn{failures: policy.attempts}

		done := make(chan error, 1)
		go func() {
			done <- retryWithBackoff(ctx, policy, fn.run, func(error, time.Duration) {
				cancel()
			})
		}()

		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf(
					"retryWithBackoff() error = %v, want %v",
					err,
					context.Canceled,
				)
			}
		case <-time.After(time.Second):
			t.Fatal(
				"retryWithBackoff() did not return after cancellation during backoff",
			)
		}

		if fn.calls != 1 {
			t.Errorf("calls = %d, want 1", fn.calls)
		}
	})

	t.Run("does not retry or notify when fn cancels the context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		calls := 0
		fn := func(context.Context) error {
			calls++
			cancel()
			return errTest
		}
		var notifications []retryCall
		err := retryWithBackoff(
			ctx,
			testPolicy,
			fn,
			collectRetry(&notifications),
		)
		if !errors.Is(err, context.Canceled) {
			t.Errorf("retryWithBackoff() error = %v, want %v", err, context.Canceled)
		}
		if calls != 1 {
			t.Errorf("calls = %d, want 1", calls)
		}
		if len(notifications) != 0 {
			t.Errorf("onRetry calls = %d, want 0", len(notifications))
		}
	})

	t.Run("zero-value policy calls fn once", func(t *testing.T) {
		fn := &flakyFn{failures: 0}
		var calls []retryCall
		err := retryWithBackoff(
			context.Background(),
			retryPolicy{},
			fn.run,
			collectRetry(&calls),
		)
		if err != nil {
			t.Errorf("retryWithBackoff() unexpected error: %v", err)
		}
		if fn.calls != 1 {
			t.Errorf("calls = %d, want 1", fn.calls)
		}
	})

	t.Run("nil onRetry does not panic", func(t *testing.T) {
		policy := retryPolicy{attempts: 2, baseDelay: time.Millisecond}
		fn := &flakyFn{failures: policy.attempts}
		err := retryWithBackoff(context.Background(), policy, fn.run, nil)
		if !errors.Is(err, errTest) {
			t.Errorf("retryWithBackoff() error = %v, want %v", err, errTest)
		}
		if fn.calls != policy.attempts {
			t.Errorf("calls = %d, want %d", fn.calls, policy.attempts)
		}
	})
}
