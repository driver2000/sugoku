package generator

import (
	"math/rand/v2"
	"testing"

	"github.com/driver2000/sugoku/internal/solver"
)

func rngOf(a, b uint64) *rand.Rand { return rand.New(rand.NewPCG(a, b)) }

func TestGenerateUnique(t *testing.T) {
	for _, d := range Difficulties {
		t.Run(d.String(), func(t *testing.T) {
			g := Generate(rngOf(1, 2), d)
			if n := solver.Count(g, 2); n != 1 {
				t.Fatalf("solutions = %d, want exactly 1", n)
			}
			if !g.Valid() {
				t.Error("generated puzzle has conflicts")
			}
			c := g.Clues()
			if c < d.Clues() || c > d.Clues()+3 {
				t.Errorf("clues = %d, target %d", c, d.Clues())
			}
			if d.Clues() < 20 || d.Clues() > 35 {
				t.Errorf("target %d outside 20..35", d.Clues())
			}
		})
	}
}

func TestGenerateSeeds(t *testing.T) {
	a, b := Generate(rngOf(1, 2), Medium), Generate(rngOf(1, 2), Medium)
	if a != b {
		t.Error("same seed gave different puzzles")
	}
	if c := Generate(rngOf(3, 4), Medium); c == a {
		t.Error("different seeds gave the same puzzle")
	}
}

func TestDifficultyString(t *testing.T) {
	want := []string{"Easy", "Medium", "Hard", "Expert"}
	for i, d := range Difficulties {
		if d.String() != want[i] {
			t.Errorf("%d: %s", i, d)
		}
	}
}
