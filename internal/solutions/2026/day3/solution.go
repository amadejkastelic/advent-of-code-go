package day3

import "github.com/amadejkastelic/advent-of-code-go/internal/registry"

func init() {
	registry.Register(2026, 3, solve)
}

func solve(puzzle []byte) []registry.Part {
	input := string(puzzle)

	return []registry.Part{
		func() any { return solvePart1(input) },
		func() any { return solvePart2(input) },
	}
}

func solvePart1(puzzle string) any {
	_ = puzzle
	return 0
}

func solvePart2(puzzle string) any {
	_ = puzzle
	return 0
}
