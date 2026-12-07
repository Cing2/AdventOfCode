package day1

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func readCounts(filename string) ([][2]int, error) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer file.Close()

	counter := make(map[int]int)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		num, err := strconv.Atoi(line)
		if err != nil {
			fmt.Println("invalid num", err)
			return nil, err
		}
		counter[num]++
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("reading lines:", err)
		return nil, err
	}
	var counts [][2]int
	for line, c := range counter {
		counts = append(counts, [2]int{line, c})
	}
	slices.SortFunc(counts, func(a, b [2]int) int {
		return cmp.Compare(b[1], a[1])
	})
	return counts, nil
}

func Part1(filename string) {
	counts, err := readCounts(filename)
	if err != nil {
		return
	}
	fmt.Println(counts[:3])
	fmt.Println(counts[0][0] * counts[1][0] * counts[2][0])
}

func Part2(filename string) {
	counts, err := readCounts(filename)
	if err != nil {
		return
	}
	fmt.Println(counts[len(counts)-3:])
	fmt.Println(counts[len(counts)-1][0] * counts[len(counts)-2][0] * counts[len(counts)-3][0])
}
