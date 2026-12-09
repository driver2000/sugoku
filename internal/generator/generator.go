// Package generator creates random Sudoku puzzles with a unique solution.
package generator

import (
	"math/rand/v2"

	"github.com/driver2000/sugoku/internal/solver"
	"github.com/driver2000/sugoku/internal/sudoku"
)

// Difficulty selects how many clues a generated puzzle keeps.
type Difficulty uint8

const (
	Easy Difficulty = iota
	Medium
	Hard
	Expert
)

// Difficulties lists every level, easiest first.
var Difficulties = []Difficulty{Easy, Medium, Hard, Expert}

func (d Difficulty) String() string {
	switch d {
	case Easy:
		return "Easy"
	case Medium:
		return "Medium"
	case Hard:
		return "Hard"
	case Expert:
		return "Expert"
	}
	return "Unknown"
}

// Clues is the target number of givens, always within 20..35.
func (d Difficulty) Clues() int {
	switch d {
	case Easy:
		return 35
	case Medium:
		return 30
	case Hard:
		return 26
	}
	return 23
}

// Generate returns a puzzle with exactly one solution. It starts from a
// random complete grid and blanks cells in random order, keeping a blank only
// while the solution stays unique, until the target clue count is reached.
// When no more cells can be removed first, the puzzle keeps a few extra clues.
func Generate(rng *rand.Rand, d Difficulty) sudoku.Grid {
	g := solver.Fill(rng)
	target := d.Clues()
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
	return g
}
