package main

import (
	"fmt"
	"os"
)

func main() {
	var s, sep string // var declaration like this initializes vars with
	// zero or "".

	for i := 1; i < len(os.Args); i++ {
		s += sep + os.Args[i] // concatenation of strings!!!
		sep = " "             // recreation of spaces
	}

	fmt.Println(s) // final println (with \n) after constructing
}
