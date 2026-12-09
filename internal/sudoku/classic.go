package sudoku

import _ "embed"

//go:embed classic.su
var classicText string

var classic = must(Parse(classicText))

// Classic returns the predefined puzzle shipped with the original game.
func Classic() Grid { return classic }

func must(g Grid, err error) Grid {
	if err != nil {
		panic(err)
	}
	return g
}
