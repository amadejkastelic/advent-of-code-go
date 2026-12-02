package main

import (
	"flag"
	"fmt"
	"os"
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

	puzzle := strings.TrimSpace(string(utils.ValOrPanic(os.ReadFile(*inputPath))))

	if *part == 1 || *part == 0 {
		start := time.Now()
		fmt.Printf("Part 1: %v, took: %v\n", solvePart1(puzzle), time.Since(start))
	}
	if *part == 2 || *part == 0 {
		start := time.Now()
		fmt.Printf("Part 2: %v, took: %v\n", solvePart2(puzzle), time.Since(start))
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
