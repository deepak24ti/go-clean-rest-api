package main

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestSafeCounter(t *testing.T) {
	const workers = 100
	var total atomic.Int64
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			total.Add(1)
		}()
	}
	wg.Wait()
	if got := total.Load(); got != workers {
		t.Fatalf("got %d, want %d", got, workers)
	}
}
