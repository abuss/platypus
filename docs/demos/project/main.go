package main

import (
	"fmt"

	"foobar/bar"
	"foobar/foo"
)

func main() {
	f := foo.New("hello")
	fmt.Println(f.Greet("world"))
	fmt.Println(bar.Count(f.Words()))
}
