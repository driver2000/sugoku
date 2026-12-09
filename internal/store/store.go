// Package store keeps saved games in a SQLite file and exports them as .su files.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"time"

	_ "modernc.org/sqlite" // registers the "sqlite" driver

	"github.com/driver2000/sugoku/internal/sudoku"
)

// ErrNotFound is returned when no game has the requested name.
var ErrNotFound = errors.New("store: game not found")

var nameRE = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

// ValidName accepts 1..32 letters, digits, '_' or '-'. Names double as file
// names on export, so nothing else is allowed.
func ValidName(name string) error {
	if !nameRE.MatchString(name) {
		return errors.New("store: invalid name (use 1-32 letters, digits, - or _)")
	}
	return nil
}

// Game is a saved game: the puzzle, the player's board and the time spent.
type Game struct {
	Name            string
	Givens, Current sudoku.Grid
	Elapsed         time.Duration
	SavedAt         time.Time
}

// Summary describes a saved game in listings.
type Summary struct {
	Name    string
	Clues   int
	Elapsed time.Duration
	SavedAt time.Time
}

// Store is a handle on the games database.
type Store struct{ db *sql.DB }

const schema = `CREATE TABLE IF NOT EXISTS games (
  name       TEXT    PRIMARY KEY,
  givens     TEXT    NOT NULL CHECK (length(givens) = 81),
  current    TEXT    NOT NULL CHECK (length(current) = 81),
  elapsed_ms INTEGER NOT NULL DEFAULT 0,
  saved_at   INTEGER NOT NULL
) STRICT;`

// DefaultPath is <user config dir>/sugoku/sugoku.db.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "sugoku", "sugoku.db"), nil
}

// Open creates the database file (and its directory) if needed.
func Open(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("store: create schema: %w", err)
	}
	return &Store{db: db}, nil
}

// Close releases the database.
func (s *Store) Close() error { return s.db.Close() }

// consistent checks that current keeps every given digit.
func consistent(givens, current sudoku.Grid) error {
	for i, v := range givens {
		if v != 0 && current[i] != v {
			return fmt.Errorf("%w: board changes given at cell %d", sudoku.ErrFormat, i)
		}
	}
	return nil
}

// Save stores g under g.Name, replacing any earlier save of that name.
func (s *Store) Save(ctx context.Context, g Game) error {
	if err := ValidName(g.Name); err != nil {
		return err
	}
	if err := consistent(g.Givens, g.Current); err != nil {
		return err
	}
	_, err := s.db.ExecContext(ctx, `INSERT INTO games (name, givens, current, elapsed_ms, saved_at)
VALUES (?, ?, ?, ?, ?)
ON CONFLICT(name) DO UPDATE SET givens=excluded.givens, current=excluded.current,
  elapsed_ms=excluded.elapsed_ms, saved_at=excluded.saved_at`,
		g.Name, g.Givens.String(), g.Current.String(), g.Elapsed.Milliseconds(), time.Now().UnixMilli())
	return err
}

// Load returns the game saved under name.
func (s *Store) Load(ctx context.Context, name string) (Game, error) {
	if err := ValidName(name); err != nil {
		return Game{}, err
	}
	var givens, current string
	var elapsed, saved int64
	err := s.db.QueryRowContext(ctx,
		`SELECT givens, current, elapsed_ms, saved_at FROM games WHERE name = ?`, name).
		Scan(&givens, &current, &elapsed, &saved)
	if errors.Is(err, sql.ErrNoRows) {
		return Game{}, ErrNotFound
	}
	if err != nil {
		return Game{}, err
	}
	g := Game{Name: name, Elapsed: time.Duration(elapsed) * time.Millisecond, SavedAt: time.UnixMilli(saved)}
	if g.Givens, err = sudoku.Parse(givens); err != nil {
		return Game{}, err
	}
	if g.Current, err = sudoku.Parse(current); err != nil {
		return Game{}, err
	}
	if err := consistent(g.Givens, g.Current); err != nil {
		return Game{}, err
	}
	return g, nil
}

// List returns all saves, newest first.
func (s *Store) List(ctx context.Context) ([]Summary, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT name, givens, elapsed_ms, saved_at FROM games ORDER BY saved_at DESC, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Summary
	for rows.Next() {
		var name, givens string
		var elapsed, saved int64
		if err := rows.Scan(&name, &givens, &elapsed, &saved); err != nil {
			return nil, err
		}
		g, err := sudoku.Parse(givens)
		if err != nil {
			return nil, fmt.Errorf("game %q: %w", name, err)
		}
		out = append(out, Summary{name, g.Clues(), time.Duration(elapsed) * time.Millisecond, time.UnixMilli(saved)})
	}
	return out, rows.Err()
}

// Export writes the game as <dir>/<name>.su: the givens on the first line,
// the current board on the second. An existing file is overwritten.
func (s *Store) Export(ctx context.Context, name, dir string) (string, error) {
	g, err := s.Load(ctx, name)
	if err != nil {
		return "", err
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer root.Close()
	f, err := root.OpenFile(name+".su", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return "", err
	}
	_, werr := fmt.Fprintf(f, "%s\n%s\n", g.Givens, g.Current)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		return "", werr
	}
	return filepath.Join(dir, name+".su"), nil
}
