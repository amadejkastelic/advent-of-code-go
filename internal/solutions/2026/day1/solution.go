package day1

import (
	"cmp"
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2026, 1, solve)
}

func solve(puzzle []byte) []registry.Part {
	counts := countOccurrences(string(puzzle))

	return []registry.Part{
		func() any { return solvePart1(counts) },
		func() any { return solvePart2(counts) },
	}
}

func countOccurrences(puzzle string) map[int]int {
	counts := make(map[int]int)
	for _, line := range utils.SplitLines(puzzle) {
		counts[utils.ValOrPanic(strconv.Atoi(strings.TrimSpace(line)))]++
	}
	return counts
}

func productOfTop3(counts map[int]int, cmpFunc func(a, b int) int) int {
	nums := slices.Collect(maps.Keys(counts))
	slices.SortFunc(nums, func(a, b int) int {
		return cmpFunc(counts[a], counts[b])
	})
	return nums[0] * nums[1] * nums[2]
}

func solvePart1(counts map[int]int) int {
	return productOfTop3(counts, func(a, b int) int { return cmp.Compare(b, a) })
}

func solvePart2(counts map[int]int) int {
	return productOfTop3(counts, cmp.Compare[int])
}
