package day12

import (
	"fmt"
	"math"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2026, 12, solve)
}

func solve(puzzle []byte) []registry.Part {
	return []registry.Part{
		func() any { return solvePart1(NewWorkshop(string(puzzle))) },
	}
}

const (
	startRoom  = 'T'
	expansions = 8
	inf        = math.MaxInt / 4
)

type Port int

const (
	Up Port = iota
	Down
	Left
	Right
	LeftEdge
	RightEdge
	numPorts
)

var (
	doors = []Port{Up, Down, Left, Right}
	exits = []Port{Up, Down, Left, Right, RightEdge}
)

type Gadget [numPorts][numPorts]int

func NewGadget() *Gadget {
	g := &Gadget{}
	for from := range g {
		for to := range g[from] {
			g[from][to] = inf
		}
	}
	return g
}

type Room struct {
	template []string
	layout   []string
}

func (r *Room) Mundane() *Gadget {
	mid := len(r.layout) / 2
	positions := map[Port]utils.Point2D{
		Up:    {X: mid, Y: 0},
		Down:  {X: mid, Y: len(r.layout) - 1},
		Left:  {X: 0, Y: mid},
		Right: {X: len(r.layout) - 1, Y: mid},
	}

	g := NewGadget()
	for _, from := range doors {
		dist := r.distances(positions[from])
		for _, to := range doors {
			if d, ok := dist[positions[to]]; ok {
				g[from][to] = d
			}
		}
	}

	for _, door := range doors {
		g[LeftEdge][door] = g[Left][door]
		g[door][RightEdge] = g[door][Right]
	}
	g[LeftEdge][RightEdge] = g[Left][Right]

	return g
}

func (r *Room) open(p utils.Point2D) bool {
	return p.Y >= 0 &&
		p.Y < len(r.layout) &&
		p.X >= 0 && p.X < len(r.layout[p.Y]) &&
		r.layout[p.Y][p.X] == '.'
}

func (r *Room) distances(start utils.Point2D) map[utils.Point2D]int {
	dist := map[utils.Point2D]int{start: 0}
	q := []utils.Point2D{start}
	for len(q) > 0 {
		curr := q[0]
		q = q[1:]
		for _, door := range doors {
			next := *curr.Move(utils.Direction(door))
			if _, seen := dist[next]; seen || !r.open(next) {
				continue
			}
			dist[next] = dist[curr] + 1
			q = append(q, next)
		}
	}
	return dist
}

type Node struct {
	pos  utils.Point2D
	port Port
}

func (r *Room) Recursive(inner map[byte]*Gadget) *Gadget {
	size := len(r.template)
	mid := size / 2
	entrances := map[Port]Node{
		Up:    {pos: utils.Point2D{X: mid, Y: 0}, port: Up},
		Down:  {pos: utils.Point2D{X: mid, Y: size - 1}, port: Down},
		Left:  {pos: utils.Point2D{X: 0, Y: mid}, port: Left},
		Right: {pos: utils.Point2D{X: size - 1, Y: mid}, port: Right},
	}

	measure := func(g *Gadget, from Port, starts ...Node) {
		dist := r.shortestPaths(inner, starts...)
		for _, to := range doors {
			if d, ok := dist[entrances[to]]; ok {
				g[from][to] = d
			}
		}
		for y := range size {
			if d, ok := dist[Node{pos: utils.Point2D{X: size - 1, Y: y}, port: RightEdge}]; ok {
				g[from][RightEdge] = min(g[from][RightEdge], d)
			}
		}
	}

	g := NewGadget()
	for _, from := range doors {
		measure(g, from, entrances[from])
	}

	edge := make([]Node, size)
	for y := range size {
		edge[y] = Node{pos: utils.Point2D{X: 0, Y: y}, port: LeftEdge}
	}
	measure(g, LeftEdge, edge...)

	return g
}

func (r *Room) inside(p utils.Point2D) bool {
	return p.Y >= 0 && p.Y < len(r.template) && p.X >= 0 && p.X < len(r.template[p.Y])
}

func (r *Room) shortestPaths(inner map[byte]*Gadget, starts ...Node) map[Node]int {
	dist := map[Node]int{}
	pq := &utils.PriorityQueue[Node]{}
	for _, start := range starts {
		dist[start] = 0
		pq.Push(start, 0)
	}

	for pq.Len() > 0 {
		curr, cost := pq.Pop()
		if cost > dist[curr] {
			continue
		}

		edges := make([]utils.Edge[Node], 0, numPorts)
		room := inner[r.template[curr.pos.Y][curr.pos.X]]
		for _, to := range exits {
			if to != curr.port && room[curr.port][to] < inf {
				edges = append(
					edges,
					utils.Edge[Node]{
						To:   Node{pos: curr.pos, port: to},
						Cost: room[curr.port][to],
					})
			}
		}
		if curr.port < LeftEdge {
			if next := *curr.pos.Move(utils.Direction(curr.port)); r.inside(next) {
				edges = append(
					edges,
					utils.Edge[Node]{
						To:   Node{pos: next, port: curr.port ^ 1},
						Cost: 1,
					})
			}
		}

		for _, edge := range edges {
			next := cost + edge.Cost
			if known, ok := dist[edge.To]; ok && known <= next {
				continue
			}
			dist[edge.To] = next
			pq.Push(edge.To, next)
		}
	}

	return dist
}

type Workshop struct {
	rooms map[byte]*Room
}

func NewWorkshop(input string) *Workshop {
	sections := []string{}
	for section := range strings.SplitSeq(input, "\n\n") {
		if section = strings.Trim(section, "\n"); section != "" {
			sections = append(sections, section)
		}
	}

	w := &Workshop{rooms: map[byte]*Room{}}
	for i := 0; i+2 < len(sections); i += 3 {
		var name string
		utils.ValOrPanic(fmt.Sscanf(sections[i], "Room %q:", &name))
		w.rooms[name[0]] = &Room{
			template: utils.SplitLines(sections[i+1]),
			layout:   utils.SplitLines(sections[i+2]),
		}
	}
	return w
}

func (w *Workshop) MinSteps(start byte, expansions int) int {
	gadgets := make(map[byte]*Gadget, len(w.rooms))
	for name, room := range w.rooms {
		gadgets[name] = room.Mundane()
	}

	for range expansions + 1 {
		next := make(map[byte]*Gadget, len(w.rooms))
		for name, room := range w.rooms {
			next[name] = room.Recursive(gadgets)
		}
		gadgets = next
	}

	return gadgets[start][LeftEdge][RightEdge]
}

func solvePart1(w *Workshop) any {
	return w.MinSteps(startRoom, expansions)
}
