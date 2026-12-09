package sudoku

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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
		assert.Equal(t, tt.want, g.Allowed(tt.p, tt.v), tt.name)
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
		assert.Equal(t, tt.want, g.Conflicts(), tt.name)
		assert.Equal(t, len(tt.want) == 0, g.Valid(), tt.name)
	}
	assert.Empty(t, Classic().Conflicts())
}

func TestParseRoundTrip(t *testing.T) {
	const s = "530070000600195000098000060800060003400803001700020006060000280000419005000080079"
	g, err := Parse("\n" + s + "\r\n")
	require.NoError(t, err)
	assert.Equal(t, s, g.String())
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
		_, err := Parse(in)
		assert.ErrorIs(t, err, ErrFormat, name)
	}
}

func TestClassic(t *testing.T) {
	g := Classic()
	assert.True(t, g.Valid())
	assert.Equal(t, 30, g.Clues())
	assert.False(t, g.Full())
	assert.False(t, g.Solved())
}

func TestPos(t *testing.T) {
	p := PosOf(4, 7)
	assert.Equal(t, 4, p.Row())
	assert.Equal(t, 7, p.Col())
	assert.Equal(t, 5, p.Box())
}
