package day6

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2015, 6, solve)
}

func solve(puzzle []byte) []registry.Part {
	instructions := strings.Split(strings.Trim(string(puzzle), "\n"), "\n")

	return []registry.Part{
		func() any { return solvePart1(instructions) },
		func() any { return solvePart2(instructions) },
	}
}

func solvePart1(instructions []string) int {
	status := make(map[utils.Point2D]bool)

	for _, instruction := range instructions {
		fields := strings.Fields(instruction)

		var action string
		var from, to []string

		switch fields[0] {
		case "turn":
			from = strings.SplitN(fields[2], ",", 2)
			to = strings.SplitN(fields[4], ",", 2)
			action = fields[1]
		case "toggle":
			from = strings.SplitN(fields[1], ",", 2)
			to = strings.SplitN(fields[3], ",", 2)
			action = fields[0]
		default:
			panic("what?")
		}

		x0 := utils.ValOrPanic(strconv.Atoi(from[0]))
		y0 := utils.ValOrPanic(strconv.Atoi(from[1]))
		x1 := utils.ValOrPanic(strconv.Atoi(to[0]))
		y1 := utils.ValOrPanic(strconv.Atoi(to[1]))

		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				switch action {
				case "on":
					status[utils.Point2D{X: x, Y: y}] = true
				case "off":
					status[utils.Point2D{X: x, Y: y}] = false
				case "toggle":
					status[utils.Point2D{X: x, Y: y}] = !status[utils.Point2D{X: x, Y: y}]
				}
			}
		}
	}

	res := 0
	for _, point := range status {
		if point {
			res++
		}
	}

	return res
}

func solvePart2(instructions []string) any {
	status := make(map[utils.Point2D]int)

	for _, instruction := range instructions {
		fields := strings.Fields(instruction)

		var action string
		var from, to []string

		switch fields[0] {
		case "turn":
			from = strings.SplitN(fields[2], ",", 2)
			to = strings.SplitN(fields[4], ",", 2)
			action = fields[1]
		case "toggle":
			from = strings.SplitN(fields[1], ",", 2)
			to = strings.SplitN(fields[3], ",", 2)
			action = fields[0]
		default:
			panic("what?")
		}

		x0 := utils.ValOrPanic(strconv.Atoi(from[0]))
		y0 := utils.ValOrPanic(strconv.Atoi(from[1]))
		x1 := utils.ValOrPanic(strconv.Atoi(to[0]))
		y1 := utils.ValOrPanic(strconv.Atoi(to[1]))

		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				switch action {
				case "on":
					status[utils.Point2D{X: x, Y: y}]++
				case "off":
					status[utils.Point2D{X: x, Y: y}] = max(0, status[utils.Point2D{X: x, Y: y}]-1)
				case "toggle":
					status[utils.Point2D{X: x, Y: y}] += 2
				}
			}
		}
	}

	res := 0
	for _, point := range status {
		res += point
	}

	return res
}
