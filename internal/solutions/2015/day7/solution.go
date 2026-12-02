package day7

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2015, 7, solve)
}

func solve(puzzle []byte) []registry.Part {
	instructions := make(map[string]string, 0)
	for _, instruction := range utils.SplitLines(string(puzzle)) {
		lr := strings.SplitN(instruction, " -> ", 2)
		instructions[lr[1]] = lr[0]
	}

	return []registry.Part{
		func() any { return solvePart1(instructions, "a") },
		func() any { return solvePart2(instructions) },
	}
}

var memo = map[string]uint16{}

func evaluate(instructions map[string]string, wire string) uint16 {
	if val, ok := memo[wire]; ok {
		return val
	}

	op := strings.Fields(strings.TrimSpace(instructions[wire]))
	if len(op) == 1 {
		if num, err := strconv.ParseUint(op[0], 10, 16); err == nil {
			memo[wire] = uint16(num)
		} else {
			memo[wire] = evaluate(instructions, op[0])
		}
		return memo[wire]
	}

	if len(op) == 2 && strings.HasPrefix(op[0], "NOT") {
		memo[wire] = ^evaluate(instructions, op[1])
		return memo[wire]
	}

	var l, r uint16
	if left, err := strconv.ParseUint(op[0], 10, 16); err == nil {
		l = uint16(left)
	} else {
		l = evaluate(instructions, op[0])
	}
	if right, err := strconv.ParseUint(op[2], 10, 16); err == nil {
		r = uint16(right)
	} else {
		r = evaluate(instructions, op[2])
	}

	switch op[1] {
	case "AND":
		memo[wire] = l & r
	case "OR":
		memo[wire] = l | r
	case "LSHIFT":
		memo[wire] = l << r
	case "RSHIFT":
		memo[wire] = l >> r
	}

	return memo[wire]
}

func solvePart1(instructions map[string]string, wire string) int {
	memo = make(map[string]uint16, 0)
	return int(evaluate(instructions, wire))
}

func solvePart2(instructions map[string]string) any {
	instructions["b"] = strconv.Itoa(solvePart1(instructions, "a"))
	return solvePart1(instructions, "a")
}
