package main

import "fmt"

type User struct {
	Name  string
	Admin bool
}

func promoteByValue(u User) {
	u.Admin = true // mutates a copy only!
}

func promoteByPtr(u *User) {
	u.Admin = true // mutates caller's User
}

func main() {
	user := User{Name: "Asha", Admin: false}
	promoteByValue(user)
	fmt.Println("after value:", user.Admin) // false

	promoteByPtr(&user)
	fmt.Println("after ptr:  ", user.Admin) // true
}
