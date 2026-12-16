package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

// errTest is the default error returned by mockUpdater on failure.
var errTest = errors.New("operation failed")

// retryCall records one onRetry notification.
type retryCall struct {
	err   error
	delay time.Duration
}

func TestRetryWithBackoff(t *testing.T) {
	testPolicy := retryPolicy{attempts: 3, baseDelay: time.Millisecond}

	// Distinct errors per attempt, used to verify that the last error is
	// returned and each onRetry notification carries its attempt's error.
	errFirst := errors.New("first failure")
	errSecond := errors.New("second failure")
	errLast := errors.New("last failure")

	// collectRetry returns an onRetry callback that records notifications.
	collectRetry := func(calls *[]retryCall) func(error, time.Duration) {
		return func(err error, delay time.Duration) {
			*calls = append(*calls, retryCall{err: err, delay: delay})
		}
	}

	tests := []struct {
		name           string
		failures       int
		errs           []error
		wantErr        error
		wantCalls      int
		wantDelays     []time.Duration
		wantNotifyErrs []error
	}{
		{
			name:      "succeeds on first attempt",
			failures:  0,
			wantCalls: 1,
		},
		{
			name:      "succeeds after transient failures",
			failures:  testPolicy.attempts - 1,
			wantCalls: testPolicy.attempts,
			wantDelays: []time.Duration{
				testPolicy.baseDelay,
				2 * testPolicy.baseDelay,
			},
			wantNotifyErrs: []error{errTest, errTest},
		},
		{
			name:      "fails after all attempts and reports the last error",
			failures:  testPolicy.attempts,
			errs:      []error{errFirst, errSecond, errLast},
			wantErr:   errLast,
			wantCalls: testPolicy.attempts,
			wantDelays: []time.Duration{
				testPolicy.baseDelay,
				2 * testPolicy.baseDelay,
			},
			wantNotifyErrs: []error{errFirst, errSecond},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mock := &mockUpdater{failures: tt.failures, errs: tt.errs}
			var calls []retryCall
			err := retryWithBackoff(
				context.Background(),
				testPolicy,
				mock.Update,
				collectRetry(&calls),
			)
			if tt.wantErr == nil {
				if err != nil {
					t.Errorf("retryWithBackoff() unexpected error: %v", err)
				}
			} else {
				if !errors.Is(err, tt.wantErr) {
					t.Errorf(
						"retryWithBackoff() error = %v, want %v",
						err,
						tt.wantErr,
					)
				}
				for _, notifyErr := range tt.wantNotifyErrs {
					if errors.Is(err, notifyErr) {
						t.Errorf(
							"retryWithBackoff() error = %v, want only "+
								"last error %v, not earlier %v",
							err,
							tt.wantErr,
							notifyErr,
						)
					}
				}
			}
			if mock.calls != tt.wantCalls {
				t.Errorf("calls = %d, want %d", mock.calls, tt.wantCalls)
			}
			if len(calls) != len(tt.wantDelays) ||
				len(calls) != len(tt.wantNotifyErrs) {
				t.Fatalf(
					"onRetry calls = %d, want %d",
					len(calls),
					len(tt.wantDelays),
				)
			}
			for i, call := range calls {
				if call.delay != tt.wantDelays[i] {
					t.Errorf(
						"onRetry delay %d = %v, want %v",
						i,
						call.delay,
						tt.wantDelays[i],
					)
				}
				if !errors.Is(call.err, tt.wantNotifyErrs[i]) {
					t.Errorf(
						"onRetry error %d = %v, want %v",
						i,
						call.err,
						tt.wantNotifyErrs[i],
					)
				}
			}
		})
	}

	t.Run("returns context error when already canceled", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		mock := &mockUpdater{failures: testPolicy.attempts}
		var calls []retryCall
		err := retryWithBackoff(ctx, testPolicy, mock.Update, collectRetry(&calls))
		if !errors.Is(err, context.Canceled) {
			t.Errorf("retryWithBackoff() error = %v, want %v", err, context.Canceled)
		}
		if mock.calls != 0 {
			t.Errorf("calls = %d, want 0", mock.calls)
		}
		if len(calls) != 0 {
			t.Errorf("onRetry calls = %d, want 0", len(calls))
		}
	})

	t.Run("stops when context is canceled during backoff", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()

		policy := retryPolicy{attempts: 3, baseDelay: time.Hour}
		mock := &mockUpdater{failures: policy.attempts}

		done := make(chan error, 1)
		go func() {
			done <- retryWithBackoff(ctx, policy, mock.Update, func(
				error,
				time.Duration,
			) {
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

		if mock.calls != 1 {
			t.Errorf("calls = %d, want 1", mock.calls)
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
}
