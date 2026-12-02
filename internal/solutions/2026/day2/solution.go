package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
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

	if *part == 1 || *part == 0 {
		start := time.Now()
		fmt.Printf("Part 1: %v, took: %v\n", solvePart1(string(puzzle)), time.Since(start))
	}
	if *part == 2 || *part == 0 {
		start := time.Now()
		fmt.Printf("Part 2: %v, took: %v\n", solvePart2(string(puzzle)), time.Since(start))
	}
}

var waypoints = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

const waypointOrder = "roygbv"

func solvePart1(program string) any {
	pos := 0
	result := 0
	for _, p := range strings.Trim(program, "\n") {
		next := waypoints[string(p)]
		if next < pos {
			result += len(waypoints) - pos + next
		} else if next > pos {
			result += next - pos
		} else {
			result += len(waypoints)
		}
		pos = next
	}

	return result
}

func solvePart2(puzzle string) any {
	program := make(map[rune]int, len(waypoints))
	for _, p := range strings.TrimSpace(puzzle) {
		program[p]++
	}

	pos := 0
	result := 0
	for range len(strings.TrimSpace(puzzle)) {
		furthest := -1
		maxDistance := -1
		for next, color := range waypointOrder {
			if program[color] == 0 {
				continue
			}
			distance := (next - pos + len(waypoints)) % len(waypoints)
			if distance == 0 {
				distance = len(waypoints)
			}
			if distance > maxDistance {
				maxDistance = distance
				furthest = next
			}
		}

		result += maxDistance
		program[rune(waypointOrder[furthest])]--
		pos = furthest
	}

	return result
}
