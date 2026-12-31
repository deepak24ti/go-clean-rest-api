package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

var ErrNotFound = errors.New("not found")

func fetchItem(ctx context.Context, id int) (string, error) {
	select {
	case <-ctx.Done():
		return "", fmt.Errorf("fetch %d: %w", id, ctx.Err())
	case <-time.After(15 * time.Millisecond):
		if id == 3 {
			return "", fmt.Errorf("item %d: %w", id, ErrNotFound)
		}
		return fmt.Sprintf("ok-%d", id), nil
	}
}

func runWorkerPool(ctx context.Context, jobs []int, workers int) ([]string, []error) {
	ch := make(chan int, len(jobs))
	for _, j := range jobs {
		ch <- j
	}
	close(ch)

	var (
		mu   sync.Mutex
		out  []string
		errs []error
		wg   sync.WaitGroup
	)
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			for id := range ch {
				res, err := fetchItem(ctx, id)
				mu.Lock()
				if err != nil {
					errs = append(errs, err)
				} else {
					out = append(out, res)
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	return out, errs
}

func main() {
	ctx, cancel := context.WithTimeout(context.Background(), 150*time.Millisecond)
	defer cancel()

	out, errs := runWorkerPool(ctx, []int{1, 2, 3, 4, 5}, 3)
	fmt.Println("results:", len(out))
	for _, err := range errs {
		fmt.Println("err:", err, "isNotFound:", errors.Is(err, ErrNotFound))
	}
}
