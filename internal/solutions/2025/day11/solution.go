package day11

import (
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/graph"
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
)

func GraphFromString(input string) *graph.Graph {
	g := graph.NewGraph()

	for line := range strings.SplitSeq(strings.Trim(input, "\n"), "\n") {
		parts := strings.Fields(line)
		for _, part := range parts[1:] {
			g.AddEdge(parts[0][:len(parts[0])-1], part)
		}
	}

	return g
}

func init() {
	registry.Register(2025, 11, solve)
}

func solve(puzzle []byte) []registry.Part {
	g := GraphFromString(string(puzzle))

	return []registry.Part{
		func() any {
			startNode, ok := g.GetNode("you")
			if !ok {
				return nil
			}
			return solvePart1(startNode, "out")
		},
		func() any {
			startNode, ok := g.GetNode("svr")
			if !ok {
				return nil
			}
			return solvePart2(startNode, "out")
		},
	}
}

func solvePart1(start *graph.Node, target string) int {
	res := 0
	start.TraverseFunc(func(n *graph.Node) {
		if n.ID == target {
			res++
		}
	})
	return res
}

type State struct {
	nodeID string
	hasDac bool
	hasFft bool
}

func solvePart2(start *graph.Node, target string) any {
	return dfs(start, target, false, false, make(map[string]bool), make(map[State]int))
}

func dfs(
	node *graph.Node,
	target string,
	hasDac, hasFft bool,
	visited map[string]bool,
	cache map[State]int,
) int {
	if node.ID == "dac" {
		hasDac = true
	}
	if node.ID == "fft" {
		hasFft = true
	}

	state := State{node.ID, hasDac, hasFft}

	if count, found := cache[state]; found {
		return count
	}

	if node.ID == target {
		if hasDac && hasFft {
			return 1
		}
		return 0
	}

	visited[node.ID] = true

	count := 0
	for _, neighbor := range node.Adjacent {
		if !visited[neighbor.ID] {
			count += dfs(neighbor, target, hasDac, hasFft, visited, cache)
		}
	}

	delete(visited, node.ID)

	cache[state] = count
	return count
}
