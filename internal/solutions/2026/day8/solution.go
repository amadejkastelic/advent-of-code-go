package day8

import (
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2026, 8, solve)
}

func parseInput(puzzle string) (string, uint64, uint64) {
	lines := strings.Split(puzzle, "\n")
	seed := strings.SplitN(lines[0], ": ", 2)[1]
	start := utils.ValOrPanic(strconv.Atoi(strings.SplitN(lines[1], ": ", 2)[1]))
	size := utils.ValOrPanic(strconv.Atoi(strings.SplitN(lines[2], ": ", 2)[1]))
	return seed, uint64(start), uint64(size)
}

func solve(puzzle []byte) []registry.Part {
	seed, start, size := parseInput(string(puzzle))

	return []registry.Part{
		func() any { return solvePart1(seed, start, size) },
		func() any { return solvePart2(seed, start, size) },
	}
}

type Hasher struct {
	seed string
}

func NewHasher(seed string) *Hasher {
	return &Hasher{
		seed: seed,
	}
}

// Was used for part 1
//
//nolint:unused // kept for reference
func (h *Hasher) extend(n uint64) string {
	step := 1
	var tmpSeed strings.Builder
	tmpSeed.WriteString(h.seed)
	tmpSeed.WriteByte(h.seed[0])
	for uint64(tmpSeed.Len()) < n {
		hsh := []byte(tmpSeed.String()[step : step*2+1])
		slices.Reverse(hsh)
		tmpSeed.Write(hsh)
		step++
	}
	return tmpSeed.String()
}

func stepSize(k uint64) uint64 {
	a, b := k, k+3
	if a%2 == 0 {
		a /= 2
	} else {
		b /= 2
	}
	return a * b
}

func (h *Hasher) charAt(pos uint64) byte {
	seedSize := uint64(len(h.seed) + 1)
	for pos >= seedSize {
		offset := pos - seedSize
		step := uint64((math.Sqrt(8*float64(offset)+9)-3)/2) + 1
		for stepSize(step) <= offset {
			step++
		}
		for step > 1 && stepSize(step-1) > offset {
			step--
		}
		newSeedSize := seedSize + stepSize(step-1)
		offset = pos - newSeedSize
		pos = 2*step - offset
	}

	if pos == uint64(len(h.seed)) {
		return h.seed[0]
	}

	return h.seed[pos]
}

func (h *Hasher) Generate(start, size uint64) string {
	result := make([]byte, size)
	for i := range size {
		result[i] = h.charAt(start - 1 + i)
	}
	return string(result)
}

func solvePart1(seed string, start, size uint64) string {
	return NewHasher(seed).Generate(start, size)
}

func solvePart2(seed string, start, size uint64) string {
	return NewHasher(seed).Generate(start+100000000000000, size)
}
