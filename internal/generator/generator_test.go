package generator

import (
	"math/rand/v2"
	"testing"

	"github.com/driver2000/sugoku/internal/solver"
	"github.com/driver2000/sugoku/internal/sudoku"
)

func rngOf(a, b uint64) *rand.Rand { return rand.New(rand.NewPCG(a, b)) }

func generate(t *testing.T, rng *rand.Rand, d Difficulty) sudoku.Grid {
	t.Helper()
	g, err := Generate(rng, d)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestGenerateUnique(t *testing.T) {
	for _, d := range Difficulties {
		t.Run(string(d), func(t *testing.T) {
			g := generate(t, rngOf(1, 2), d)
			if n := solver.Count(g, 2); n != 1 {
				t.Fatalf("solutions = %d, want exactly 1", n)
			}
			if !g.Valid() {
				t.Error("generated puzzle has conflicts")
			}
			c, target := g.Clues(), Clues[d]
			if c < target || c > target+3 {
				t.Errorf("clues = %d, target %d", c, target)
			}
			if target < 20 || target > 35 {
				t.Errorf("target %d outside 20..35", target)
			}
		})
	}
}

func TestGenerateSeeds(t *testing.T) {
	a, b := generate(t, rngOf(1, 2), Medium), generate(t, rngOf(1, 2), Medium)
	if a != b {
		t.Error("same seed gave different puzzles")
	}
	if c := generate(t, rngOf(3, 4), Medium); c == a {
		t.Error("different seeds gave the same puzzle")
	}
}

func TestGenerateUnknownDifficulty(t *testing.T) {
	if _, err := Generate(rngOf(1, 2), "Insane"); err == nil {
		t.Error("unknown difficulty accepted")
	}
}
