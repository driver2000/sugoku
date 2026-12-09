# sugoku

Terminal Sudoku in Go (Bubble Tea v2 + bloom). Layout and controls: see README.md.

## Commands

```sh
go run ./cmd/sugoku            # classic UI
go run ./cmd/sugoku --modern   # modern UI
go test ./...
go test -bench . -run '^$' ./internal/solver
```

Needs Go 1.27 and a terminal of at least 60x24.

## Gotchas

- Classic and modern UIs share one `app.Model`. `m.modern` switches rendering (`views.go`, `modern.go`), so a gameplay or key change must work in both.
- The solver has one search function behind `Solve`, `Count`, `Fill` and `Trace`. The solve animation replays `Trace`, so don't add a second solving path.
- The game never blocks a wrong move. Only givens are locked. Don't add move validation.
- Generated puzzles must have exactly one solution (checked with `solver.Count`).
- Save names are validated by `store.ValidName` because they double as `.su` filenames.
- Theme comes from `-theme`. Without it, `OnBackground` picks Catppuccin Mocha or Latte once the terminal reports its background.
