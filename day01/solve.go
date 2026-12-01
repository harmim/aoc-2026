package day01

import (
	"cmp"
	"maps"
	"slices"
	"strconv"
	"strings"
)

func Part1(input string) int {
	ids := idsByFrequency(input)
	return ids[0] * ids[1] * ids[2]
}

func Part2(input string) int {
	ids := idsByFrequency(input)
	n := len(ids)
	return ids[n-3] * ids[n-2] * ids[n-1]
}

func idsByFrequency(input string) []int {
	counts := make(map[int]int)
	for _, field := range strings.Fields(input) {
		id, err := strconv.Atoi(field)
		if err != nil {
			panic(err)
		}
		counts[id]++
	}

	ids := slices.Collect(maps.Keys(counts))
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b))
	})
	return ids
}
