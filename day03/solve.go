package day03

import (
	"image"
	"strings"
)

func Part1(input string) int {
	return countSquares(input, false)
}

func Part2(input string) int {
	return countSquares(input, true)
}

func countSquares(input string, allowRotation bool) int {
	var trees []image.Point
	hasTree := make(map[image.Point]bool)
	for y, row := range strings.Split(input, "\n") {
		for x, cell := range row {
			if cell == '#' {
				p := image.Pt(x, y)
				trees = append(trees, p)
				hasTree[p] = true
			}
		}
	}

	squares := 0
	for i, a := range trees {
		for _, b := range trees[i+1:] {
			edge := b.Sub(a)
			if !allowRotation && edge.Y != 0 {
				break
			}
			if edge.X <= 0 {
				continue
			}
			offset := image.Pt(-edge.Y, edge.X)
			if hasTree[a.Add(offset)] && hasTree[b.Add(offset)] {
				squares++
			}
		}
	}
	return squares
}
