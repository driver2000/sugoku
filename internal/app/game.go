package app

import (
	"time"

	"github.com/driver2000/sugoku/internal/sudoku"
)

// game is the state of one board in play. All transitions are pure methods so
// they can be tested without a terminal.
//
// Wrong moves are never refused: a digit that breaks a rule is accepted and
// the player has to fix it. Only the givens are locked.
type game struct {
	givens  sudoku.Grid // the puzzle as it was at the start
	cur     sudoku.Grid // what is on the board now
	machine sudoku.Grid // cells filled by the solver (non-zero = machine digit)
	saved   sudoku.Grid // board at the last save, load or start
	sel     sudoku.Pos
	elapsed time.Duration
	assist  bool   // highlight conflicting digits
	auto    bool   // the machine solved it
	name    string // name of the save this game came from or went to
}

func newGame(givens sudoku.Grid) game {
	return game{givens: givens, cur: givens, saved: givens, sel: sudoku.PosOf(4, 4)}
}

// Given reports whether p is part of the puzzle and therefore locked.
func (g *game) Given(p sudoku.Pos) bool { return g.givens[p] != 0 }

// Place puts v (1..9) on the selected cell. It reports false when the cell is
// a given, v is out of range, or the machine already solved the board.
func (g *game) Place(v uint8) bool {
	if v < 1 || v > 9 || g.auto || g.Given(g.sel) {
		return false
	}
	g.cur[g.sel] = v
	g.machine[g.sel] = 0
	return true
}

// Clear empties the selected cell unless it is a given.
func (g *game) Clear() bool {
	if g.auto || g.Given(g.sel) {
		return false
	}
	g.cur[g.sel] = 0
	g.machine[g.sel] = 0
	return true
}

// Restart returns to the puzzle as it was at the start.
func (g *game) Restart() {
	g.cur = g.givens
	g.machine = sudoku.Grid{}
	g.auto = false
	g.elapsed = 0
}

// Select moves the selection to p.
func (g *game) Select(p sudoku.Pos) { g.sel = p }

// Move shifts the selection by (dr, dc), stopping at the edges.
func (g *game) Move(dr, dc int) {
	r := min(max(g.sel.Row()+dr, 0), 8)
	c := min(max(g.sel.Col()+dc, 0), 8)
	g.sel = sudoku.PosOf(r, c)
}

// Solved reports whether the board is full and conflict-free.
func (g *game) Solved() bool { return g.cur.Solved() }

// Conflicts lists the cells that repeat a digit in their row, column or box.
func (g *game) Conflicts() []sudoku.Pos { return g.cur.Conflicts() }

// Dirty reports whether the board differs from the last save (or the start).
func (g *game) Dirty() bool { return g.cur != g.saved }

// MarkSaved records that the current board is stored under name.
func (g *game) MarkSaved(name string) {
	g.name = name
	g.saved = g.cur
}
