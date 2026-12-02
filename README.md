# 🎄 Advent of Code in Go 🎄

[![go report card](https://goreportcard.com/badge/github.com/amadejkastelic/advent-of-code-go "go report card")](https://goreportcard.com/report/github.com/amadejkastelic/advent-of-code-go)
[![CI status](https://github.com/amadejkastelic/advent-of-code-go/actions/workflows/build.yaml/badge.svg?branch=main "test status")](https://github.com/amadejkastelic/advent-of-code-go/actions)
[![MIT license](https://img.shields.io/badge/license-MIT-brightgreen.svg)](https://opensource.org/licenses/MIT)
[![Go.Dev reference](https://img.shields.io/badge/go.dev-reference-blue?logo=go&logoColor=white)](https://pkg.go.dev/github.com/amadejkastelic/advent-of-code-go?tab=doc)

## Running

To run for a certain year and day, use the following command:
```bash
› nix run .#default -- -year=2024 -day=1
```

Solutions that need cgo libraries (2025 day 10 uses `lp_solve`) sit behind the `lpsolve` build tag. The Nix build enables it; outside Nix, install `lp_solve` and add `-tags lpsolve` to `go run`.

Useful flags: `-part=1|2` runs a single part, `-simple` uses the example input and `-input=<path>` skips fetching.

## Adding a solution

```bash
› nix run .#default -- -init -year=2026 -day=3
```

This creates `internal/solutions/2026/day3/solution.go` from `templates/solution.go.tmpl`
and regenerates `internal/solutions/all/all.go`, so the solution is linked into the binary and registers itself.
Run `go generate ./cmd/advent-of-code` to refresh that list after adding or removing solution directories by hand.

## Development

```bash
› nix develop
```

## Build

```bash
› nix build
```

## Tests

To run all checks, including tests, use:
```bash
› nix flake check
```
