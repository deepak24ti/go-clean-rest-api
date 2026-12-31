package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestWorkerPoolRaceSafe(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	out, errs := runWorkerPool(ctx, []int{1, 2, 3, 4, 5, 6}, 3)
	if len(out) != 5 {
		t.Fatalf("got %d results, want 5", len(out))
	}
	if len(errs) != 1 || !errors.Is(errs[0], ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", errs)
	}
}
