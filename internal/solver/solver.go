// Package solver solves Sudoku boards by backtracking, with pruning.
package solver

import (
	"errors"
	"iter"
	"math/rand/v2"

	"github.com/driver2000/sugoku/internal/sudoku"
)

var (
	// ErrInvalid reports a board that already repeats a digit.
	ErrInvalid = errors.New("solver: puzzle has conflicting digits")
	// ErrNoSolution reports a conflict-free board that cannot be completed.
	ErrNoSolution = errors.New("solver: no solution")
)

// Kind tells whether a trace event puts a digit on the board or takes it off.
type Kind uint8

const (
	Place Kind = iota
	Unplace
)

// Event is one step of the search.
type Event struct {
	Pos  sudoku.Pos
	Val  uint8
	Kind Kind
}

// Solve returns a completed copy of g. g itself is never modified.
func Solve(g sudoku.Grid) (sudoku.Grid, error) {
	if !g.Valid() {
		return g, ErrInvalid
	}
	s := newState(g, nil)
	if !s.search(noYield, func() bool { return true }) {
		return g, ErrNoSolution
	}
	return s.g, nil
}

// Trace yields every placement and removal the search makes on g, in order.
// It ends when the board is solved (the last state is the solution) or the
// search is exhausted (every placement has then been undone). Invalid boards
// yield nothing.
func Trace(g sudoku.Grid) iter.Seq[Event] {
	return func(yield func(Event) bool) {
		if !g.Valid() {
			return
		}
		newState(g, nil).search(yield, func() bool { return true })
	}
}

// Count returns the number of solutions of g, stopping at limit. Invalid
// boards have none.
func Count(g sudoku.Grid, limit int) int {
	if limit <= 0 || !g.Valid() {
		return 0
	}
	n := 0
	newState(g, nil).search(noYield, func() bool { n++; return n >= limit })
	return n
}

// Fill returns a random complete grid; rng decides the order in which
// candidates are tried.
func Fill(rng *rand.Rand) sudoku.Grid {
	s := newState(sudoku.Grid{}, rng)
	s.search(noYield, func() bool { return true })
	return s.g
}

// SolveNaive is the plain backtracking of the original game: take the first
// empty cell, try 1..9, recurse, undo. It is the correctness oracle and
// benchmark baseline for Solve.
func SolveNaive(g sudoku.Grid) (sudoku.Grid, bool) {
	if !g.Valid() {
		return g, false
	}
	if naive(&g) {
		return g, true
	}
	return g, false
}

func naive(g *sudoku.Grid) bool {
	for p := range sudoku.Pos(81) {
		if g[p] != 0 {
			continue
		}
		for v := uint8(1); v <= 9; v++ {
			if g.Allowed(p, v) {
				g[p] = v
				if naive(g) {
					return true
				}
				g[p] = 0
			}
		}
		return false
	}
	return true
}
