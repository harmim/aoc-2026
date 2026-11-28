// Package aoc runs both parts of a daily puzzle against the same input.
package aoc

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Run reads the day's input from the project root. The test argument selects
// the example input. Each part receives the exact contents of the file.
func Run[A, B any](day string, part1 func(string) A, part2 func(string) B) {
	dir := "input"
	switch {
	case len(os.Args) == 1:
	case len(os.Args) == 2 && os.Args[1] == "test":
		dir = "input-test"
	default:
		fmt.Fprintf(os.Stderr, "Usage: go run ./day%s [test]\n", day)
		os.Exit(2)
	}

	data, err := os.ReadFile(filepath.Join(dir, day+".txt"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	input := string(data)
	printPart(1, part1, input)
	printPart(2, part2, input)
}

func printPart[T any](part int, solve func(string) T, input string) {
	start := time.Now()
	answer := solve(input)
	fmt.Printf("Part %d: %v (%s)\n", part, answer, time.Since(start))
}
