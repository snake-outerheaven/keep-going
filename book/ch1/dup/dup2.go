package main

import (
	"bufios"
	"fmt"
	"os"
)

func main() {
	counts := make(map[string]int)
	files := os.args[1:]

	if len(files) == 0 {
		countLines(os.Stdin, counts)
	} else {
		for _, arg := range files {
			f, err := os.Open(arg)
			if err != nil {
				fmt.Fprintf(os.Stderr, "dup2: %v\n", err)
				continue
			}
			countLines(f, counts)
			f.Close()
		}
	}
	// for line, n := range counts {... continue from here, page 11
}

