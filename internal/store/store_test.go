package store

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/driver2000/sugoku/internal/sudoku"
)

var ctx = context.Background()

func open(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "t.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s, path
}

func game(name string) Game {
	g := Game{Name: name, Givens: sudoku.Classic(), Elapsed: 93 * time.Second}
	g.Current = g.Givens
	g.Current[2] = 4 // cell 2 is empty in the classic puzzle
	return g
}

func TestRoundTrip(t *testing.T) {
	s, _ := open(t)
	want := game("a_B-9")
	if err := s.Save(ctx, want); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load(ctx, "a_B-9")
	if err != nil {
		t.Fatal(err)
	}
	if got.Givens != want.Givens || got.Current != want.Current || got.Elapsed != want.Elapsed {
		t.Errorf("got %+v, want %+v", got, want)
	}
	if time.Since(got.SavedAt) > time.Minute {
		t.Errorf("SavedAt = %v", got.SavedAt)
	}
}

func TestSaveTwiceKeepsNewest(t *testing.T) {
	s, _ := open(t)
	g := game("x")
	if err := s.Save(ctx, g); err != nil {
		t.Fatal(err)
	}
	g.Elapsed = time.Hour
	if err := s.Save(ctx, g); err != nil {
		t.Fatal(err)
	}
	list, err := s.List(ctx)
	if err != nil || len(list) != 1 {
		t.Fatalf("list = %v, %v", list, err)
	}
	if list[0].Elapsed != time.Hour || list[0].Clues != 30 {
		t.Errorf("summary = %+v", list[0])
	}
}

func TestLoadMissing(t *testing.T) {
	s, _ := open(t)
	if _, err := s.Load(ctx, "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v", err)
	}
}

func TestListEmptyAndOrder(t *testing.T) {
	s, _ := open(t)
	list, err := s.List(ctx)
	if err != nil || list != nil {
		t.Errorf("empty list = %v, %v", list, err)
	}
	for _, n := range []string{"first", "second"} {
		if err := s.Save(ctx, game(n)); err != nil {
			t.Fatal(err)
		}
		time.Sleep(3 * time.Millisecond)
	}
	list, _ = s.List(ctx)
	if len(list) != 2 || list[0].Name != "second" {
		t.Errorf("list = %v", list)
	}
}

func TestValidName(t *testing.T) {
	for _, n := range []string{"../x", "a/b", "", strings.Repeat("a", 33), "a b", "x.su"} {
		if ValidName(n) == nil {
			t.Errorf("%q accepted", n)
		}
	}
	for _, n := range []string{"a_B-9", strings.Repeat("a", 32)} {
		if err := ValidName(n); err != nil {
			t.Errorf("%q rejected: %v", n, err)
		}
	}
}

func TestSaveRejectsAlteredGiven(t *testing.T) {
	s, _ := open(t)
	g := game("bad")
	g.Current[0] = 9 // classic has 5 there
	if err := s.Save(ctx, g); !errors.Is(err, sudoku.ErrFormat) {
		t.Errorf("err = %v", err)
	}
	g.Name = "../bad"
	if err := s.Save(ctx, g); err == nil {
		t.Error("invalid name saved")
	}
}

func TestSchemaRejectsShortGrid(t *testing.T) {
	s, _ := open(t)
	_, err := s.db.Exec(`INSERT INTO games VALUES ('short', ?, ?, 0, 0)`,
		strings.Repeat("0", 80), strings.Repeat("0", 81))
	if err == nil {
		t.Error("80-char grid accepted")
	}
}

func TestLoadRejectsCorruptRow(t *testing.T) {
	s, _ := open(t)
	g := game("c")
	_, err := s.db.Exec(`INSERT INTO games VALUES ('c', ?, ?, 0, 0)`,
		g.Givens.String(), strings.Repeat("0", 81))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Load(ctx, "c"); !errors.Is(err, sudoku.ErrFormat) {
		t.Errorf("err = %v", err)
	}
}

func TestExport(t *testing.T) {
	s, _ := open(t)
	g := game("ex")
	if err := s.Save(ctx, g); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	path, err := s.Export(ctx, "ex", dir)
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(dir, "ex.su") {
		t.Errorf("path = %s", path)
	}
	want := g.Givens.String() + "\n" + g.Current.String() + "\n"
	if b, _ := os.ReadFile(path); string(b) != want {
		t.Errorf("file = %q", b)
	}

	// Overwrite with a longer-or-equal and a different content.
	g.Current[3] = 1
	if err := s.Save(ctx, g); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Export(ctx, "ex", dir); err != nil {
		t.Fatal(err)
	}
	want = g.Givens.String() + "\n" + g.Current.String() + "\n"
	if b, _ := os.ReadFile(path); string(b) != want {
		t.Errorf("second export = %q", b)
	}

	bad := t.TempDir()
	if _, err := s.Export(ctx, "../evil", bad); err == nil {
		t.Error("invalid name exported")
	}
	if entries, _ := os.ReadDir(bad); len(entries) != 0 {
		t.Errorf("files created: %v", entries)
	}
}

func TestPersistsAcrossReopen(t *testing.T) {
	s, path := open(t)
	if err := s.Save(ctx, game("keep")); err != nil {
		t.Fatal(err)
	}
	s.Close()
	s2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s2.Close()
	if _, err := s2.Load(ctx, "keep"); err != nil {
		t.Error(err)
	}
}
