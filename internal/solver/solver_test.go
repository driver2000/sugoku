package solver

import (
	"testing"

	"github.com/driver2000/sugoku/internal/sudoku"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustParse(t testing.TB, s string) sudoku.Grid {
	t.Helper()
	g, err := sudoku.Parse(s)
	require.NoError(t, err)
	return g
}

const (
	classicSolution = "534678912672195348198342567859761423426853791713924856961537284287419635345286179"
	// 17-clue puzzle (minimum known), unique solution.
	seventeen = "000000010400000000020000000000050407008000300001090000300400200050100000000806000"
	// A hard puzzle for plain search.
	hard = "000000000000003085001020000000507000004000100090000000500000073002010000000040009"
)

var fixed = []string{
	"530070000600195000098000060800060003400803001700020006060000280000419005000080079",
	seventeen,
	"003020600900305001001806400008102900700000008006708200002609500800203009005010300",
	"200080300060070084030500209000105408000000000402706000301007040720040060004010003",
	"000000907000420180000705026100904000050000040000507009920108000034059000507000000",
}

func TestSolveClassic(t *testing.T) {
	got, err := Solve(sudoku.Classic())
	require.NoError(t, err)
	assert.Equal(t, classicSolution, got.String())
	assert.True(t, got.Solved())
}

func TestSolveFixtures(t *testing.T) {
	for _, s := range fixed {
		g := mustParse(t, s)
		got, err := Solve(g)
		require.NoError(t, err, s)
		assert.True(t, got.Solved(), s)
		for i, v := range g {
			if v != 0 {
				assert.Equal(t, v, got[i], "%s: given at %d", s, i)
			}
		}
		assert.Equal(t, 1, Count(g, 2), s)
	}
}

func TestSolveSolvedBoard(t *testing.T) {
	g := mustParse(t, classicSolution)
	got, err := Solve(g)
	assert.NoError(t, err)
	assert.Equal(t, g, got)
}

func TestInvalid(t *testing.T) {
	g := sudoku.Classic()
	g[2] = 5 // duplicates the 5 at index 0
	_, err := Solve(g)
	assert.ErrorIs(t, err, ErrInvalid)
	assert.Zero(t, Count(g, 2))
	for range Trace(g) {
		require.FailNow(t, "Trace yielded on invalid board")
	}
}

func TestNoSolution(t *testing.T) {
	// Cell (0,0) sees 1..8 in its row/column and 9 in its box: no candidate,
	// yet no digit repeats.
	var g sudoku.Grid
	for i := range 8 {
		g[sudoku.PosOf(0, i+1)] = uint8(i + 1)
	}
	g[sudoku.PosOf(1, 1)] = 9
	require.True(t, g.Valid(), "fixture should be conflict-free")
	_, err := Solve(g)
	assert.ErrorIs(t, err, ErrNoSolution)
	assert.Zero(t, Count(g, 2))
	// Replay of a failed search must end at the starting board.
	replay(t, g)
}

func replay(t *testing.T, g sudoku.Grid) sudoku.Grid {
	t.Helper()
	cur := g
	for e := range Trace(g) {
		switch e.Kind {
		case Place:
			require.Zero(t, cur[e.Pos], "Place on filled cell %d", e.Pos)
			require.True(t, cur.Allowed(e.Pos, e.Val), "Place %d at %d breaks a rule", e.Val, e.Pos)
			cur[e.Pos] = e.Val
		case Unplace:
			require.Equal(t, e.Val, cur[e.Pos], "Unplace at %d", e.Pos)
			cur[e.Pos] = 0
		}
	}
	return cur
}

func TestTraceReplay(t *testing.T) {
	for _, s := range fixed {
		g := mustParse(t, s)
		want, err := Solve(g)
		require.NoError(t, err, s)
		assert.Equal(t, want, replay(t, g), s)
	}
}

func TestTraceStopsEarly(t *testing.T) {
	n := 0
	for range Trace(mustParse(t, hard)) {
		if n++; n == 5 {
			break
		}
	}
	assert.Equal(t, 5, n)
}

func TestSolveDoesNotMutate(t *testing.T) {
	g := sudoku.Classic()
	before := g
	_, err := Solve(g)
	require.NoError(t, err)
	assert.Equal(t, before, g)
}

func TestCount(t *testing.T) {
	var empty sudoku.Grid
	assert.Equal(t, 2, Count(empty, 2))
	assert.Equal(t, 1, Count(sudoku.Classic(), 2))
}

func BenchmarkSolve(b *testing.B) {
	g := mustParse(b, hard)
	for b.Loop() {
		Solve(g)
	}
}
