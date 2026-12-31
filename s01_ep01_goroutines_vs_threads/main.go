package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	const count = 100_000
	var wg sync.WaitGroup
	wg.Add(count)

	start := time.Now()
	for i := 0; i < count; i++ {
		go func() {
			defer wg.Done()
			time.Sleep(50 * time.Millisecond)
		}()
	}
	wg.Wait()
	fmt.Printf("ran %d goroutines in %s\n", count, time.Since(start).Round(time.Millisecond))
}
