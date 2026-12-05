package day5

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_2026_Day5_Part1(t *testing.T) {
	assert.Equal(t, 4268, solvePart1([]string{
		"[9]", "[*9]", "[/2]", "[1->9]", "[oct]", "[bksp]"}))
}

func Test_2026_Day5_Part2(t *testing.T) {
	assert.Equal(t, 35332647, solvePart2([]string{
		"[9]", "[*9]", "[/2]", "[1->9]", "[oct]", "[bksp]"}))
}
