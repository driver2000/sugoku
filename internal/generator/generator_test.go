package generator

import (
	"math/rand/v2"
	"testing"

	"github.com/driver2000/sugoku/internal/solver"
	"github.com/driver2000/sugoku/internal/sudoku"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func rngOf(a, b uint64) *rand.Rand { return rand.New(rand.NewPCG(a, b)) }

func generate(t *testing.T, rng *rand.Rand, d Difficulty) sudoku.Grid {
	t.Helper()
	g, err := Generate(rng, d)
	require.NoError(t, err)
	return g
}

func TestGenerateUnique(t *testing.T) {
	for _, d := range Difficulties {
		t.Run(string(d), func(t *testing.T) {
			g := generate(t, rngOf(1, 2), d)
			require.Equal(t, 1, solver.Count(g, 2))
			assert.True(t, g.Valid())
			c, target := g.Clues(), Clues[d]
			assert.GreaterOrEqual(t, c, target)
			assert.LessOrEqual(t, c, target+3)
			assert.GreaterOrEqual(t, target, 20)
			assert.LessOrEqual(t, target, 35)
		})
	}
}

func TestGenerateSeeds(t *testing.T) {
	a, b := generate(t, rngOf(1, 2), Medium), generate(t, rngOf(1, 2), Medium)
	assert.Equal(t, a, b)
	assert.NotEqual(t, a, generate(t, rngOf(3, 4), Medium))
}

func TestGenerateUnknownDifficulty(t *testing.T) {
	_, err := Generate(rngOf(1, 2), "Insane")
	assert.Error(t, err)
}
