package day5

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2025, 5, solve)
}

func solve(puzzle []byte) []registry.Part {
	ranges := make([]Range, 0)
	ids := make([]int, 0)
	for line := range strings.SplitSeq(strings.Trim(string(puzzle), "\n"), "\n") {
		if strings.Contains(line, "-") {
			r := strings.SplitN(line, "-", 2)
			ranges = append(ranges, Range{
				start: utils.ValOrPanic(strconv.Atoi(r[0])),
				end:   utils.ValOrPanic(strconv.Atoi(r[1])),
			})
			continue
		}
		if line != "" && line != "\n" {
			ids = append(ids, utils.ValOrPanic(strconv.Atoi(line)))
		}
	}

	return []registry.Part{
		func() any { return solvePart1(ranges, ids) },
		func() any { return solvePart2(ranges) },
	}
}

type Range struct {
	start int
	end   int
}

func (r *Range) Contains(value int) bool {
	return value >= r.start && value <= r.end
}

func (r *Range) Length() int {
	return r.end - r.start + 1
}

func (r *Range) LengthExclusive(others []Range) int {
	res := 0

	for _, other := range others {
		if other.end < r.start || other.start > r.end {
			continue
		}

		if other.start <= r.start && other.end >= r.start {
			if other.end >= r.end {
				return 0
			}
			r.start = other.end + 1
			continue
		}

		if other.start <= r.end && other.end >= r.end {
			if other.start <= r.start {
				return 0
			}
			r.end = other.start - 1
			continue
		}

		if other.start > r.start && other.end < r.end {
			res += other.start - r.start
			r.start = other.end + 1
		}
	}

	return r.Length()
}

func solvePart1(ranges []Range, ids []int) int {
	res := 0

	for _, id := range ids {
		for _, r := range ranges {
			if r.Contains(id) {
				res++
				break
			}
		}
	}

	return res
}

func solvePart2(ranges []Range) int {
	res := 0

	for i, r := range ranges {
		res += r.LengthExclusive(ranges[:i])
	}

	return res
}
