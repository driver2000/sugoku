# Modern UI

## Intent
A second, more modern look for sugoku, picked with `--modern`. The classic UI stays the default and does not change. Both share the theme, the game state, the keys and the tests; only how screens are drawn differs.

## Goals
- A logo that is not ASCII art: a 3x3 emblem of colored digit tiles that light up one by one, next to a letter-spaced wordmark.
- A spinner instead of the save/load progress bar.
- A menu and a board that grow with the terminal.
- New animations: screens enter with a wave or unfold; the existing solve flash and win burst stay.

## Non-goals
- No new game rules, keys or screens. No theme switching at runtime.
- No saved-games side panel (needs the store on every menu draw).

## Approaches
1. **Switch in `layout()`**, with the modern views in their own file and `Model.modern` choosing between them. Input and state are shared. *Chosen.*
2. A second `Model` type for the modern UI. Duplicates all the key and state handling.
3. A skin layer that restyles the classic views. Cannot change layout, so it cannot make the board bigger.

## Design
- `internal/app/modern.go` holds the modern views. `Model.SetModern(bool)` turns it on; `cmd/sugoku` passes `--modern`.
- **Board:** the cell size is the largest of 11x5, 9x4, 7x3, 5x2 and 3x1 (a cell is about twice as wide as tall, so it looks square) (width x height) whose board (`9w+4` by `9h+4`) fits the free area; `3x1` is the classic board. The classic board is the same code at 3x1. Every other box gets a slightly different background.
- **Menu:** bubbles `list` models (drawn only; the model's own keys move the selection) whose width follows the terminal, with a description line under each title when the terminal is 32 or more rows tall. From 96 columns the logo sits left of the menu instead of above it.
- **Spinner:** the bubbles `spinner`, shown for the same fixed-length progress steps, so timing is unchanged.
- **Animation:** `Model.enter` plays from 0 to 1 on every screen change except into the win screen; menus use `fx.Wave`, the board `fx.Unfold`.
- **Left to the builder:** exact glyphs and chip styling.
