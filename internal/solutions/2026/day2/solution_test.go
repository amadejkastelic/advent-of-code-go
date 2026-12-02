package day2

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func Test_2026_Day2_Part1(t *testing.T) {
	testCases := []struct {
		input    string
		expected int
	}{
		{
			input:    "obbvb",
			expected: 16,
		},
		{
			input:    "roygbv",
			expected: 11,
		},
		{
			input:    "vbgyor",
			expected: 30,
		},
		{
			input:    "vvvvvv",
			expected: 35,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			assert.Equal(t, tc.expected, solvePart1(tc.input))
		})
	}
}

func Test_2026_Day2_Part2(t *testing.T) {
	testCases := []struct {
		input    string
		expected int
	}{
		{
			input:    "rybryb",
			expected: 32,
		},
		{
			input:    "vrvbvg",
			expected: 33,
		},
		{
			input:    "groovyyoyo",
			expected: 55,
		},
		{
			input:    "roygbvroygbvroygbv",
			expected: 103,
		},
	}
	for _, tc := range testCases {
		t.Run(tc.input, func(t *testing.T) {
			assert.Equal(t, tc.expected, solvePart2(tc.input))
		})
	}
}
