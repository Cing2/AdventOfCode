package day2

import (
	"cmp"
	"fmt"
	"os"
	"slices"
)

const pattern = "roygbv"

func readProgram(filename string) ([]byte, error) {
	program, err := os.ReadFile(filename)
	if err != nil {
		fmt.Println(err)
	}
	return program, err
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

func distance(program []byte) int {
	dist_map := pattern_dist(pattern)

	distance := 0
	c_char := byte(pattern[0])
	for _, n_char := range program {
		distance += dist_map[[2]byte{c_char, n_char}]
		c_char = n_char
	}
	return distance
}

func Part1(filename string) {
	program, err := readProgram(filename)
	if err != nil {
		return
	}
	fmt.Println("total distance:", distance(program))
}

func Part2(filename string) {
	program, err := readProgram(filename)
	if err != nil {
		return
	}
	// reorder program
	needed_order := make(map[byte]int)
	for i := range len(pattern) {
		needed_order[pattern[(len(pattern)-i)%6]] = i
	}

	slices.SortFunc(program, func(a, b byte) int {
		return cmp.Compare(needed_order[a], needed_order[b])
	})

	fmt.Println("total distance:", distance(program))
}
