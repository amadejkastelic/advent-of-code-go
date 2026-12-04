package day4

import (
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
)

func init() {
	registry.Register(2026, 4, solve)
}

func solve(puzzle []byte) []registry.Part {
	input := strings.Split(strings.Trim(string(puzzle), "\n"), "\n")

	return []registry.Part{
		func() any { return solvePart1(input) },
		func() any { return solvePart2(input) },
	}
}

func minInstructions(barcode string) int {
	n := len(barcode)
	for period := 1; period <= n; period++ {
		pattern := make([]byte, period)
		valid := true
		for i := range n {
			color := barcode[i]
			if color == '?' {
				continue
			}
			pos := i % period
			if pattern[pos] != 0 && pattern[pos] != color {
				valid = false
				break
			}

			pattern[pos] = color
		}
		if valid {
			return period
		}
	}

	return n
}

func solvePart1(barcodes []string) int {
	total := 0
	for _, barcode := range barcodes {
		total += minInstructions(barcode)
	}
	return total
}

func solvePart2(barcodes []string) int {
	barcode := strings.Builder{}
	for _, line := range barcodes {
		barcode.WriteString(line)
	}
	return minInstructions(barcode.String())
}
