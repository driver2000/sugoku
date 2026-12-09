package app

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/driver2000/sugoku/internal/solver"
	"github.com/driver2000/sugoku/internal/sudoku"
)

func TestPlaceOnGivenRejected(t *testing.T) {
	g := newGame(sudoku.Classic())
	g.Select(sudoku.PosOf(0, 0)) // a given 5
	assert.False(t, g.Place(9), "placed on a given")
	assert.False(t, g.Clear(), "cleared a given")
	assert.Equal(t, uint8(5), g.cur[0])
}

func TestRuleBreakingDigitAccepted(t *testing.T) {
	g := newGame(sudoku.Classic())
	g.Select(sudoku.PosOf(0, 2)) // empty; row 0 already has a 5
	require.True(t, g.Place(5), "rule-breaking digit was refused")
	assert.Equal(t, []sudoku.Pos{sudoku.PosOf(0, 0), sudoku.PosOf(0, 2)}, g.Conflicts())
	assert.True(t, g.Dirty())
}

func TestPlaceRange(t *testing.T) {
	g := newGame(sudoku.Classic())
	g.Select(sudoku.PosOf(0, 2))
	assert.False(t, g.Place(0))
	assert.False(t, g.Place(10))
}

func TestRestart(t *testing.T) {
	g := newGame(sudoku.Classic())
	g.Select(sudoku.PosOf(0, 2))
	g.Place(4)
	g.elapsed = 99
	g.Restart()
	assert.Equal(t, g.givens, g.cur)
	assert.Zero(t, g.elapsed)
	assert.False(t, g.auto)
}

func TestSolvedOnLastCell(t *testing.T) {
	full, err := solver.Solve(sudoku.Classic())
	require.NoError(t, err)
	puzzle := full
	puzzle[40] = 0
	g := newGame(puzzle)
	require.False(t, g.Solved(), "solved before the last digit")
	g.Select(40)
	g.Place(full[40])
	assert.True(t, g.Solved(), "full conflict-free board not flagged solved")
}

func TestMoveClamps(t *testing.T) {
	g := newGame(sudoku.Grid{})
	g.Select(sudoku.PosOf(0, 0))
	g.Move(-1, -1)
	assert.Equal(t, sudoku.Pos(0), g.sel)
	g.Select(sudoku.PosOf(8, 8))
	g.Move(1, 1)
	assert.Equal(t, sudoku.Pos(80), g.sel)
}

func TestReplayReachesSolution(t *testing.T) {
	puzzle := sudoku.Classic()
	r, err := newReplay(puzzle)
	require.NoError(t, err)
	cur := puzzle
	for i := 0; !r.done(); i++ {
		require.LessOrEqual(t, i, 1_000_000, "replay never ends")
		r.advance(&cur)
	}
	assert.Equal(t, r.target, cur)
	assert.True(t, cur.Solved())
	machine := r.finish(&cur)
	assert.Equal(t, 81-puzzle.Clues(), machine.Clues())
}

func TestReplaySpeedClamps(t *testing.T) {
	r, err := newReplay(sudoku.Classic())
	require.NoError(t, err)
	for range 10 {
		r.faster()
	}
	assert.Equal(t, len(speeds)-1, r.speed)
	for range 10 {
		r.slower()
	}
	assert.Equal(t, 0, r.speed)
}

func TestReplayErrors(t *testing.T) {
	bad := sudoku.Classic()
	bad[2] = 5
	_, err := newReplay(bad)
	assert.Error(t, err, "invalid board accepted")
}
