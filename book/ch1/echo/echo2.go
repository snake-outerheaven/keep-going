package main

import (
	"fmt"
	"os"
	"strconv"
)

func main() {
	s, sep := "", ""
	for i, arg := range os.Args[0:] {
		s += sep + arg + sep + "[" + strconv.Itoa(i) + "]"
		sep = " "
	}

	fmt.Println(s)
}
