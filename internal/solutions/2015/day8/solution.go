package day8

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2015, 8, solve)
}

func solve(puzzle []byte) []registry.Part {
	ss := utils.SplitLines(string(puzzle))

	return []registry.Part{
		func() any { return solvePart1(ss) },
		func() any { return solvePart2(ss) },
	}
}

func solvePart1(ss []string) int {
	res := 0

	for _, s := range ss {
		l := 0

		for i := 1; i < len(s)-1; i++ {
			if s[i] == '\\' {
				switch s[i+1] {
				case '"', '\\':
					i++
					l++
				case 'x':
					i += 3
					l++
				}
			} else {
				l++
			}
		}

		res += len(s) - l
	}

	return res
}

func solvePart2(ss []string) int {
	res := 0

	for _, s := range ss {
		escaped := strings.Builder{}

		for _, c := range s {
			var str string

			switch c {
			case '"':
				str = `\"`
			case '\\':
				str = `\\`
			default:
				str = string(c)
			}

			if _, err := escaped.WriteString(str); err != nil {
				panic(err)
			}
		}

		res += escaped.Len() + 2 - len(s)
	}

	return res
}
