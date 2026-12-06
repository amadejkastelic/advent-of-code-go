package day6

import (
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
)

func init() {
	registry.Register(2026, 6, solve)
}

func solve(puzzle []byte) []registry.Part {
	input := string(puzzle)

	return []registry.Part{
		func() any { return solvePart1(input) },
		func() any { return solvePart2(input) },
	}
}

func parseGraph(puzzle string) map[string][]string {
	g := make(map[string][]string)
	for line := range strings.SplitSeq(strings.TrimSpace(puzzle), "\n") {
		if line == "" {
			continue
		}

		parts := strings.SplitN(line, "-", 2)
		from := parts[0]
		for to := range strings.SplitSeq(parts[1], ",") {
			g[from] = append(g[from], to)
			g[to] = append(g[to], from)
		}
	}

	return g
}

func bfs(g map[string][]string, start string) map[string]int {
	distances := map[string]int{
		start: 0,
	}
	queue := []string{start}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for _, neighbor := range g[current] {
			if _, visited := distances[neighbor]; visited {
				continue
			}

			distances[neighbor] = distances[current] + 1
			queue = append(queue, neighbor)
		}
	}
	return distances
}

func findCorners(g map[string][]string) []string {
	var corners []string
	for node, neighbors := range g {
		if len(neighbors) == 2 {
			corners = append(corners, node)
		}
	}
	return corners
}

func solvePart1(puzzle string) any {
	g := parseGraph(puzzle)
	corners := findCorners(g)
	distances := make([]map[string]int, 0, 4)
	for _, corner := range corners {
		distances = append(distances, bfs(g, corner))
	}

	var center string
	minMaxDistance := int(^uint(0) >> 1)

	for node := range g {
		maxDistance := 0
		for _, d := range distances {
			if d[node] > maxDistance {
				maxDistance = d[node]
			}
		}
		if maxDistance < minMaxDistance {
			minMaxDistance = maxDistance
			center = node
		}
	}

	return center
}

func solvePart2(puzzle string) any {
	_ = puzzle
	return 0
}
