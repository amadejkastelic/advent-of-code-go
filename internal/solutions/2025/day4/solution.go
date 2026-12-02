package day4

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"strings"
)

func init() {
	registry.Register(2025, 4, solve)
}

func solve(puzzle []byte) []registry.Part {
	inp := inputTo2DRuneArr(string(puzzle))

	return []registry.Part{
		func() any { return solvePart1(inp) },
		func() any { return solvePart2(inp) },
	}
}

func inputTo2DRuneArr(inp string) [][]rune {
	res := make([][]rune, 0)

	for line := range strings.SplitSeq(strings.Trim(inp, "\n"), "\n") {
		res = append(res, []rune(line))
	}

	return res
}

const paperRoll = '@'

type Point struct {
	x int
	y int
}

var directions = []Point{
	{-1, -1},
	{0, -1},
	{1, -1},
	{-1, 0},
	{1, 0},
	{-1, 1},
	{0, 1},
	{1, 1},
}

func canAccessRoll(area [][]rune, x int, y int) bool {
	if area[y][x] != paperRoll {
		return false
	}

	cnt := 0
	for _, point := range directions {
		if x+point.x < 0 || x+point.x >= len(area[0]) {
			continue
		}
		if y+point.y < 0 || y+point.y >= len(area) {
			continue
		}

		if area[y+point.y][x+point.x] == paperRoll {
			cnt++
		}
	}

	return cnt < 4
}

func solvePart1(area [][]rune) any {
	res := 0

	for y, line := range area {
		for x := range line {
			if canAccessRoll(area, x, y) {
				res++
			}
		}
	}

	return res
}

func solvePart2(area [][]rune) any {
	res := 0

	oldRes := 0
	for {
		oldRes = res
		for y, line := range area {
			for x := range line {
				if canAccessRoll(area, x, y) {
					area[y][x] = '.'
					res++
				}
			}
		}
		if oldRes == res {
			break
		}
	}

	return res
}
