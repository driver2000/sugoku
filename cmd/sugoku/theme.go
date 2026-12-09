package main

import (
	"fmt"
	"os"

	"charm.land/lipgloss/v2"
	tint "github.com/lrstanley/bubbletint/v2"
)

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
