package day1

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2024, 1, solve)
}

func solve(puzzle []byte) []registry.Part {
	return []registry.Part{
		func() any { return solvePart1(string(puzzle)) },
		func() any { return solvePart2(string(puzzle)) },
	}
}

func solvePart1(puzzle string) any {
	s1, s2 := []int{}, []int{}
	for line := range strings.SplitSeq(puzzle, "\n") {
		if line == "" {
			continue
		}

		nums := strings.Split(line, "   ")
		s1 = append(s1, utils.ValOrPanic(strconv.Atoi(nums[0])))
		s2 = append(s2, utils.ValOrPanic(strconv.Atoi(nums[1])))
	}

	slices.Sort(s1)
	slices.Sort(s2)

	result := 0
	for i, num := range s1 {
		result += int(math.Abs(float64(num - s2[i])))
	}

	return result
}

func solvePart2(puzzle string) any {
	s1, m2 := []int{}, map[int]int{}
	for line := range strings.SplitSeq(puzzle, "\n") {
		if line == "" {
			continue
		}

		nums := strings.Split(line, "   ")
		s1 = append(s1, utils.ValOrPanic(strconv.Atoi(nums[0])))
		m2[utils.ValOrPanic(strconv.Atoi(nums[1]))]++
	}

	result := 0
	for _, num := range s1 {
		result += num * m2[num]
	}

	return result
}
