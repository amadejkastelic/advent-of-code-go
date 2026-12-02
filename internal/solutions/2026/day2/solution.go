package day2

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"strings"
)

func init() {
	registry.Register(2026, 2, solve)
}

func solve(raw []byte) []registry.Part {
	puzzle := strings.TrimSpace(string(raw))

	return []registry.Part{
		func() any { return solvePart1(puzzle) },
		func() any { return solvePart2(puzzle) },
	}
}

const numWaypoints = 6

var waypoints = func() (w [256]int8) {
	for i, c := range "roygbv" {
		w[c] = int8(i)
	}
	return w
}()

func solvePart1(program string) int {
	pos := 0
	result := 0
	for i := range len(program) {
		next := int(waypoints[program[i]])
		result += (next-pos+numWaypoints-1)%numWaypoints + 1
		pos = next
	}

	return result
}

func solvePart2(puzzle string) int {
	minIndex := numWaypoints
	for i := range len(puzzle) {
		if idx := int(waypoints[puzzle[i]]); idx != 0 && idx < minIndex {
			minIndex = idx
		}
	}

	return numWaypoints*len(puzzle) - (numWaypoints - minIndex)
}
