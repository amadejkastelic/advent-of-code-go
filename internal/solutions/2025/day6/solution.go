package day6

import (
	"fmt"
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/sliceutils"
	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2025, 6, solve)
}

func solve(puzzle []byte) []registry.Part {
	return []registry.Part{
		func() any { return solvePart1(string(puzzle)) },
		func() any { return solvePart2(string(puzzle)) },
	}
}

type Sheet struct {
	numbers []int
	op      string
	result  int64
}

func NewSheet(op string) *Sheet {
	return &Sheet{op: op}
}

func (s *Sheet) AddNumber(num int) {
	s.numbers = append(s.numbers, num)
	switch s.op {
	case "*":
		if s.result == 0 {
			s.result = int64(num)
		} else {
			s.result *= int64(num)
		}
	case "+":
		s.result += int64(num)
	}
}

func (s *Sheet) Result() int64 {
	if s.result != 0 {
		return s.result
	}

	initial := 0
	if s.op == "*" {
		initial = 1
	}
	return int64(sliceutils.Reduce(s.numbers, func(a, b int) int {
		if s.op == "*" {
			return a * b
		}
		return a + b
	}, initial))
}

func (s *Sheet) String() string {
	return fmt.Sprintf("Numbers: %v, Op: %s", s.numbers, s.op)
}

func sum(sheets []*Sheet) int64 {
	res := int64(0)
	for _, sheet := range sheets {
		res += sheet.Result()
	}
	return res
}

func solvePart1(puzzle string) any {
	sheets := make([]*Sheet, 0)

	lines := strings.Split(strings.Trim(puzzle, "\n"), "\n")

	for op := range strings.FieldsSeq(lines[len(lines)-1]) {
		sheets = append(sheets, NewSheet(op))
	}

	for i := len(lines) - 2; i >= 0; i-- {
		for j, num := range strings.Fields(lines[i]) {
			sheets[j].AddNumber(utils.ValOrPanic(strconv.Atoi(num)))
		}
	}

	return sum(sheets)
}

func solvePart2(puzzle string) any {
	sheets := make([]*Sheet, 0)

	lines := strings.Split(strings.Trim(puzzle, "\n"), "\n")

	for op := range strings.FieldsSeq(lines[len(lines)-1]) {
		sheets = append(sheets, NewSheet(op))
	}

	for i := 0; i < len(lines)-1; i++ {
		j := -1
		k := 0
		for l, ch := range lines[i] {
			if l < len(lines[len(lines)-1]) && lines[len(lines)-1][l] != ' ' {
				j++
				k = 0
			}

			if ch != ' ' && len(sheets[j].numbers) <= k {
				sheets[j].numbers = append(sheets[j].numbers, int(ch-'0'))
			} else if ch != ' ' {
				sheets[j].numbers[k] = sheets[j].numbers[k]*10 + int(ch-'0')
			} else if i == 0 && sliceutils.All(sheets[j].numbers, func(n int) bool {
				return n == 0
			}) {
				sheets[j].numbers = append(sheets[j].numbers, 0)
			}
			k++
		}
	}

	return sum(sheets)
}
