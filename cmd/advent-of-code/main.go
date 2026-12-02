package main

//go:generate go run . -generate

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/amadejkastelic/advent-of-code-go/internal/codegen"
	"github.com/amadejkastelic/advent-of-code-go/internal/registry"
	_ "github.com/amadejkastelic/advent-of-code-go/internal/solutions/all"
	"github.com/amadejkastelic/advent-of-code-go/internal/utils"
)

var (
	initPtr     = flag.Bool("init", false, "Initialize solution template")
	generatePtr = flag.Bool("generate", false, "Regenerate the list of imported solutions")
	yearPtr     = flag.Int("year", 2026, "Year of AoC puzzle")
	dayPtr      = flag.Int("day", 1, "Day of AoC puzzle")
	partPtr     = flag.Int("part", 0, "Part of the puzzle to solve (1 or 2). If 0, solve all parts.")
	simplePtr   = flag.Bool("simple", false, "Fetch simple input")
	inputPtr    = flag.String("input", "", "Path to input file. Fetched automatically if empty.")
)

func main() {
	flag.Parse()

	if *generatePtr {
		if err := codegen.GenerateImports(); err != nil {
			panic(err)
		}
		fmt.Println("Regenerated solution imports")
		return
	}

	if *initPtr {
		if err := codegen.Init(*yearPtr, *dayPtr); err != nil {
			panic(err)
		}
		fmt.Println("Initialized solution template: " + codegen.SolutionPath(*yearPtr, *dayPtr))
		return
	}

	solution, ok := registry.Get(*yearPtr, *dayPtr)
	if !ok {
		panic(fmt.Sprintf(
			"No solution registered for %d day %d (-init creates one, -generate refreshes imports, "+
				"-tags lpsolve enables lp_solve solutions)",
			*yearPtr, *dayPtr,
		))
	}

	inputPath := *inputPtr
	if inputPath == "" {
		var err error
		inputPath, err = utils.FetchInput(*yearPtr, *dayPtr, *simplePtr)
		if err != nil {
			panic(err)
		}
	}
	fmt.Println("Input path:", inputPath)

	puzzle, err := os.ReadFile(inputPath)
	if err != nil {
		panic(err)
	}

	parts := solution(puzzle)
	for i, run := range parts {
		n := i + 1
		if *partPtr != 0 && *partPtr != n {
			continue
		}

		start := time.Now()
		res := run()
		fmt.Printf("Part %d: %v, took: %v\n", n, res, time.Since(start))
	}
}
