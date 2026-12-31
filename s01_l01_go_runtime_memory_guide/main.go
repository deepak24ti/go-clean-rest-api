package main

import "fmt"

type Config struct {
	Host string
	Port int
}

// Stays on stack (never escapes)
func sumLocal(a, b int) int {
	total := a + b
	return total
}

// Escapes to heap (pointer returned past function lifetime)
func newConfig(host string, port int) *Config {
	cfg := Config{Host: host, Port: port}
	return &cfg
}

func main() {
	fmt.Println("sum:", sumLocal(20, 22))
	c := newConfig("0.0.0.0", 8080)
	fmt.Println("cfg:", c.Host, c.Port)

	// Slice growth + aliasing check
	nums := make([]int, 0, 2)
	for i := 1; i <= 5; i++ {
		nums = append(nums, i*10)
		fmt.Printf("len=%d cap=%d vals=%v\n", len(nums), cap(nums), nums)
	}
}
