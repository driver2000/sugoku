// Package sudoku holds the board model and the Sudoku rules.
package sudoku

// Grid is a 9x9 board in row-major order; index r*9+c, 0 marks an empty cell.
type Grid [81]uint8

// Pos is a cell index in the range 0..80.
type Pos uint8

// PosOf returns the position of row r, column c (both 0-based).
func PosOf(r, c int) Pos { return Pos(r*9 + c) }

// Row returns the 0-based row of p.
func (p Pos) Row() int { return int(p) / 9 }

// Col returns the 0-based column of p.
func (p Pos) Col() int { return int(p) % 9 }

// Box returns the 0-based 3x3 box of p, numbered row-major.
func (p Pos) Box() int { return p.Row()/3*3 + p.Col()/3 }

// Peers reports whether a and b are distinct cells sharing a row, column or box.
func Peers(a, b Pos) bool {
	return a != b && (a.Row() == b.Row() || a.Col() == b.Col() || a.Box() == b.Box())
}

// Allowed reports whether v (1..9) can stand at p without repeating a digit
// in p's row, column or box. The current content of p is ignored.
func (g Grid) Allowed(p Pos, v uint8) bool {
	if v < 1 || v > 9 {
		return false
	}
	for q := range Pos(81) {
		if g[q] == v && Peers(p, q) {
			return false
		}
	}
	return true
}

// Conflicts returns every non-empty cell that shares its digit with a peer,
// in ascending order.
func (g Grid) Conflicts() []Pos {
	var out []Pos
	for p := range Pos(81) {
		if g[p] == 0 {
			continue
		}
		for q := range Pos(81) {
			if g[q] == g[p] && Peers(p, q) {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

// Valid reports whether no digit is repeated in any row, column or box.
func (g Grid) Valid() bool {
	var rows, cols, boxes [9]uint16
	for p := range Pos(81) {
		v := g[p]
		if v == 0 {
			continue
		}
		bit := uint16(1) << v
		r, c, b := p.Row(), p.Col(), p.Box()
		if rows[r]&bit != 0 || cols[c]&bit != 0 || boxes[b]&bit != 0 {
			return false
		}
		rows[r] |= bit
		cols[c] |= bit
		boxes[b] |= bit
	}
	return true
}

// Full reports whether every cell holds a digit.
func (g Grid) Full() bool { return g.Clues() == 81 }

// Solved reports whether the board is full and conflict-free.
func (g Grid) Solved() bool { return g.Full() && g.Valid() }

// Clues returns the number of non-empty cells.
func (g Grid) Clues() int {
	n := 0
	for _, v := range g {
		if v != 0 {
			n++
		}
	}
	return n
}
