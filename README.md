# [Advent of Code 2026](https://adventofcode.com/2026) 🎄

My Advent of Code solutions in Go. Each day has two solver functions in its own folder and uses the Go standard library.

## Prepare a day

From the repository root, run:

```sh
./prep-day.sh 1
```

This creates `day01/main.go` for the runner, `day01/solve.go` for the puzzle logic, and an empty `input-test/01.txt` for the example. You can rerun the script after editing these files.

Save your personal input as `input/01.txt`. To download it automatically after the puzzle unlocks, put the value of your Advent of Code `session` cookie in `.session` at the project root and rerun the script. Git ignores the cookie and both input directories.

## Solve and run

Implement `part1` and `part2` in the day’s `solve.go`. Both receive the input as a string with whitespace preserved. Each can return its own answer type, such as `int` or `string`.

```sh
go run ./day01 test   # Read input-test/01.txt
go run ./day01        # Read input/01.txt
go test ./...         # Run Go tests across all days
```

The runner prints each answer and its elapsed time.

## Results

| Puzzle | Solution | Part 1 | Part 2 |
| --- | --- | :---: | :---: |
| [Day 1](https://adventofcode.com/2026/day/1) | [Go](day01/solve.go) | — | — |
