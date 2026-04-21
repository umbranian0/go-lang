package retry

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDoRetriesUntilSuccess(t *testing.T) {
	attempts := 0

	err := Do(context.Background(), 3, time.Millisecond, func(ctx context.Context) error {
		attempts++
		if attempts < 3 {
			return errors.New("temporary failure")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}

func TestDoStopsOnPermanentError(t *testing.T) {
	attempts := 0
	rootErr := errors.New("validation failed")

	err := Do(context.Background(), 3, time.Millisecond, func(ctx context.Context) error {
		attempts++
		return Permanent(rootErr)
	})
	if !errors.Is(err, rootErr) {
		t.Fatalf("expected permanent root error, got %v", err)
	}

	if attempts != 1 {
		t.Fatalf("expected 1 attempt, got %d", attempts)
	}
}

func TestDoHonorsContextCancellation(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()

	err := Do(ctx, 3, 10*time.Millisecond, func(ctx context.Context) error {
		return errors.New("temporary failure")
	})
	if err == nil {
		t.Fatal("expected cancellation error")
	}
}
