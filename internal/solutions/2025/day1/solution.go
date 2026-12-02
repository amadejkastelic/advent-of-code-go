package day1

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"math"
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/mathutils"
)

func init() {
	registry.Register(2025, 1, solve)
}

func solve(puzzle []byte) []registry.Part {
	return []registry.Part{
		func() any { return solvePart1(string(puzzle)) },
		func() any { return solvePart2(string(puzzle)) },
	}
}

type Dial struct {
	Direction int
	Max       int
	Min       int
}

func NewDial(start, max, min int) *Dial {
	return &Dial{
		Direction: start,
		Max:       max,
		Min:       min,
	}
}

func (d *Dial) Rotate(dir string, clicks int) int {
	if dir == "L" {
		start := d.Direction
		d.Direction -= clicks

		if d.Direction < d.Min {
			val := d.Direction
			d.Direction = mathutils.Mod(d.Direction, d.Max)

			res := int(math.Abs(float64(val / d.Max)))
			if start != 0 {
				return res + 1
			}
			return res
		}
	} else {
		d.Direction += clicks
		if d.Direction >= d.Max {
			res := d.Direction / d.Max
			d.Direction %= d.Max
			return res
		}
	}

	if d.Direction == 0 {
		return 1
	}

	return 0
}

func (d *Dial) IsAtZero() bool {
	return d.Direction == 0
}

func solvePart1(puzzle string) any {
	result := 0
	dial := NewDial(50, 100, 0)

	for instruction := range strings.SplitSeq(strings.Trim(puzzle, "\n"), "\n") {
		direction := string(instruction[0])

		clicks, err := strconv.Atoi(instruction[1:])
		if err != nil {
			panic(err)
		}

		dial.Rotate(direction, clicks)

		if dial.IsAtZero() {
			result++
		}
	}

	return result
}

func solvePart2(puzzle string) any {
	result := 0
	dial := NewDial(50, 100, 0)

	for instruction := range strings.SplitSeq(strings.Trim(puzzle, "\n"), "\n") {
		direction := string(instruction[0])

		clicks, err := strconv.Atoi(instruction[1:])
		if err != nil {
			panic(err)
		}

		result += dial.Rotate(direction, clicks)
	}

	return result
}
