// Command sugoku is a terminal Sudoku game.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	tint "github.com/lrstanley/bubbletint/v2"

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
	id := flag.String("theme", "", "color theme id, e.g. catppuccin_mocha (default: Catppuccin matching the terminal)")
	flag.Parse()
	t, err := pickTheme(*id)
	if err != nil {
		return err
	}
	app.SetTheme(t)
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

// pickTheme returns the tint named id, or Catppuccin matching the terminal
// background (Mocha when dark, Latte when light) when id is empty.
func pickTheme(id string) (*tint.Tint, error) {
	if id == "" {
		if lipgloss.HasDarkBackground(os.Stdin, os.Stdout) {
			return tint.TintCatppuccinMocha, nil
		}
		return tint.TintCatppuccinLatte, nil
	}
	if t := tint.DefaultTintsByID(id); t != nil {
		return t, nil
	}
	return nil, fmt.Errorf("unknown theme %q (ids look like catppuccin_mocha, tokyo_night, rose_pine)", id)
}
