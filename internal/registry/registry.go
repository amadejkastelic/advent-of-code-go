package registry

import (
	"fmt"
	"sync"
)

type Part func() any

type Solution func(input []byte) []Part

type key struct{ year, day int }

var (
	mu        sync.RWMutex
	solutions = map[key]Solution{}
)

func Register(year, day int, s Solution) {
	mu.Lock()
	defer mu.Unlock()

	k := key{year, day}
	if _, ok := solutions[k]; ok {
		panic(fmt.Sprintf("registry: solution for %d day %d registered twice", year, day))
	}
	solutions[k] = s
}

func Get(year, day int) (Solution, bool) {
	mu.RLock()
	defer mu.RUnlock()

	s, ok := solutions[key{year, day}]
	return s, ok
}
