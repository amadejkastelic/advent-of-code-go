package day12

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2025, 12, solve)
}

func solve(puzzle []byte) []registry.Part {
	presents := make([]int, 0)
	regions := make([]*Region, 0)
	for section := range strings.SplitSeq(strings.Trim(string(puzzle), "\n"), "\n\n") {
		if strings.Contains(section, "x") {
			for r := range strings.SplitSeq(strings.Trim(section, "\n"), "\n") {
				regions = append(regions, RegionFromString(r))
			}
			continue
		}

		present := 0
		for line := range strings.SplitSeq(strings.Trim(section, "\n"), "\n") {
			for _, char := range line {
				if char == '#' {
					present++
				}
			}
		}
		presents = append(presents, present)
	}

	return []registry.Part{
		func() any { return solvePart1(regions, presents) },
	}
}

type Region struct {
	x, y     int
	presents []int
}

func RegionFromString(s string) *Region {
	parts := strings.Fields(s)

	size := strings.Split(strings.Trim(parts[0], ":"), "x")

	region := Region{
		x:        utils.ValOrPanic(strconv.Atoi(size[0])),
		y:        utils.ValOrPanic(strconv.Atoi(size[1])),
		presents: make([]int, 0, len(parts)-1),
	}

	for _, present := range parts[1:] {
		region.presents = append(region.presents, utils.ValOrPanic(strconv.Atoi(present)))
	}

	return &region
}

func solvePart1(regions []*Region, presents []int) any {
	res := 0

	for _, region := range regions {
		cnt := 0
		for i, p := range region.presents {
			cnt += presents[i] * p
		}

		if region.x*region.y > cnt {
			res++
		}
	}

	return res
}
