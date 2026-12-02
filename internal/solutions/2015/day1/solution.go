package day1

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"strings"
)

func init() {
	registry.Register(2015, 1, solve)
}

func solve(puzzle []byte) []registry.Part {
	return []registry.Part{
		func() any { return solvePart1(string(puzzle)) },
		func() any { return solvePart2(string(puzzle)) },
	}
}

func solvePart1(puzzle string) any {
	res := 0

	for line := range strings.SplitSeq(strings.Trim(puzzle, "\n"), "\n") {
		for _, c := range line {
			if c == '(' {
				res++
			} else {
				res--
			}
		}
	}

	return res
}

func solvePart2(puzzle string) any {
	pos := 0

	for line := range strings.SplitSeq(strings.Trim(puzzle, "\n"), "\n") {
		for i, c := range line {
			if c == '(' {
				pos++
			} else {
				pos--
			}

			if pos == -1 {
				return i + 1
			}
		}
	}

	return 0
}
