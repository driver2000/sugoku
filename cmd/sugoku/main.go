// Command sugoku is a terminal Sudoku game.
package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"github.com/driver2000/sugoku/internal/app"
	"github.com/driver2000/sugoku/internal/store"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "sugoku:", err)
		os.Exit(1)
	}
}

func run() error {
	path, err := store.DefaultPath()
	if err != nil {
		return err
	}
	st, err := store.Open(path)
	if err != nil {
		return err
	}
	defer st.Close()

	final, err := tea.NewProgram(app.New(st)).Run()
	if err != nil {
		return err
	}
	if m, ok := final.(*app.Model); ok && m.Quit() {
		fmt.Println("Thanks for playing! ;-)")
	}
	return nil
}
