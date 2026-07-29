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
	target := rand.IntN(100) + 1        // random num 1-100
	reader := bufio.NewReader(os.Stdin) // create reader for stdin, very java-like
	attempts := 0

	fmt.Println("Guess a number between 1 and 100!")

	for {
		fmt.Print("Your guess: ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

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
