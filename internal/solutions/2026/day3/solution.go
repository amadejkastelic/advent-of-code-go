package day3

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2026, 3, solve)
}

func solve(puzzle []byte) []registry.Part {
	lines := utils.SplitLines(string(puzzle))
	m := make([][]byte, len(lines))
	for i, l := range lines {
		m[i] = []byte(l)
	}

	return []registry.Part{
		func() any { return solvePart1(m) },
		func() any { return solvePart2(m) },
	}
}

func solvePart1(m [][]byte) int {
	trees := 0
	h := len(m)
	for i, line := range m {
		for j, p := range line {
			if p != '#' {
				continue
			}
			for k := j + 1; k < len(line) && i+k-j < h; k++ {
				if line[k] == '#' && m[i+k-j][j] == '#' && m[i+k-j][k] == '#' {
					trees++
				}
			}
		}
	}
	return trees
}

func solvePart2(m [][]byte) int {
	h := len(m)

	var pts []utils.Point2D
	for y, row := range m {
		for x, c := range row {
			if c == '#' {
				pts = append(pts, utils.Point2D{X: x, Y: y})
			}
		}
	}

	trees := 0
	for i, a := range pts {
		for _, b := range pts[i+1:] {
			dx, dy := b.X-a.X, b.Y-a.Y
			if dx <= 0 {
				continue
			}
			if a.X < dy || b.Y+dx >= h {
				continue
			}
			if m[b.Y+dx][b.X-dy] == '#' && m[a.Y+dx][a.X-dy] == '#' {
				trees++
			}
		}
	}
	return trees
}
