package main

import 

(
	"fmt"
	"slices"
)

func main() {

	vec := []int{9, 6, 4, 3 , 2, 10}

	fmt.Println(vec)

	slices.Sort(vec)

	fmt.Println(vec)

}
