package day4

import (
	"bufio"
	"fmt"
	"iter"
	"os"
	"slices"
	"strings"
)

func readInput(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return lines, nil
}

func Part1(input string) {
	barcodes, err := readInput(input)
	if err != nil {
		return
	}

	count := 0
	for _, line := range barcodes {
		comb := shortest_code(line)
		// fmt.Println(line, string(comb), len(comb))
		count += len(comb)
	}

	fmt.Println("Total:", count)
}

func check_print(barcode string, print []rune) bool {
	current := 0
	for _, c := range barcode {
		if c != '?' && c != print[current] {
			return false
		}
		current = (current + 1) % len(print)
	}
	return true
}

func combinations(chars []rune, length int) iter.Seq[[]rune] {
	if length < 0 {
		panic("negative length")
	}

	return func(yield func([]rune) bool) {
		current := make([]rune, length)

		var generate func(int) bool
		generate = func(position int) bool {
			if position == length {
				return yield(current)
			}

			for _, char := range chars {
				current[position] = char
				if !generate(position + 1) {
					return false
				}
			}
			return true
		}

		generate(0)
	}
}

func shortest_code(barcode string) []rune {
	// get unique chars in barcode
	var unique []rune
	for _, char := range barcode {
		if char == '?' || slices.Contains(unique, char) {
			continue
		}
		unique = append(unique, char)
	}
	if len(unique) == 0 {
		return []rune{'r'}
	}

	// loop over every possible code with chars unique and min length of unique
	for length := max(len(unique), 1); length <= len(barcode); length++ {
		for combination := range combinations(unique, length) {
			if check_print(barcode, combination) {
				return combination
			}
		}
	}

	return make([]rune, 0)
}

func Part2(filename string) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return
	}
	barcode := strings.Join(strings.Fields(string(data)), "")
	fmt.Println(barcode)
	
}
