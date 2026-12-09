package store

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/driver2000/sugoku/internal/sudoku"
)

var ctx = context.Background()

func open(t *testing.T) (*Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "t.db")
	s, err := Open(path)
	require.NoError(t, err)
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
	require.NoError(t, s.Save(ctx, want))
	got, err := s.Load(ctx, "a_B-9")
	require.NoError(t, err)
	assert.Equal(t, want.Givens, got.Givens)
	assert.Equal(t, want.Current, got.Current)
	assert.Equal(t, want.Elapsed, got.Elapsed)
	assert.LessOrEqual(t, time.Since(got.SavedAt), time.Minute)
}

func TestSaveTwiceKeepsNewest(t *testing.T) {
	s, _ := open(t)
	g := game("x")
	require.NoError(t, s.Save(ctx, g))
	g.Elapsed = time.Hour
	require.NoError(t, s.Save(ctx, g))
	list, err := s.List(ctx)
	require.NoError(t, err)
	require.Len(t, list, 1)
	assert.Equal(t, time.Hour, list[0].Elapsed)
	assert.Equal(t, 30, list[0].Clues)
}

func TestLoadMissing(t *testing.T) {
	s, _ := open(t)
	_, err := s.Load(ctx, "nope")
	assert.ErrorIs(t, err, ErrNotFound)
}

func TestListEmptyAndOrder(t *testing.T) {
	s, _ := open(t)
	list, err := s.List(ctx)
	assert.NoError(t, err)
	assert.Nil(t, list)
	for _, n := range []string{"first", "second"} {
		require.NoError(t, s.Save(ctx, game(n)))
		time.Sleep(3 * time.Millisecond)
	}
	list, _ = s.List(ctx)
	require.Len(t, list, 2)
	assert.Equal(t, "second", list[0].Name)
}

func TestValidName(t *testing.T) {
	for _, n := range []string{"../x", "a/b", "", strings.Repeat("a", 33), "a b", "x.su"} {
		assert.Error(t, ValidName(n), "%q", n)
	}
	for _, n := range []string{"a_B-9", strings.Repeat("a", 32)} {
		assert.NoError(t, ValidName(n), "%q", n)
	}
}

func TestSaveRejectsAlteredGiven(t *testing.T) {
	s, _ := open(t)
	g := game("bad")
	g.Current[0] = 9 // classic has 5 there
	assert.ErrorIs(t, s.Save(ctx, g), sudoku.ErrFormat)
	g.Name = "../bad"
	assert.Error(t, s.Save(ctx, g))
}

func TestSchemaRejectsShortGrid(t *testing.T) {
	s, _ := open(t)
	_, err := s.db.Exec(`INSERT INTO games VALUES ('short', ?, ?, 0, 0)`,
		strings.Repeat("0", 80), strings.Repeat("0", 81))
	assert.Error(t, err)
}

func TestLoadRejectsCorruptRow(t *testing.T) {
	s, _ := open(t)
	g := game("c")
	_, err := s.db.Exec(`INSERT INTO games VALUES ('c', ?, ?, 0, 0)`,
		g.Givens.String(), strings.Repeat("0", 81))
	require.NoError(t, err)
	_, err = s.Load(ctx, "c")
	assert.ErrorIs(t, err, sudoku.ErrFormat)
}

func TestExport(t *testing.T) {
	s, _ := open(t)
	g := game("ex")
	require.NoError(t, s.Save(ctx, g))
	dir := t.TempDir()
	path, err := s.Export(ctx, "ex", dir)
	require.NoError(t, err)
	assert.Equal(t, filepath.Join(dir, "ex.su"), path)
	b, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, g.Givens.String()+"\n"+g.Current.String()+"\n", string(b))

	// Overwrite with a longer-or-equal and a different content.
	g.Current[3] = 1
	require.NoError(t, s.Save(ctx, g))
	_, err = s.Export(ctx, "ex", dir)
	require.NoError(t, err)
	b, err = os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, g.Givens.String()+"\n"+g.Current.String()+"\n", string(b))

	bad := t.TempDir()
	_, err = s.Export(ctx, "../evil", bad)
	assert.Error(t, err)
	entries, _ := os.ReadDir(bad)
	assert.Empty(t, entries)
}

func TestPersistsAcrossReopen(t *testing.T) {
	s, path := open(t)
	require.NoError(t, s.Save(ctx, game("keep")))
	s.Close()
	s2, err := Open(path)
	require.NoError(t, err)
	defer s2.Close()
	_, err = s2.Load(ctx, "keep")
	assert.NoError(t, err)
}
