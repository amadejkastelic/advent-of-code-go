package day5

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"regexp"
	"strings"
)

func init() {
	registry.Register(2015, 5, solve)
}

func solve(puzzle []byte) []registry.Part {
	ss := strings.Split(strings.Trim(string(puzzle), "\n"), "\n")

	return []registry.Part{
		func() any { return solvePart1(ss) },
		func() any { return solvePart2(ss) },
	}
}

var (
	vowelsRe = regexp.MustCompile(`[aeiou].*[aeiou].*[aeiou]`)
	doubleRe = regexp.MustCompile(
		`aa|bb|cc|dd|ee|ff|gg|hh|ii|jj|kk|ll|mm|nn|oo|pp|qq|rr|ss|tt|uu|vv|ww|xx|yy|zz`,
	)
	forbiddenRe = regexp.MustCompile(`ab|cd|pq|xy`)
)

func IsNice(s string) bool {
	return len(s) >= 2 &&
		vowelsRe.MatchString(s) &&
		doubleRe.MatchString(s) &&
		!forbiddenRe.MatchString(s)
}

func solvePart1(ss []string) int {
	res := 0

	for _, s := range ss {
		if IsNice(s) {
			res++
		}
	}

	return res
}

func hasXYX(s string) bool {
	for i := 0; i < len(s)-2; i++ {
		if s[i] == s[i+2] {
			return true
		}
	}
	return false
}

func hasPairTwice(s string) bool {
	for i := 0; i < len(s)-1; i++ {
		pair := s[i : i+2]
		if strings.Contains(s[i+2:], pair) {
			return true
		}
	}
	return false
}

func IsNiceV2(s string) bool {
	return len(s) >= 3 && hasPairTwice(s) && hasXYX(s)
}

func solvePart2(ss []string) int {
	res := 0

	for _, s := range ss {
		if IsNiceV2(s) {
			res++
		}
	}

	return res
}
