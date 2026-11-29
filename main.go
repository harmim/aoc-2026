package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 || (len(os.Args) == 3 && os.Args[2] != "test") {
		fmt.Fprintln(os.Stderr, "Usage: go run . DAY [test]")
		os.Exit(2)
	}
	day, err := strconv.Atoi(os.Args[1])
	if err != nil || day < 1 || day > 12 {
		fmt.Fprintln(os.Stderr, "DAY must be a number from 1 to 12.")
		os.Exit(2)
	}

	dayID := fmt.Sprintf("%02d", day)
	solve, ok := days[dayID]
	if !ok {
		fmt.Fprintf(os.Stderr, "Day %s is not prepared. Run ./prep-day.sh %d.\n", dayID, day)
		os.Exit(1)
	}

	dir := "input"
	if len(os.Args) == 3 {
		dir = "input-test"
	}
	data, err := os.ReadFile(filepath.Join(dir, dayID+".txt"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	solve(string(data))
}

func solver[A, B any](part1 func(string) A, part2 func(string) B) func(string) {
	return func(input string) {
		printPart(1, part1, input)
		printPart(2, part2, input)
	}
}

func printPart[T any](part int, solve func(string) T, input string) {
	start := time.Now()
	answer := solve(input)
	fmt.Printf("Part %d: %v (%s)\n", part, answer, time.Since(start))
}
