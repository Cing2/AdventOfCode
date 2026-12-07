package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"adventofcode/day1"
	"adventofcode/day2"
	"adventofcode/day3"
)

func main() {
	useSample := flag.Bool("test", false, "use sample input")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: go run . [--test] <day> [1|2]")
		flag.PrintDefaults()
	}
	flag.Parse()

	if flag.NArg() < 1 || flag.NArg() > 2 {
		flag.Usage()
		os.Exit(2)
	}

	part := ""
	if flag.NArg() == 2 {
		part = flag.Arg(1)
		if part != "1" && part != "2" {
			fmt.Fprintln(os.Stderr, "part must be 1 or 2")
			os.Exit(2)
		}
	}

	filename := "input.txt"
	if *useSample {
		filename = "test.txt"
	}

	if err := run(flag.Arg(0), part, filename); err != nil {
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
		parts[0] = day3.Part1
	default:
		return fmt.Errorf("day %s is not registered with this runner", day)
	}

	input := filepath.Join("day"+day, filename)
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
		solve(input)
	}
	return nil
}
