package day3

import (
	"sort"

	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"github.com/amadejkastelic/advent-of-code-go/internal/sliceutils"
	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2026, 3, solve)
}

func solve(puzzle []byte) []registry.Part {
	input := sliceutils.Map(utils.SplitLines(string(puzzle)), func(l string) []rune {
		return []rune(l)
	})

	return []registry.Part{
		func() any { return solvePart1(input) },
		func() any { return solvePart2(input) },
	}
}

func solvePart1(m [][]rune) int {
	trees := 0
	seen := make(map[utils.Point2D]bool)

	x, y := len(m[0]), len(m)
	for i, line := range m {
		for j, p := range line {
			point := utils.Point2D{X: j, Y: i}
			if !seen[point] && p == '#' {
				// Right
				for k := j + 1; k < x; k++ {
					if line[k] == '#' {
						// Down
						idxY := i + k - j
						if idxY < y && m[idxY][j] == '#' && m[idxY][k] == '#' {
							trees++
						}
					}
				}
				seen[point] = true
			}
		}
	}
	return trees
}

func solvePart2(m [][]rune) int {
	trees := 0
	seen := make(map[[4]utils.Point2D]bool)

	y := len(m)
	x := len(m[0])
	for i, line := range m {
		for j, p := range line {
			if p != '#' {
				continue
			}

			a := utils.Point2D{X: j, Y: i}
			for k, row := range m {
				for l, q := range row {
					if q != '#' || (i == k && j == l) {
						continue
					}

					b := utils.Point2D{X: l, Y: k}

					dx := b.X - a.X
					dy := b.Y - a.Y

					c := utils.Point2D{
						X: b.X - dy,
						Y: b.Y + dx,
					}

					d := utils.Point2D{
						X: a.X - dy,
						Y: a.Y + dx,
					}

					if c.X < 0 || c.X >= x || c.Y < 0 || c.Y >= y ||
						d.X < 0 || d.X >= x || d.Y < 0 || d.Y >= y {
						continue
					}

					if m[c.Y][c.X] != '#' || m[d.Y][d.X] != '#' {
						continue
					}

					vertices := [4]utils.Point2D{a, b, c, d}
					sort.Slice(vertices[:], func(i, j int) bool {
						if vertices[i].Y == vertices[j].Y {
							return vertices[i].X < vertices[j].X
						}
						return vertices[i].Y < vertices[j].Y
					})

					if !seen[vertices] {
						seen[vertices] = true
						trees++
					}
				}
			}
		}
	}

	return trees
}
