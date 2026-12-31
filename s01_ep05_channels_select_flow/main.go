package main

import (
	"fmt"
	"time"
)

func main() {
	fast := make(chan string, 1)
	slow := make(chan string, 1)

	go func() {
		time.Sleep(25 * time.Millisecond)
		fast <- "fast result"
	}()
	go func() {
		time.Sleep(250 * time.Millisecond)
		slow <- "slow result"
	}()

	select {
	case msg := <-fast:
		fmt.Println("winner:", msg)
	case msg := <-slow:
		fmt.Println("winner:", msg)
	case <-time.After(100 * time.Millisecond):
		fmt.Println("timeout!")
	}
}
