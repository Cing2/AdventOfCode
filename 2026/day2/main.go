package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
)

func main() {
	program, err := os.ReadFile("day2/input.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(program[:1])
	pattern := "roygbv"

	day1(pattern, program)
	day2(pattern, program)
}
func pattern_dist(pattern string) map[[2]byte]int {
	dist_map := make(map[[2]byte]int)
	for i := range len(pattern) {
		for j := range len(pattern) {
			k := (i + j) % 6
			if j == 0 {
				dist_map[[2]byte{pattern[i], pattern[k]}] = 6
			} else {
				dist_map[[2]byte{pattern[i], pattern[k]}] = j
			}
		}
	}

	return dist_map
}

func day1(pattern string, program []byte) {
	dist_map := pattern_dist(pattern)

	distance := 0
	c_char := byte(pattern[0])
	for _, n_char := range program {
		distance += dist_map[[2]byte{c_char, n_char}]
		c_char = n_char
	}

	fmt.Println("total distance:", distance)
}

func day2(pattern string, program []byte) {
	// reorder program
	needed_order := make(map[byte]int)
	for i := range len(pattern) {
		needed_order[pattern[(len(pattern)-i)%6]] = i
	}

	slices.SortFunc(program, func(a, b byte) int {
		return cmp.Compare(needed_order[a], needed_order[b])
	})

	day1(pattern, program)

}
