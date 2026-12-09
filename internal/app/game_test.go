package app

import (
	"slices"
	"testing"

	"github.com/driver2000/sugoku/internal/solver"
	"github.com/driver2000/sugoku/internal/sudoku"
)

func TestPlaceOnGivenRejected(t *testing.T) {
	g := newGame(sudoku.Classic())
	g.Select(sudoku.PosOf(0, 0)) // a given 5
	if g.Place(9) {
		t.Error("placed on a given")
	}
	if g.Clear() {
		t.Error("cleared a given")
	}
	if g.cur[0] != 5 {
		t.Errorf("given changed to %d", g.cur[0])
	}
}

func TestRuleBreakingDigitAccepted(t *testing.T) {
	g := newGame(sudoku.Classic())
	g.Select(sudoku.PosOf(0, 2)) // empty; row 0 already has a 5
	if !g.Place(5) {
		t.Fatal("rule-breaking digit was refused")
	}
	want := []sudoku.Pos{sudoku.PosOf(0, 0), sudoku.PosOf(0, 2)}
	if got := g.Conflicts(); !slices.Equal(got, want) {
		t.Errorf("conflicts = %v, want %v", got, want)
	}
	if !g.Dirty() {
		t.Error("board should be dirty")
	}
}

func TestPlaceRange(t *testing.T) {
	g := newGame(sudoku.Classic())
	g.Select(sudoku.PosOf(0, 2))
	if g.Place(0) || g.Place(10) {
		t.Error("out-of-range digit accepted")
	}
}

func TestRestart(t *testing.T) {
	g := newGame(sudoku.Classic())
	g.Select(sudoku.PosOf(0, 2))
	g.Place(4)
	g.elapsed = 99
	g.Restart()
	if g.cur != g.givens || g.elapsed != 0 || g.auto {
		t.Errorf("restart left %v, elapsed %v", g.cur, g.elapsed)
	}
}

func TestSolvedOnLastCell(t *testing.T) {
	full, err := solver.Solve(sudoku.Classic())
	if err != nil {
		t.Fatal(err)
	}
	puzzle := full
	puzzle[40] = 0
	g := newGame(puzzle)
	if g.Solved() {
		t.Fatal("solved before the last digit")
	}
	g.Select(40)
	g.Place(full[40])
	if !g.Solved() {
		t.Error("full conflict-free board not flagged solved")
	}
}

func TestMoveClamps(t *testing.T) {
	g := newGame(sudoku.Grid{})
	g.Select(sudoku.PosOf(0, 0))
	g.Move(-1, -1)
	if g.sel != 0 {
		t.Errorf("sel = %d", g.sel)
	}
	g.Select(sudoku.PosOf(8, 8))
	g.Move(1, 1)
	if g.sel != 80 {
		t.Errorf("sel = %d", g.sel)
	}
}

func TestReplayReachesSolution(t *testing.T) {
	puzzle := sudoku.Classic()
	r, err := newReplay(puzzle)
	if err != nil {
		t.Fatal(err)
	}
	cur := puzzle
	for i := 0; !r.done(); i++ {
		if i > 1_000_000 {
			t.Fatal("replay never ends")
		}
		r.advance(&cur)
	}
	if cur != r.target || !cur.Solved() {
		t.Errorf("replay ended at %s", cur)
	}
	machine := r.finish(&cur)
	if machine.Clues() != 81-puzzle.Clues() {
		t.Errorf("machine cells = %d", machine.Clues())
	}
}

func TestReplaySpeedClamps(t *testing.T) {
	r, err := newReplay(sudoku.Classic())
	if err != nil {
		t.Fatal(err)
	}
	for range 10 {
		r.faster()
	}
	if r.speed != len(speeds)-1 {
		t.Errorf("speed = %d", r.speed)
	}
	for range 10 {
		r.slower()
	}
	if r.speed != 0 {
		t.Errorf("speed = %d", r.speed)
	}
}

func TestReplayErrors(t *testing.T) {
	bad := sudoku.Classic()
	bad[2] = 5
	if _, err := newReplay(bad); err == nil {
		t.Error("invalid board accepted")
	}
}
