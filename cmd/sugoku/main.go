// Command sugoku is a terminal Sudoku game.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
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
	modern := flag.Bool("modern", false, "use the modern interface")
	flag.Parse()
	t, err := pickTheme(*id)
	if err != nil {
		return err
	}
	path, err := store.DefaultPath()
	if err != nil {
		return err
	}
	st, err := store.Open(path)
	if err != nil {
		return err
	}
	defer st.Close()

	m := app.New(st)
	m.SetModern(*modern)
	if t != nil {
		app.SetTheme(t)
	} else {
		m.OnBackground(func(dark bool) { app.SetTheme(catppuccin(dark)) })
	}
	final, err := tea.NewProgram(m).Run()
	if err != nil {
		return err
	}
	if m, ok := final.(*app.Model); ok && m.Quit() {
		fmt.Println("Thanks for playing! ;-)")
	}
	return nil
}

// pickTheme returns the tint named id, or nil when id is empty, meaning
// Catppuccin matched to the terminal background once the terminal reports it.
func pickTheme(id string) (*tint.Tint, error) {
	if id == "" {
		return nil, nil
	}
	if t := tint.DefaultTintsByID(id); t != nil {
		return t, nil
	}
	return nil, fmt.Errorf("unknown theme %q (ids look like catppuccin_mocha, tokyo_night, rose_pine)", id)
}

// catppuccin is Mocha on a dark terminal and Latte on a light one.
func catppuccin(dark bool) *tint.Tint {
	if dark {
		return tint.TintCatppuccinMocha
	}
	return tint.TintCatppuccinLatte
}
