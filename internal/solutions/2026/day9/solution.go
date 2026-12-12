package day9

import (
	"fmt"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
)

func init() {
	registry.Register(2026, 9, solve)
}

func solve(puzzle []byte) []registry.Part {
	input := string(puzzle)

	return []registry.Part{
		func() any { return solvePart1(input) },
		func() any { return solvePart2(input) },
	}
}

type Direction int

const (
	Left Direction = iota
	Right
	Down
	Up
)

var neighbors = map[Direction][]int{
	Left:  {-1, 0},
	Right: {1, 0},
	Up:    {0, -1},
	Down:  {0, 1},
}

var opposite = map[Direction]Direction{
	Left:  Right,
	Right: Left,
	Up:    Down,
	Down:  Up,
}

type Connection int

const (
	Unknown Connection = iota
	Must
	Cannot
)

var shapes = map[rune]map[Direction]bool{
	'|': {Up: true, Down: true},
	'-': {Left: true, Right: true},
	'F': {Right: true, Down: true},
	'7': {Left: true, Down: true},
	'L': {Up: true, Right: true},
	'J': {Up: true, Left: true},
}

var costs = map[rune]uint64{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

type Machine struct {
	mainboard [][]rune
	cost      uint64
	tiles     int
}

func NewMachine(mainboard string) *Machine {
	lines := strings.Split(strings.Trim(mainboard, "\n"), "\n")
	m := &Machine{mainboard: make([][]rune, len(lines))}
	for i, line := range lines {
		if line == "" {
			continue
		}
		m.mainboard[i] = make([]rune, len(line))
		for j, r := range line {
			m.mainboard[i][j] = r
			m.cost += m.traceCost(j, i)
			if r != '#' {
				m.tiles++
			}
		}
	}
	return m
}

func (m *Machine) Print() {
	for _, line := range m.mainboard {
		for _, col := range line {
			fmt.Print(string(col))
		}
		fmt.Println()
	}
}

func (m *Machine) get(x, y int) rune {
	if y < 0 || y >= len(m.mainboard) || x < 0 || x >= len(m.mainboard[0]) {
		return '#'
	}
	return m.mainboard[y][x]
}

func (m *Machine) traceCost(x, y int) uint64 {
	return uint64(1+y+x*1000) * costs[m.mainboard[y][x]]
}

func (m *Machine) traces(x, y int) map[Direction]Connection {
	result := make(map[Direction]Connection, len(neighbors))
	for direction, offset := range neighbors {
		neighbor := m.get(x+offset[0], y+offset[1])
		switch {
		case neighbor == '.':
			result[direction] = Unknown
		case shapes[neighbor][opposite[direction]]:
			result[direction] = Must
		default:
			result[direction] = Cannot
		}
	}
	return result
}

func (m *Machine) clone() *Machine {
	c := &Machine{mainboard: make([][]rune, len(m.mainboard)), cost: m.cost, tiles: m.tiles}
	for y, line := range m.mainboard {
		c.mainboard[y] = append([]rune(nil), line...)
	}
	return c
}

func (m *Machine) candidates(x, y int) []rune {
	traces := m.traces(x, y)
	result := []rune{}
	for shape, connects := range shapes {
		fits := true
		for direction, connection := range traces {
			if (connects[direction] && connection == Cannot) ||
				(!connects[direction] && connection == Must) {
				fits = false
				break
			}
		}
		if fits {
			result = append(result, shape)
		}
	}
	return result
}

func (m *Machine) loopLength(x, y int) (int, bool) {
	from := Direction(-1)
	cx, cy, length := x, y, 0
	for {
		for direction := range shapes[m.get(cx, cy)] {
			if direction != from {
				offset := neighbors[direction]
				cx, cy, from = cx+offset[0], cy+offset[1], opposite[direction]
				break
			}
		}
		length++
		if cx == x && cy == y {
			return length, true
		}
		if r := m.get(cx, cy); r == '.' || r == '#' {
			return 0, false
		}
	}
}

func (m *Machine) place(x, y int, shape rune) bool {
	m.mainboard[y][x] = shape
	m.cost += m.traceCost(x, y)
	length, closed := m.loopLength(x, y)
	return !closed || length == m.tiles
}

func (m *Machine) fixPass() (bool, bool) {
	changed := false
	for y := range len(m.mainboard) {
		for x := range len(m.mainboard[y]) {
			if m.get(x, y) != '.' {
				continue
			}

			candidates := m.candidates(x, y)
			if len(candidates) == 0 {
				return false, false
			}
			if len(candidates) > 1 {
				continue
			}

			if !m.place(x, y, candidates[0]) {
				return false, false
			}
			changed = true
		}
	}
	return changed, true
}

func (m *Machine) FixDamage() bool {
	for {
		changed, ok := m.fixPass()
		if !ok {
			return false
		}
		if !changed {
			return true
		}
	}
}

func (m *Machine) first(tile func(rune) bool) (int, int, bool) {
	for y, line := range m.mainboard {
		for x, r := range line {
			if tile(r) {
				return x, y, true
			}
		}
	}
	return 0, 0, false
}

func (m *Machine) Repair() bool {
	if !m.FixDamage() {
		return false
	}

	x, y, ok := m.first(func(r rune) bool { return r == '.' })
	if !ok {
		x, y, _ = m.first(func(r rune) bool { return r != '#' })
		length, closed := m.loopLength(x, y)
		return closed && length == m.tiles
	}

	for _, shape := range m.candidates(x, y) {
		next := m.clone()
		if next.place(x, y, shape) && next.Repair() {
			*m = *next
			return true
		}
	}
	return false
}

func solvePart1(puzzle string) any {
	m := NewMachine(puzzle)
	m.FixDamage()
	return m.cost
}

func solvePart2(puzzle string) any {
	m := NewMachine(puzzle)
	m.Repair()
	return m.cost
}
