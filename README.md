# [Advent of Code 2026](https://adventofcode.com/2026) 🎄

My Advent of Code solutions in Go. Each day has two solver functions in its own folder and uses the Go standard library.

## Prepare a day

From the repository root, pass a day from 1 to 12:

```sh
./prep-day.sh 1
```

This creates `day01/solve.go` and an empty `input-test/01.txt` for the example. It also registers the day with the shared runner in `days_gen.go`. The script preserves your edits to the solver and input files. Commit your test fixtures under `input-test/` alongside the corresponding solver.

Save your personal input as `input/01.txt`. To download it automatically after the puzzle unlocks, put the value of your Advent of Code `session` cookie in `.session` at the project root and rerun the script. Git ignores `.session` and the personal inputs under `input/`.

## Solve and run

Implement `Part1` and `Part2` in the day’s `solve.go`. Both receive the input as a string with whitespace preserved. Each can return its own answer type, such as `int` or `string`.

```sh
go run . 1 test   # Read input-test/01.txt
go run . 1        # Read input/01.txt
go test ./...     # Run Go tests across all days
```

The runner prints each answer and its elapsed time.

## Results

| Puzzle | Solution | Part 1 | Part 2 |
| --- | --- | :---: | :---: |
| [Day 1](https://adventofcode.com/2026/day/1) | [Go](day01/solve.go) | ⭐ | ⭐ |
| [Day 2](https://adventofcode.com/2026/day/2) | [Go](day02/solve.go) | ⭐ | ⭐ |
| [Day 3](https://adventofcode.com/2026/day/3) | [Go](day03/solve.go) | ⭐ | ⭐ |
