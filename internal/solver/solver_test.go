package solver

import (
	"errors"
	"testing"

	"github.com/driver2000/sugoku/internal/sudoku"
)

func mustParse(t testing.TB, s string) sudoku.Grid {
	t.Helper()
	g, err := sudoku.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

const (
	classicSolution = "534678912672195348198342567859761423426853791713924856961537284287419635345286179"
	// 17-clue puzzle (minimum known), unique solution.
	seventeen = "000000010400000000020000000000050407008000300001090000300400200050100000000806000"
	// Hard for naive row-major backtracking.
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
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != classicSolution {
		t.Errorf("got %s", got)
	}
	if !got.Solved() {
		t.Error("not solved")
	}
}

func TestSolveMatchesNaive(t *testing.T) {
	for _, s := range fixed {
		g := mustParse(t, s)
		want, ok := SolveNaive(g)
		if !ok {
			t.Fatalf("naive failed on %s", s)
		}
		got, err := Solve(g)
		if err != nil {
			t.Fatalf("Solve(%s): %v", s, err)
		}
		if got != want || !got.Solved() {
			t.Errorf("Solve(%s) = %s, naive %s", s, got, want)
		}
		if Count(g, 2) != 1 {
			t.Errorf("fixture %s is not unique", s)
		}
	}
}

func TestSolveSolvedBoard(t *testing.T) {
	g := mustParse(t, classicSolution)
	got, err := Solve(g)
	if err != nil || got != g {
		t.Errorf("Solve(solved) = %s, %v", got, err)
	}
}

func TestInvalid(t *testing.T) {
	g := sudoku.Classic()
	g[2] = 5 // duplicates the 5 at index 0
	if _, err := Solve(g); !errors.Is(err, ErrInvalid) {
		t.Errorf("Solve err = %v, want ErrInvalid", err)
	}
	if n := Count(g, 2); n != 0 {
		t.Errorf("Count = %d, want 0", n)
	}
	for range Trace(g) {
		t.Fatal("Trace yielded on invalid board")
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
	if !g.Valid() {
		t.Fatal("fixture should be conflict-free")
	}
	if _, err := Solve(g); !errors.Is(err, ErrNoSolution) {
		t.Errorf("err = %v, want ErrNoSolution", err)
	}
	if n := Count(g, 2); n != 0 {
		t.Errorf("Count = %d", n)
	}
	// Replay of a failed search must end at the starting board.
	replay(t, g)
}

func replay(t *testing.T, g sudoku.Grid) sudoku.Grid {
	t.Helper()
	cur := g
	for e := range Trace(g) {
		switch e.Kind {
		case Place:
			if cur[e.Pos] != 0 {
				t.Fatalf("Place on filled cell %d", e.Pos)
			}
			if !cur.Allowed(e.Pos, e.Val) {
				t.Fatalf("Place %d at %d breaks a rule", e.Val, e.Pos)
			}
			cur[e.Pos] = e.Val
		case Unplace:
			if cur[e.Pos] != e.Val {
				t.Fatalf("Unplace %d at %d but cell holds %d", e.Val, e.Pos, cur[e.Pos])
			}
			cur[e.Pos] = 0
		}
	}
	return cur
}

func TestTraceReplay(t *testing.T) {
	for _, s := range fixed {
		g := mustParse(t, s)
		want, err := Solve(g)
		if err != nil {
			t.Fatal(err)
		}
		if got := replay(t, g); got != want {
			t.Errorf("replay of %s ended at %s, want %s", s, got, want)
		}
	}
}

func TestTraceStopsEarly(t *testing.T) {
	n := 0
	for range Trace(mustParse(t, hard)) {
		if n++; n == 5 {
			break
		}
	}
	if n != 5 {
		t.Errorf("n = %d", n)
	}
}

func TestSolveDoesNotMutate(t *testing.T) {
	g := sudoku.Classic()
	before := g
	if _, err := Solve(g); err != nil {
		t.Fatal(err)
	}
	if g != before {
		t.Error("input modified")
	}
}

func TestCount(t *testing.T) {
	var empty sudoku.Grid
	if n := Count(empty, 2); n != 2 {
		t.Errorf("empty board Count(limit 2) = %d, want 2", n)
	}
	if n := Count(sudoku.Classic(), 2); n != 1 {
		t.Errorf("classic Count = %d, want 1", n)
	}
}

func BenchmarkNaive(b *testing.B) {
	g := mustParse(b, hard)
	for b.Loop() {
		SolveNaive(g)
	}
}

func BenchmarkPruned(b *testing.B) {
	g := mustParse(b, hard)
	for b.Loop() {
		Solve(g)
	}
}
