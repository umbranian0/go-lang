package workerpool

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRunProcessesAllJobs(t *testing.T) {
	jobs := []Job{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}, {ID: 5}}

	results, err := Run(context.Background(), 3, jobs, func(ctx context.Context, job Job) error {
		return nil
	})
	if err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	if len(results) != len(jobs) {
		t.Fatalf("expected %d results, got %d", len(jobs), len(results))
	}
}

func TestRunHonorsContextCancellation(t *testing.T) {
	jobs := []Job{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}, {ID: 5}}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()

	results, err := Run(ctx, 2, jobs, func(ctx context.Context, job Job) error {
		time.Sleep(10 * time.Millisecond)
		return nil
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline exceeded, got %v", err)
	}

	if len(results) >= len(jobs) {
		t.Fatalf("expected cancellation before all jobs completed, got %d results", len(results))
	}
}
