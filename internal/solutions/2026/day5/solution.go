package day5

import (
	"strconv"
	"strings"

	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	"github.com/amadejkastelic/advent-of-code-go/internal/sliceutils"
	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

func init() {
	registry.Register(2026, 5, solve)
}

func solve(puzzle []byte) []registry.Part {
	input := strings.Trim(string(puzzle), "\n")

	buttons := strings.Split(input, " ")

	return []registry.Part{
		func() any { return solvePart1(buttons) },
		func() any { return solvePart2(buttons) },
	}
}

type Microwave struct {
	Value int
}

func (m *Microwave) Press(button string) {
	oldVal := m.Value

	if button[:2] == "[*" {
		m.Value *= utils.ValOrPanic(strconv.Atoi(string(button[2])))
	} else if button[:2] == "[/" {
		m.Value /= utils.ValOrPanic(strconv.Atoi(string(button[2])))
	} else if len(button) == 3 {
		if m.Value == 0 {
			m.Value = utils.ValOrPanic(strconv.Atoi(string(button[1])))
		} else {
			m.Value = utils.ValOrPanic(strconv.Atoi(strconv.Itoa(m.Value) + string(button[1])))
		}
	} else if button == "[oct]" {
		m.Value = utils.ValOrPanic(strconv.Atoi(strconv.FormatInt(int64(m.Value), 8)))
	} else if button == "[bksp]" {
		val := strconv.Itoa(m.Value)
		if len(val) == 1 {
			val = "0"
		} else {
			val = val[:len(val)-1]
		}
		m.Value = utils.ValOrPanic(strconv.Atoi(val))
	} else {
		val := strconv.Itoa(m.Value)
		val = strings.ReplaceAll(val, string(button[1]), string(button[4]))
		m.Value = utils.ValOrPanic(strconv.Atoi(val))
	}

	if m.Value > 9999 {
		m.Value = oldVal
	}
}

func solvePart1(buttons []string) int {
	combinations := sliceutils.SequencesUpTo(buttons, 3)
	seen := make(map[int]bool)
	for _, combination := range combinations {
		m := Microwave{0}
		for _, button := range combination {
			m.Press(button)
		}
		seen[m.Value] = true
	}

	result := 0
	for k := range seen {
		result += k
	}

	return result
}

func solvePart2(buttons []string) int {
	seen := make(map[int]bool)
	current := map[int]bool{0: true}
	for range 100 {
		next := make(map[int]bool)
		for value := range current {
			for _, button := range buttons {
				m := Microwave{Value: value}
				m.Press(button)
				next[m.Value] = true
				seen[m.Value] = true
			}
		}
		current = next
	}

	result := 0
	for value := range seen {
		result += value
	}
	return result
}
