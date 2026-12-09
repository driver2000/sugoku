package sudoku

import (
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestAllowed(t *testing.T) {
	var g Grid
	g[PosOf(0, 0)] = 5
	tests := []struct {
		name string
		p    Pos
		v    uint8
		want bool
	}{
		{"same row", PosOf(0, 8), 5, false},
		{"same col", PosOf(8, 0), 5, false},
		{"same box", PosOf(2, 2), 5, false},
		{"unrelated cell", PosOf(4, 4), 5, true},
		{"other digit", PosOf(0, 8), 6, true},
		{"cell itself ignored", PosOf(0, 0), 5, true},
		{"zero out of range", PosOf(4, 4), 0, false},
		{"ten out of range", PosOf(4, 4), 10, false},
	}
	for _, tt := range tests {
		if got := g.Allowed(tt.p, tt.v); got != tt.want {
			t.Errorf("%s: Allowed(%d, %d) = %v, want %v", tt.name, tt.p, tt.v, got, tt.want)
		}
	}
}

func TestConflicts(t *testing.T) {
	tests := []struct {
		name  string
		cells map[Pos]uint8
		want  []Pos
	}{
		{"row", map[Pos]uint8{PosOf(3, 1): 7, PosOf(3, 8): 7}, []Pos{PosOf(3, 1), PosOf(3, 8)}},
		{"col", map[Pos]uint8{PosOf(0, 4): 2, PosOf(8, 4): 2}, []Pos{PosOf(0, 4), PosOf(8, 4)}},
		{"box", map[Pos]uint8{PosOf(6, 6): 9, PosOf(8, 8): 9}, []Pos{PosOf(6, 6), PosOf(8, 8)}},
		{
			"three way",
			map[Pos]uint8{PosOf(0, 0): 1, PosOf(0, 5): 1, PosOf(5, 0): 1, PosOf(8, 8): 1},
			[]Pos{PosOf(0, 0), PosOf(0, 5), PosOf(5, 0)},
		},
		{"none", map[Pos]uint8{PosOf(0, 0): 1, PosOf(4, 4): 1}, nil},
	}
	for _, tt := range tests {
		var g Grid
		for p, v := range tt.cells {
			g[p] = v
		}
		got := g.Conflicts()
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: Conflicts = %v, want %v", tt.name, got, tt.want)
		}
		if g.Valid() != (len(tt.want) == 0) {
			t.Errorf("%s: Valid = %v disagrees with Conflicts", tt.name, g.Valid())
		}
	}
	if c := Classic().Conflicts(); len(c) != 0 {
		t.Errorf("classic puzzle has conflicts %v", c)
	}
}

func TestParseRoundTrip(t *testing.T) {
	const s = "530070000600195000098000060800060003400803001700020006060000280000419005000080079"
	g, err := Parse("\n" + s + "\r\n")
	if err != nil {
		t.Fatal(err)
	}
	if g.String() != s {
		t.Errorf("String() = %s, want %s", g.String(), s)
	}
}

func TestParseRejects(t *testing.T) {
	digits := strings.Repeat("1", 81)
	for name, in := range map[string]string{
		"80 chars": digits[:80],
		"82 chars": digits + "1",
		"letter":   "x" + digits[1:],
		"empty":    "",
		"inner sp": digits[:40] + " " + digits[41:],
	} {
		if _, err := Parse(in); !errors.Is(err, ErrFormat) {
			t.Errorf("%s: err = %v, want ErrFormat", name, err)
		}
	}
}

func TestClassic(t *testing.T) {
	g := Classic()
	if !g.Valid() {
		t.Error("classic puzzle is not valid")
	}
	if g.Clues() != 30 {
		t.Errorf("classic clues = %d, want 30", g.Clues())
	}
	if g.Full() || g.Solved() {
		t.Error("classic puzzle reported as full")
	}
}

func TestPos(t *testing.T) {
	p := PosOf(4, 7)
	if p.Row() != 4 || p.Col() != 7 || p.Box() != 5 {
		t.Errorf("PosOf(4,7) = row %d col %d box %d", p.Row(), p.Col(), p.Box())
	}
}
