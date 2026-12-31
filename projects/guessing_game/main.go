package main

import (
	"bufio"
	"fmt"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
)

func main() {
	target := rand.IntN(100) + 1 // random num 1-100
	scanner := bufio.NewScanner(os.Stdin)
	attempts := 0

	fmt.Println("Guess a number between 1 and 100!")

	for {
		fmt.Print("Your guess: ")
		if !scanner.Scan() {
			if err := scanner.Err(); err != nil {
				fmt.Fprintln(os.Stderr, "error reading input:", err)
				os.Exit(1)
			}
			fmt.Println()
			return
		}
		input := strings.TrimSpace(scanner.Text())

		guess, err := strconv.Atoi(input)

		if err != nil {
			fmt.Println("Please enter a valid number.")
			continue
		}

		attempts++

		switch {
		case guess < target:
			fmt.Println("Too low!")
		case guess > target:
			fmt.Println("Too high!")
		default:
			fmt.Printf("Correct! you got it in %d attempts.\n", attempts)
			return
		}
	}
}
