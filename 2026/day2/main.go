package main

import (
	"fmt"
	"os"
)

func main() {
	program, err := os.ReadFile("day2/input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	pattern := []rune("roygbv")
	dist_map := make(map[[2]rune]int)
	for i := range len(pattern) {
		for j := range len(pattern) {
			k := (i + j) % 6
			dist_map[[2]rune{pattern[i], pattern[k]}] = j
		}
	}
	fmt.Println(dist_map)

	c_char := 'a'
	distance := 0
	for n_char := range program {
		if c_char == n_char {
			distance += 6
		} else {
			distance += dist_map[[2]byte{c_char, n_char}]
		}
		c_char = n_char
	}

	fmt.Println("total distance:", distance)
}
