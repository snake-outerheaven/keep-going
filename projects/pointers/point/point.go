package main

import "fmt"

func bubble(v []int) {
	for i := 0; i < len(v)-1; i++ {
		for j := len(v) - 1; j > i; j-- {
			if v[j] < v[j-1] {
				troca(&v[j], &v[j-1])
			}
		}
	}
}

func troca(a, b *int) {
	tmp := *a
	*a = *b
	*b = tmp
}

func main() {
	v := []int{5, 2, 9, 1, 7, 3}
	fmt.Println("antes:", v)
	bubble(v)
	fmt.Println("depois:", v)
}
