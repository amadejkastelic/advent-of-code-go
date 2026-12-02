package codegen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestInit_ScaffoldsAndRegisters(t *testing.T) {
	t.Chdir(t.TempDir())
	noError(t, os.MkdirAll(filepath.Dir(importsFile), os.ModePerm))
	noError(t, os.MkdirAll(filepath.Join(solutionsDir, "2025", "day2"), os.ModePerm))
	noError(t, os.WriteFile(filepath.Join(solutionsDir, "2025", "day2", "solution.go"), nil, 0o644))

	noError(t, Init(2025, 10))

	solution, err := os.ReadFile(SolutionPath(2025, 10))
	noError(t, err)
	assert.Contains(t, string(solution), "package day10")
	assert.Contains(t, string(solution), "registry.Register(2025, 10, solve)")

	imports, err := os.ReadFile(importsFile)
	noError(t, err)
	day2 := `_ "` + modulePath + `/internal/solutions/2025/day2"`
	day10 := `_ "` + modulePath + `/internal/solutions/2025/day10"`
	assert.Contains(t, string(imports), day2)
	assert.Contains(t, string(imports), day10)

	assert.Error(t, Init(2025, 10), "must not overwrite an existing solution")
}

func noError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
