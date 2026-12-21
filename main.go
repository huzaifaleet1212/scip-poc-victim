package main

import "fmt"

// Greet returns the greeting this program prints.
// OWNER-DOC F3-OWNER-91042b: written by the repository owner.
func Greet(name string) string {
	return "hello, " + name
}

func main() {
	fmt.Println(Greet("world"))
}
