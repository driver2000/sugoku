package solver

import (
	"math/bits"
	"math/rand/v2"

	"github.com/driver2000/sugoku/internal/sudoku"
)

const allDigits = 0x3FE // bits 1..9

// state is the search position: the grid plus bitmasks of the digits used
// in each row, column and box.
type state struct {
	g                sudoku.Grid
	rows, cols, boxs [9]uint16
	rng              *rand.Rand // nil = ascending candidate order
}

func newState(g sudoku.Grid, rng *rand.Rand) *state {
	s := &state{g: g, rng: rng}
	for p := range sudoku.Pos(81) {
		if v := g[p]; v != 0 {
			s.mark(p, uint16(1)<<v)
		}
	}
	return s
}

func (s *state) mark(p sudoku.Pos, bit uint16) {
	s.rows[p.Row()] ^= bit
	s.cols[p.Col()] ^= bit
	s.boxs[p.Box()] ^= bit
}

func (s *state) candidates(p sudoku.Pos) uint16 {
	return ^(s.rows[p.Row()] | s.cols[p.Col()] | s.boxs[p.Box()]) & allDigits
}

// search explores the tree below the current position. Every complete grid
// reached is reported to found; found returns true to stop the whole search.
// yield sees every placement and removal; returning false aborts. The result
// is true when the search was stopped (by found or yield), in which case the
// state is left as it was at that moment.
//
// Pruning: the empty cell with the fewest candidates is expanded first (MRV,
// so forced cells go first), and a cell with no candidates cuts the branch.
func (s *state) search(yield func(Event) bool, found func() bool) bool {
	best, bestMask, bestN := sudoku.Pos(0), uint16(0), 10
	for p := range sudoku.Pos(81) {
		if s.g[p] != 0 {
			continue
		}
		m := s.candidates(p)
		n := bits.OnesCount16(m)
		if n == 0 {
			return false
		}
		if n < bestN {
			best, bestMask, bestN = p, m, n
		}
	}
	if bestN == 10 {
		return found()
	}

	var order [9]uint8
	k := 0
	for m := bestMask; m != 0; m &= m - 1 {
		order[k] = uint8(bits.TrailingZeros16(m))
		k++
	}
	if s.rng != nil {
		s.rng.Shuffle(k, func(i, j int) { order[i], order[j] = order[j], order[i] })
	}
	for _, v := range order[:k] {
		bit := uint16(1) << v
		s.g[best] = v
		s.mark(best, bit)
		if !yield(Event{best, v, Place}) || s.search(yield, found) {
			return true
		}
		s.mark(best, bit)
		s.g[best] = 0
		if !yield(Event{best, v, Unplace}) {
			return true
		}
	}
	return false
}

func noYield(Event) bool { return true }
