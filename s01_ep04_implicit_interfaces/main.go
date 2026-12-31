package main

import (
	"fmt"
	"io"
	"strings"
)

func readAllText(r io.Reader) (string, error) {
	b, err := io.ReadAll(r)
	return string(b), err
}

func main() {
	// *strings.Reader satisfies io.Reader implicitly!
	out, err := readAllText(strings.NewReader("hello go interfaces"))
	if err != nil {
		panic(err)
	}
	fmt.Println(out)
}
