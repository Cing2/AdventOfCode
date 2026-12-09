package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"adventofcode/day1"
	"adventofcode/day2"
	"adventofcode/day3"
	"adventofcode/day4"
)

func main() {
	useSample := flag.Bool("test", false, "run every test*.txt sample input in the day's folder")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: go run . [--test] <day> [1|2]")
		flag.PrintDefaults()
	}
	flag.Parse()

	// flag stops at the first positional arg, so keep parsing to allow flags anywhere
	var args []string
	for rest := flag.Args(); len(rest) > 0; rest = flag.Args() {
		args = append(args, rest[0])
		flag.CommandLine.Parse(rest[1:])
	}

	if len(args) < 1 || len(args) > 2 {
		flag.Usage()
		os.Exit(2)
	}

	part := ""
	if len(args) == 2 {
		part = args[1]
		if part != "1" && part != "2" {
			fmt.Fprintln(os.Stderr, "part must be 1 or 2")
			os.Exit(2)
		}
	}

	filename := "input.txt"
	if *useSample {
		filename = "test*.txt"
	}

	if err := run(args[0], part, filename); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(day, part, filename string) error {
	var parts [2]func(string)
	switch day {
	case "1":
		parts = [2]func(string){day1.Part1, day1.Part2}
	case "2":
		parts = [2]func(string){day2.Part1, day2.Part2}
	case "3":
		parts = [2]func(string){day3.Part1, day3.Part2}
	case "4":
		parts = [2]func(string){day4.Part1, day4.Part2}
	default:
		return fmt.Errorf("day %s is not registered with this runner", day)
	}

	inputs, err := inputFiles(day, filename)
	if err != nil {
		return err
	}
	for _, input := range inputs {
		for i, solve := range parts {
			number := fmt.Sprint(i + 1)
			if part != "" && part != number {
				continue
			}
			if solve == nil {
				if part != "" {
					return fmt.Errorf("day %s part %s is not implemented", day, part)
				}
				continue
			}
			fmt.Printf("Running day %s part %s (%s)\n", day, number, filepath.Base(input))
			start := time.Now()
			solve(input)
			fmt.Println("Time:", time.Since(start))
		}
	}
	return nil
}

func inputFiles(day, filename string) ([]string, error) {
	pattern := filepath.Join("day"+day, filename)
	inputs, err := filepath.Glob(pattern)
	if err != nil {
		return nil, fmt.Errorf("find input files: %w", err)
	}
	if len(inputs) == 0 {
		return nil, fmt.Errorf("no input files match %s", pattern)
	}
	return inputs, nil
}
