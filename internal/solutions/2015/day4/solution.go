package day4

import (
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/hashutils"
)

func init() {
	registry.Register(2015, 4, solve)
}

func solve(input []byte) []registry.Part {
	password := strings.Trim(string(input), "\n")

	return []registry.Part{
		func() any { return solvePart1(string(password)) },
		func() any { return solvePart2(string(password)) },
	}
}

func mine(password string, numZeroes int) int {
	wantPrefix := strings.Builder{}
	for range numZeroes {
		wantPrefix.WriteRune('0')
	}
	wantPrefixStr := wantPrefix.String()

	i := 0
	for {
		hash := hashutils.MD5Hash(password + strconv.Itoa(i))
		if strings.HasPrefix(hash, wantPrefixStr) {
			return i
		}
		i++
	}
}

func solvePart1(password string) int {
	return mine(password, 5)
}

func solvePart2(password string) int {
	return mine(password, 6)
}
