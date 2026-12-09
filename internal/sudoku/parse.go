package sudoku

import (
	"errors"
	"fmt"
	"strings"
)

// ErrFormat is wrapped by every error caused by a malformed board text.
var ErrFormat = errors.New("sudoku: invalid format")

// Parse reads a board written as 81 digits (0 = empty). Surrounding
// whitespace is ignored; anything else is rejected.
func Parse(s string) (Grid, error) {
	var g Grid
	s = strings.TrimSpace(s)
	if len(s) != len(g) {
		return g, fmt.Errorf("%w: want %d digits, got %d characters", ErrFormat, len(g), len(s))
	}
	for i := range len(s) {
		ch := s[i]
		if ch < '0' || ch > '9' {
			return Grid{}, fmt.Errorf("%w: character %q at offset %d", ErrFormat, ch, i)
		}
		g[i] = ch - '0'
	}
	return g, nil
}

// String returns the board as 81 digits, the inverse of Parse.
func (g Grid) String() string {
	var b [81]byte
	for i, v := range g {
		b[i] = '0' + v
	}
	return string(b[:])
}
