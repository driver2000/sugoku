// Package generator creates random Sudoku puzzles with a unique solution.
package generator

import (
	"fmt"
	"math/rand/v2"

	"github.com/driver2000/sugoku/internal/solver"
	"github.com/driver2000/sugoku/internal/sudoku"
)

// Difficulty is the name of a level.
type Difficulty string

const (
	Easy   Difficulty = "Easy"
	Medium Difficulty = "Medium"
	Hard   Difficulty = "Hard"
	Expert Difficulty = "Expert"
)

// Difficulties lists every level, easiest first.
var Difficulties = []Difficulty{Easy, Medium, Hard, Expert}

// Clues is the target number of givens of each level.
var Clues = map[Difficulty]int{Easy: 35, Medium: 30, Hard: 26, Expert: 23}

// Generate returns a puzzle with exactly one solution. It starts from a
// random complete grid and blanks cells in random order, keeping a blank only
// while the solution stays unique, until the target clue count is reached.
// When no more cells can be removed first, the puzzle keeps a few extra clues.
func Generate(rng *rand.Rand, d Difficulty) (sudoku.Grid, error) {
	target, ok := Clues[d]
	if !ok {
		return sudoku.Grid{}, fmt.Errorf("generator: unknown difficulty %q", d)
	}
	g := solver.Fill(rng)
	for _, i := range rng.Perm(81) {
		if g.Clues() <= target {
			break
		}
		v := g[i]
		g[i] = 0
		if solver.Count(g, 2) != 1 {
			g[i] = v
		}
	}
	return g, nil
}
