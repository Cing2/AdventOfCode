package day3

import (
	"bufio"
	"fmt"
	"os"
)

func readGrid(filename string) ([][]bool, error) {
	file, err := os.Open(filename)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}
	defer file.Close()

	var trees [][]bool
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		// fmt.Println(line)
		row := make([]bool, len(line))
		for i, char := range line {
			row[i] = char == '#'
		}
		// return nil, errors.New("help me1")
		trees = append(trees, row)
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("reading lines:", err)
		return nil, err
	}
	return trees, nil
}

func Part1(input string) {
	trees, err := readGrid(input)
	if err != nil {
		return
	}
	nr_squares := 0
	for j := range len(trees) - 1 {
		for i := range len(trees[0]) - 1 {
			// top left
			if !trees[j][i] {
				continue
			}
			// loop potential squares
			for k := 1; k < min(len(trees)-j, len(trees[0])-i); k++ {
				if trees[j][i+k] && trees[j+k][i] && trees[j+k][i+k] {
					//found square
					nr_squares++
				}
			}
		}
	}
	fmt.Println("Nr of squares:", nr_squares)

}

func hasTree(grid [][]bool, c, r int) bool {
	// check if x and y in range of grid and has a tree
	return (c < len(grid)) && (r < len(grid[0])) && grid[c][r]

}

func Part2(input string) {
	trees, err := readGrid(input)
	if err != nil {
		return
	}

	nr_squares := 0
	for j := range len(trees) - 1 {
		for i := range len(trees[0]) - 1 {
			// top left
			if !trees[j][i] {
				continue
			}
			// loop potential squares
			for k := 1; k < len(trees); k++ {
				// check for each possible rotation, split
				for m := 0; m < k; m++ {
					if hasTree(trees, j+m, i+k-m) &&
						hasTree(trees, j+k-m, i+m) &&
						hasTree(trees, j+k+m, i+k-m) {
						fmt.Printf("Tree at: (%d, %d), (%d, %d), (%d, %d), (%d, %d)", j, i, j+m, i+k-m, j+k-m, i+m, j+k+m, i+k-m)
						nr_squares++
					}
				}
			}
		}
	}
	fmt.Println("Nr of squares:", nr_squares)

}
