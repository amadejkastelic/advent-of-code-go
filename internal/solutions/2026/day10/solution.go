package day10

import (
	"encoding/binary"
	"fmt"
	"math"
	"math/bits"
	"slices"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2026, 10, solve)
}

func solve(puzzle []byte) []registry.Part {
	regions := strings.Split(strings.Trim(string(puzzle), "\n"), "\n\n")

	return []registry.Part{
		func() any { return solvePart1(regions) },
		func() any { return solvePart2(regions) },
	}
}

var directions = []utils.Direction{
	utils.DirectionUp,
	utils.DirectionDown,
	utils.DirectionLeft,
	utils.DirectionRight,
}

type State string

func NewState(robots []utils.Point2D) State {
	sorted := slices.Clone(robots)
	slices.SortFunc(sorted, func(a, b utils.Point2D) int {
		if a.Y != b.Y {
			return a.Y - b.Y
		}
		return a.X - b.X
	})

	packed := make([]byte, 0, len(sorted)*4)
	for _, robot := range sorted {
		packed = binary.BigEndian.AppendUint16(packed, uint16(robot.X))
		packed = binary.BigEndian.AppendUint16(packed, uint16(robot.Y))
	}
	return State(packed)
}

func (s State) Robots() []utils.Point2D {
	robots := make([]utils.Point2D, len(s)/4)
	for i := range robots {
		robots[i] = utils.Point2D{
			X: int(binary.BigEndian.Uint16([]byte(s[i*4:]))),
			Y: int(binary.BigEndian.Uint16([]byte(s[i*4+2:]))),
		}
	}
	return robots
}

type Region struct {
	region   [][]rune
	robots   []*utils.Point2D
	shelters []*utils.Point2D
}

func NewRegion(r string) *Region {
	lines := strings.Split(r, "\n")
	region := &Region{
		region:   make([][]rune, len(lines)),
		robots:   make([]*utils.Point2D, 0),
		shelters: make([]*utils.Point2D, 0),
	}

	for i, line := range lines {
		region.region[i] = make([]rune, len(line))
		for j, c := range line {
			region.region[i][j] = c
			switch c {
			case '@':
				region.robots = append(region.robots, utils.NewPoint(j, i))
			case 'S':
				region.shelters = append(region.shelters, utils.NewPoint(j, i))
			}
		}
	}

	return region
}

func (r *Region) Print() {
	for _, line := range r.region {
		for _, col := range line {
			fmt.Print(string(col))
		}
		fmt.Println()
	}
}

func (r *Region) get(p utils.Point2D) rune {
	if p.Y < 0 || p.Y >= len(r.region) || p.X < 0 || p.X >= len(r.region[p.Y]) {
		return '#'
	}
	return r.region[p.Y][p.X]
}

func (r *Region) distances(starts ...utils.Point2D) map[utils.Point2D]int {
	dist := map[utils.Point2D]int{}
	for _, start := range starts {
		dist[start] = 0
	}
	q := slices.Clone(starts)
	for len(q) > 0 {
		curr := q[0]
		q = q[1:]
		for _, dir := range directions {
			next := *curr.Move(dir)
			if _, seen := dist[next]; seen || r.get(next) == '#' {
				continue
			}
			dist[next] = dist[curr] + 1
			q = append(q, next)
		}
	}
	return dist
}

func (r *Region) Split() []*Region {
	seen := map[utils.Point2D]bool{}
	parts := []*Region{}
	for _, robot := range r.robots {
		if seen[*robot] {
			continue
		}

		reachable := r.distances(*robot)
		for p := range reachable {
			seen[p] = true
		}

		part := &Region{region: r.region}
		for _, robot := range r.robots {
			if _, ok := reachable[*robot]; ok {
				part.robots = append(part.robots, robot)
			}
		}
		for _, shelter := range r.shelters {
			if _, ok := reachable[*shelter]; ok {
				part.shelters = append(part.shelters, shelter)
			}
		}
		parts = append(parts, part)
	}
	return parts
}

func (r *Region) moves(state State) []utils.Edge[State] {
	robots := state.Robots()
	edges := []utils.Edge[State]{}
	for i, robot := range robots {
		for _, dir := range directions {
			next := *robot.Move(dir)
			if r.get(next) == '#' || slices.Contains(robots, next) {
				continue
			}
			moved := slices.Clone(robots)
			moved[i] = next
			edges = append(edges, utils.Edge[State]{To: NewState(moved), Cost: 1})
		}
	}
	return edges
}

func (r *Region) broadcast(state State) []utils.Edge[State] {
	robots := state.Robots()
	edges := make([]utils.Edge[State], 0, len(directions))
	for _, dir := range directions {
		moved := slices.Clone(robots)
		for i, robot := range robots {
			if next := *robot.Move(dir); r.get(next) != '#' {
				moved[i] = next
			}
		}
		edges = append(edges, utils.Edge[State]{To: NewState(moved), Cost: 1})
	}
	return edges
}

func (r *Region) sheltered(state State) bool {
	for _, robot := range state.Robots() {
		if r.get(robot) != 'S' {
			return false
		}
	}
	return true
}

func (r *Region) MinInstructions() int {
	shelterDistances := make([]map[utils.Point2D]int, len(r.shelters))
	for i, shelter := range r.shelters {
		shelterDistances[i] = r.distances(*shelter)
	}

	estimate := func(state State) int {
		robots := state.Robots()
		best := make([]int, 1<<len(r.shelters))
		for mask := 1; mask < len(best); mask++ {
			best[mask] = math.MaxInt / 2
			robot := bits.OnesCount(uint(mask)) - 1
			if robot >= len(robots) {
				continue
			}
			for s := range r.shelters {
				if mask&(1<<s) == 0 {
					continue
				}
				d, ok := shelterDistances[s][robots[robot]]
				if !ok {
					continue
				}
				best[mask] = min(best[mask], best[mask&^(1<<s)]+d)
			}
		}

		result := math.MaxInt / 2
		for mask, cost := range best {
			if bits.OnesCount(uint(mask)) == len(robots) {
				result = min(result, cost)
			}
		}
		return result
	}

	return utils.AStar(NewState(points(r.robots)), r.moves, r.sheltered, estimate)
}

func (r *Region) MinBroadcasts() int {
	toShelter := r.distances(points(r.shelters)...)

	estimate := func(state State) int {
		furthest := 0
		for _, robot := range state.Robots() {
			furthest = max(furthest, toShelter[robot])
		}
		return furthest
	}

	return utils.AStar(NewState(points(r.robots)), r.broadcast, r.sheltered, estimate)
}

func points(ps []*utils.Point2D) []utils.Point2D {
	result := make([]utils.Point2D, len(ps))
	for i, p := range ps {
		result[i] = *p
	}
	return result
}

func solvePart1(regions []string) any {
	result := 1
	for _, r := range regions {
		instructions := 0
		for _, part := range NewRegion(r).Split() {
			instructions += part.MinInstructions()
		}
		result *= instructions
	}
	return result
}

func solvePart2(regions []string) any {
	result := 1
	for _, r := range regions {
		result *= NewRegion(r).MinBroadcasts()
	}
	return result
}
