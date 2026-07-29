package main

import (
	"fmt"
	"os"
	"strconv"
)

func fib(n int) int {
	if n <= 1 {
		return n
	}

	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}

	return b
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("use: put a number at the end of the string typed when executing the binary or go run main.go")
	}

	n, err := strconv.Atoi(os.Args[1])

	if err != nil {
		fmt.Println("error: arg should be a integer!")
		os.Exit(1)
	}

	if n < 0 {
		fmt.Println("error: n should be positive!")
		os.Exit(1)
	}

	fmt.Printf("fib(%d) = %d\n", n, fib(n))
}
