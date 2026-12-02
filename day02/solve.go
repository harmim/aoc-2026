package day02

import "strings"

const colors = "roygbv"

func colorIndex(color rune) int {
	index := strings.IndexRune(colors, color)
	if index < 0 {
		panic("unknown waypoint color: " + string(color))
	}
	return index
}

func Part1(input string) int {
	current, distance := 0, 0
	for _, color := range strings.TrimSpace(input) {
		next := colorIndex(color)
		step := next - current
		if step <= 0 {
			step += len(colors)
		}
		distance += step
		current = next
	}
	return distance
}

func Part2(input string) int {
	program := strings.TrimSpace(input)
	var remaining [len(colors)]int
	for _, color := range program {
		remaining[colorIndex(color)]++
	}

	current, distance := 0, 0
	for range program {
		for step := len(colors); step > 0; step-- {
			next := (current + step) % len(colors)
			if remaining[next] > 0 {
				remaining[next]--
				current = next
				distance += step
				break
			}
		}
	}
	return distance
}
