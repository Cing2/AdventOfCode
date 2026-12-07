package main

import (
	"bufio"
	"fmt"
	"os"
)

func readGrid() ([][]bool, error) {
	file, err := os.Open("day3/input.txt")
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
	// if err := scanner.Err(); err != nil {
	// 	fmt.Println("reading lines:", err)
	// 	return nil, err
	// }
	fmt.Println(trees[0])
	return trees, nil
}

func main() {
	trees, err := readGrid()
	if err != nil {
		return
	}
	nr_squares := 0
	for j := range len(trees) - 1 {
		for i := range len(trees[0]) - 1 {
			return
			// top left
			if !trees[j][i] {
				continue
			}
			// search on row
			for k := 0; k < len(trees[0])-i; k++ {
				if !trees[j][i+k] {
					continue
				}
				// search on column
				for m := 0; m < len(trees)-j; m++ {
					if !trees[j+m][i] {
						continue
					}
					if trees[j+m][i+k] {
						//found square
						nr_squares++
					}
				}
			}
		}
	}
	fmt.Println("Nr of squares:", nr_squares)

}
