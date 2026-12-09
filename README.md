# sugoku

```text
  ┌─────┐ ┌─────┐ ┌─────┐
  │  5  │ │  3  │ │  7  │
  └─────┘ └─────┘ └─────┘
  ┌─────┐ ┌─────┐ ┌─────┐
  │  6  │ │  9  │ │  1  │
  └─────┘ └─────┘ └─────┘
  ┌─────┐ ┌─────┐ ┌─────┐
  │  2  │ │  8  │ │  4  │
  └─────┘ └─────┘ └─────┘

   S   U   G   O   K   U
 sudoku for the terminal
```

A terminal Sudoku game written in Go with [Bubble Tea](https://github.com/charmbracelet/bubbletea) and [bloom](https://bloomfx.dev).
It is a rewrite of a C++ university project from 2007-08 ([driver2000/Sudoku](https://github.com/driver2000/Sudoku)).

You get an animated splash screen, the classic puzzle, random puzzles in four difficulty levels, a board editor,
an animated backtracking solver, and saved games. Everything works with the keyboard or the mouse.

## Install and run

```sh
go run ./cmd/sugoku
# or
go install github.com/driver2000/sugoku/cmd/sugoku@latest
```

Needs Go 1.27 and a terminal of at least 60x24.

Colors come from a [bubbletint](https://github.com/lrstanley/bubbletint) theme. By default sugoku uses Catppuccin:
Mocha on a dark terminal, Latte on a light one. Pick another with `-theme <id>`, for example
`sugoku -theme tokyo_night`.

Run `sugoku --modern` for the modern interface: a tile logo, a spinner for save and load, bubbles lists that scale
with the window, and a board that grows from the classic size up to 103 columns wide. It plays the same as the classic
interface, which stays the default.

## Controls

| Where | Keys |
| --- | --- |
| Menus | `↑`/`↓`/`j`/`k` move, `enter` selects, click selects, `esc` goes back, `q` quits from the main menu |
| Board | arrows or `h` `j` `k` `l` move, click selects a cell |
| | `1`-`9` place a digit, `0`/`backspace`/`delete` clear it |
| | `c` toggles conflict highlighting (off by default) |
| | `s` solves the board with an animation: `+`/`-` change the speed, `enter` skips to the end |
| | `r` restarts (asks first), `ctrl+s` saves, `esc` returns to the menu, `?` shows all keys |
| Editor | digits and `0` fill the board, `enter` starts the game, `esc` cancels |
| Load screen | `enter` or click loads, `e` exports the selected game to the current directory |
| Anywhere | `ctrl+c` quits |

## Design intents kept from the original

- **The game never blocks a wrong move.** You can type a digit that breaks a rule and have to fix it yourself.
  Only the givens (the puzzle's own digits) are locked. Conflict highlighting is an opt-in assist (`c`).
- **Every generated puzzle has exactly one solution.** Difficulty comes from the number of clues:
  Easy 35, Medium 30, Hard 26, Expert 23.
- Save, load and restart are core features. A saved game keeps the puzzle, your board and the elapsed time.

## Saved games

Games live in a SQLite file at `<user config dir>/sugoku/sugoku.db`
(`~/Library/Application Support/sugoku/sugoku.db` on macOS, `~/.config/sugoku/sugoku.db` on Linux).
Names are 1-32 letters, digits, `-` or `_`; saving under an existing name replaces it.

Pressing `e` on the load screen writes `<name>.su` into the current directory. The file has two lines of 81 digits
(`0` = empty cell): the puzzle's givens, then the board as saved.

## Solver

`internal/solver` solves with backtracking plus pruning. `Solve` keeps bitmasks of the digits used in each row,
column and box, always expands the empty cell with the fewest candidates, and cuts a branch as soon as some cell
has none.

One search function backs `Solve`, `Count` (used to check uniqueness), `Fill` (a random complete grid for the
generator) and `Trace`. `Trace` yields every placement and removal, and the TUI replays that sequence frame by
frame for the solve animation.

## Layout

```
cmd/sugoku        entry point
internal/sudoku   grid, rules, parsing, the classic puzzle
internal/solver   pruned backtracking search, trace
internal/generator unique-solution random puzzles
internal/store    SQLite games and .su export
internal/app      Bubble Tea model, views, animations
```

## Tests

```sh
go test ./...
go test -bench . -run '^$' ./internal/solver
```
