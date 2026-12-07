package day7

import (
	"math"
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2026, 7, solve)
}

func solve(puzzle []byte) []registry.Part {
	locations := make(map[string][]string, len(puzzle)-1)
	for line := range strings.SplitSeq(string(puzzle), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, " ", 2)
		locations[parts[0]] = append(locations[parts[0]], parts[1])
	}

	return []registry.Part{
		func() any { return solvePart1(locations) },
		func() any { return solvePart2(locations) },
	}
}

func pointFromString(s string) *utils.Point2D {
	xy := strings.Split(s, ",")
	return &utils.Point2D{
		X: utils.ValOrPanic(strconv.Atoi(xy[0])),
		Y: utils.ValOrPanic(strconv.Atoi(xy[1])),
	}
}

func resolve(location string, locations map[string][]string) *utils.Point2D {
	curr := locations[location]
	parts := strings.Fields(curr[0])
	if parts[1] == "at" {
		return pointFromString(parts[2])
	} else if parts[2] == "from" {
		move := pointFromString(parts[1])
		from := resolve(parts[3], locations)
		return &utils.Point2D{
			X: from.X + move.X,
			Y: from.Y + move.Y,
		}
	}

	start := resolve(parts[2], locations)
	end := resolve(parts[4], locations)
	return &utils.Point2D{
		X: (start.X + end.X) / 2,
		Y: (start.Y + end.Y) / 2,
	}
}

func solvePart1(locations map[string][]string) *utils.Point2D {
	return resolve("SHOVEL", locations)
}

type Equation struct {
	Coefs map[string]float64
	X, Y  float64
}

func (e *Equation) Subtract(other *Equation, k float64) {
	for name, c := range other.Coefs {
		e.Coefs[name] -= k * c
		if math.Abs(e.Coefs[name]) < 1e-9 {
			delete(e.Coefs, name)
		}
	}
	e.X -= k * other.X
	e.Y -= k * other.Y
}

func parseEquations(locations map[string][]string) []*Equation {
	var equations []*Equation
	for name, paths := range locations {
		for _, path := range paths {
			parts := strings.Fields(path)
			eq := &Equation{Coefs: map[string]float64{name: 1}}
			if parts[1] == "at" {
				point := pointFromString(parts[2])
				eq.X, eq.Y = float64(point.X), float64(point.Y)
			} else if parts[2] == "from" {
				move := pointFromString(parts[1])
				eq.Coefs[parts[3]]--
				eq.X, eq.Y = float64(move.X), float64(move.Y)
			} else {
				eq.Coefs[name] = 2
				eq.Coefs[parts[2]]--
				eq.Coefs[parts[4]]--
			}
			equations = append(equations, eq)
		}
	}
	return equations
}

func solveEquations(equations []*Equation) map[string]*Equation {
	solved := make(map[string]*Equation)
	for _, eq := range equations {
		for name, c := range eq.Coefs {
			if other, ok := solved[name]; ok {
				eq.Subtract(other, c)
			}
		}
		if len(eq.Coefs) == 0 {
			continue
		}

		var pivot string
		for name := range eq.Coefs {
			pivot = name
			break
		}
		k := eq.Coefs[pivot]
		for name := range eq.Coefs {
			eq.Coefs[name] /= k
		}
		eq.X /= k
		eq.Y /= k

		for _, other := range solved {
			if c, ok := other.Coefs[pivot]; ok {
				other.Subtract(eq, c)
			}
		}
		solved[pivot] = eq
	}
	return solved
}

func solvePart2(locations map[string][]string) *utils.Point2D {
	x := solveEquations(parseEquations(locations))["X"]
	return &utils.Point2D{X: int(math.Round(x.X)), Y: int(math.Round(x.Y))}
}
