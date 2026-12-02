package codegen

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInit_ScaffoldsAndRegisters(t *testing.T) {
	t.Chdir(t.TempDir())
	require.NoError(t, os.MkdirAll(filepath.Dir(importsFile), os.ModePerm))
	require.NoError(t, os.MkdirAll(filepath.Join(solutionsDir, "2025", "day2"), os.ModePerm))
	require.NoError(t, os.WriteFile(filepath.Join(solutionsDir, "2025", "day2", "solution.go"), nil, 0o644))

	require.NoError(t, Init(2025, 10))

	solution, err := os.ReadFile(SolutionPath(2025, 10))
	require.NoError(t, err)
	assert.Contains(t, string(solution), "package day10")
	assert.Contains(t, string(solution), "registry.Register(2025, 10, solve)")

	imports, err := os.ReadFile(importsFile)
	require.NoError(t, err)
	day2 := `_ "` + modulePath + `/internal/solutions/2025/day2"`
	day10 := `_ "` + modulePath + `/internal/solutions/2025/day10"`
	assert.Contains(t, string(imports), day2)
	assert.Contains(t, string(imports), day10)

	assert.Error(t, Init(2025, 10), "must not overwrite an existing solution")
}
