# Advent of Code 2026

- Run `./prep-day.sh N` to create a day and update `days_gen.go`. Keep parsing and puzzle logic in `dayNN/`. Use the Go standard library and share helpers only when multiple days need them.
- Implement `Part1` and `Part2` in `solve.go` with the return types that suit the answers. Both receive the full input, including any trailing newline. Preserve significant whitespace when parsing maps or grids.
- Run commands from the repository root. Check the example with `go run . N test`, then the personal input with `go run . N`. Keep original regression cases alongside the solver in `solve_test.go`.
- Format touched Go files with `gofmt` and run `go test ./...`. Add a star to the README only when Advent of Code confirms the answer.
- Commit test fixtures in `input-test/`. Keep the session cookie and personal puzzle inputs local. Link to puzzle statements in documentation.
