package day3

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2015, 3, solve)
}

func solve(puzzle []byte) []registry.Part {
	return []registry.Part{
		func() any { return solvePart1(string(puzzle)) },
		func() any { return solvePart2(string(puzzle)) },
	}
}

var dirMap = map[rune]utils.Direction{
	'^': utils.DirectionUp,
	'v': utils.DirectionDown,
	'<': utils.DirectionLeft,
	'>': utils.DirectionRight,
}

func solvePart1(puzzle string) any {
	cur := utils.Point2D{X: 0, Y: 0}
	visited := map[utils.Point2D]bool{cur: true}

	for _, dir := range strings.Trim(puzzle, "\n") {
		cur = *cur.Move(dirMap[dir])
		visited[cur] = true
	}

	return len(visited)
}

func solvePart2(puzzle string) any {
	santa := utils.Point2D{X: 0, Y: 0}
	robot := utils.Point2D{X: 0, Y: 0}
	visited := map[utils.Point2D]bool{santa: true}

	for i, dir := range strings.Trim(puzzle, "\n") {
		if i%2 == 0 {
			santa = *santa.Move(dirMap[dir])
			visited[santa] = true
		} else {
			robot = *robot.Move(dirMap[dir])
			visited[robot] = true
		}
	}

	return len(visited)
}
