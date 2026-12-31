package main

import "fmt"

type MyErr struct{ Msg string }

func (e *MyErr) Error() string { return e.Msg }

func badCheck(fail bool) error {
	var e *MyErr // typed nil!
	if fail {
		e = &MyErr{Msg: "boom"}
	}
	return e // wraps (*MyErr, nil) != nil!
}

func goodCheck(fail bool) error {
	if fail {
		return &MyErr{Msg: "boom"}
	}
	return nil // untyped (nil, nil) == nil!
}

func main() {
	fmt.Println("bad  err != nil:", badCheck(false) != nil)  // true!!
	fmt.Println("good err != nil:", goodCheck(false) != nil) // false
}
