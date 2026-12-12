package day11

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2026, 11, solve)
}

func solve(puzzle []byte) []registry.Part {
	prog := parse(string(puzzle))

	return []registry.Part{
		func() any { return solvePart1(prog) },
		func() any { return solvePart2(prog) },
	}
}

type Instr struct {
	Expr ast.Expr
	Cond ast.Expr
}

func parse(input string) []Instr {
	lines := utils.SplitLines(strings.TrimSpace(input))
	prog := make([]Instr, 0, len(lines))
	for _, line := range lines {
		prog = append(prog, parseLine(line))
	}
	return prog
}

func parseLine(line string) Instr {
	rhs, ok := strings.CutPrefix(strings.TrimSpace(line), "acc = ")
	if !ok {
		panic("bad line: " + line)
	}
	expr, cond, _ := strings.Cut(rhs, " if ")
	in := Instr{Expr: utils.ValOrPanic(parser.ParseExpr(expr))}
	if cond != "" {
		in.Cond = utils.ValOrPanic(parser.ParseExpr(cond))
	}
	return in
}

func run(prog []Instr, acc int) int {
	for _, in := range prog {
		if in.Cond == nil || eval(in.Cond, acc) != 0 {
			acc = eval(in.Expr, acc)
		}
	}
	return acc
}

func eval(e ast.Expr, acc int) int {
	switch n := e.(type) {
	case *ast.BasicLit:
		return utils.ValOrPanic(strconv.Atoi(n.Value))
	case *ast.Ident:
		if n.Name != "acc" {
			panic("unknown identifier: " + n.Name)
		}
		return acc
	case *ast.ParenExpr:
		return eval(n.X, acc)
	case *ast.UnaryExpr:
		switch n.Op {
		case token.SUB:
			return -eval(n.X, acc)
		case token.ADD:
			return eval(n.X, acc)
		}
	case *ast.BinaryExpr:
		x, y := eval(n.X, acc), eval(n.Y, acc)
		switch n.Op {
		case token.ADD:
			return x + y
		case token.SUB:
			return x - y
		case token.LSS:
			return b2i(x < y)
		case token.GTR:
			return b2i(x > y)
		}
	}
	panic(fmt.Sprintf("unsupported expression %T", e))
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

func solvePart1(prog []Instr) any {
	return run(prog, 2026)
}

const (
	negInf = math.MinInt
	posInf = math.MaxInt
)

type Range struct {
	start int
	end   int
	count int
}

func (r *Range) Contains(value int) bool {
	return value >= r.start && value <= r.end
}

type Transform struct {
	sign   int
	offset int
}

func NewTransform(e ast.Expr) *Transform {
	offset := eval(e, 0)
	sign := eval(e, 1) - offset
	if sign != 1 && sign != -1 {
		panic(fmt.Sprintf("unsupported slope: %d", sign))
	}
	return &Transform{sign: sign, offset: offset}
}

func (t *Transform) Apply(value int) int {
	switch {
	case value == negInf && t.sign == 1, value == posInf && t.sign == -1:
		return negInf
	case value == posInf && t.sign == 1, value == negInf && t.sign == -1:
		return posInf
	}
	return t.sign*value + t.offset
}

func (t *Transform) ApplyRange(r Range) Range {
	start, end := t.Apply(r.start), t.Apply(r.end)
	if start > end {
		start, end = end, start
	}
	return Range{start: start, end: end, count: r.count}
}

type Condition struct {
	op    token.Token
	value int
}

func NewCondition(e ast.Expr) *Condition {
	if e == nil {
		return &Condition{op: token.ILLEGAL}
	}
	b, ok := e.(*ast.BinaryExpr)
	if !ok || (b.Op != token.LSS && b.Op != token.GTR) {
		panic("unsupported condition")
	}
	if id, ok := b.X.(*ast.Ident); !ok || id.Name != "acc" {
		panic("unsupported condition")
	}
	return &Condition{op: b.Op, value: eval(b.Y, 0)}
}

func (c *Condition) Split(r Range) ([]Range, []Range) {
	part := func(start, end int) []Range {
		start, end = max(start, r.start), min(end, r.end)
		if start > end {
			return nil
		}
		return []Range{{start: start, end: end, count: r.count}}
	}
	switch c.op {
	case token.LSS:
		return part(negInf, c.value-1), part(c.value, posInf)
	case token.GTR:
		return part(c.value+1, posInf), part(negInf, c.value)
	}
	return []Range{r}, nil
}

type Counter struct {
	ranges []Range
}

func NewCounter() *Counter {
	return &Counter{ranges: []Range{{start: negInf, end: posInf, count: 1}}}
}

func (c *Counter) Step(in Instr) {
	transform := NewTransform(in.Expr)
	condition := NewCondition(in.Cond)

	next := make([]Range, 0, 2*len(c.ranges))
	for _, r := range c.ranges {
		matched, skipped := condition.Split(r)
		next = append(next, skipped...)
		for _, m := range matched {
			next = append(next, transform.ApplyRange(m))
		}
	}
	c.merge(next)
}

func (c *Counter) merge(ranges []Range) {
	deltas := make(map[int]int)
	for _, r := range ranges {
		deltas[r.start] += r.count
		if r.end != posInf {
			deltas[r.end+1] -= r.count
		}
	}
	starts := slices.Sorted(maps.Keys(deltas))

	c.ranges = make([]Range, 0, len(starts))
	count := 0
	for i, start := range starts {
		count += deltas[start]
		if count == 0 {
			continue
		}

		end := posInf
		if i+1 < len(starts) {
			end = starts[i+1] - 1
		}

		last := len(c.ranges) - 1
		if last >= 0 && c.ranges[last].count == count && c.ranges[last].end+1 == start {
			c.ranges[last].end = end
			continue
		}
		c.ranges = append(c.ranges, Range{start: start, end: end, count: count})
	}
}

func (c *Counter) Count(value int) int {
	for _, r := range c.ranges {
		if r.Contains(value) {
			return r.count
		}
	}
	return 0
}

func solvePart2(prog []Instr) any {
	counter := NewCounter()
	for _, in := range prog {
		counter.Step(in)
	}
	return counter.Count(2026)
}
