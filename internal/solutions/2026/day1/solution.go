package main

import (
	"cmp"
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

var (
	inputPath = flag.String("input", "", "Path to input file")
	part      = flag.Int("part", 0, "Part of the puzzle to solve (1 or 2). If 0, solve both parts.")
)

func main() {
	flag.Parse()

	if *inputPath == "" {
		panic("Input file path is required")
	}

	puzzle, err := os.ReadFile(*inputPath)
	if err != nil {
		panic(err)
	}

	counts := countOccurrences(string(puzzle))

	if *part == 1 || *part == 0 {
		start := time.Now()
		fmt.Printf("Part 1: %v, took: %v\n", solvePart1(counts), time.Since(start))
	}
	if *part == 2 || *part == 0 {
		start := time.Now()
		fmt.Printf("Part 2: %v, took: %v\n", solvePart2(counts), time.Since(start))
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
