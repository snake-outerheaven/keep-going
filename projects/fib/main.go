package main

import (
	"fmt"
	"os"
	"strconv"
)

func fib(n int) (int, error) {
	if n < 0 {
		return 0, fmt.Errorf("n must be non-negative")
	}
	if n <= 1 {
		return n, nil
	}

	a, b := 0, 1
	maxInt := int(^uint(0) >> 1)
	for i := 2; i <= n; i++ {
		if a > maxInt-b {
			return 0, fmt.Errorf("fib(%d) exceeds the int range", n)
		}
		a, b = b, a+b
	}

	return b, nil
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: fib <non-negative integer>")
		os.Exit(1)
	}

	n, err := strconv.Atoi(os.Args[1])

	if err != nil {
		fmt.Fprintln(os.Stderr, "error: argument must be an integer")
		os.Exit(1)
	}

	result, err := fib(n)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	fmt.Printf("fib(%d) = %d\n", n, result)
}
