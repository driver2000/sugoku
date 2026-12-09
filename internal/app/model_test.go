package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/driver2000/sugoku/internal/solver"
	"github.com/driver2000/sugoku/internal/store"
	"github.com/driver2000/sugoku/internal/sudoku"
)

func newModel(t *testing.T) *Model {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	require.NoError(t, err)
	t.Cleanup(func() { st.Close() })
	m := New(st)
	m.exportDir = t.TempDir()
	m.screen = screenMenu
	return m
}

func press(m *Model, keys ...tea.KeyPressMsg) {
	for _, k := range keys {
		m.Update(k)
	}
}

func chr(c rune) tea.KeyPressMsg { return tea.KeyPressMsg{Code: c, Text: string(c)} }

var (
	keyEnter = tea.KeyPressMsg{Code: tea.KeyEnter}
	keyEsc   = tea.KeyPressMsg{Code: tea.KeyEscape}
	keyUp    = tea.KeyPressMsg{Code: tea.KeyUp}
	keyDown  = tea.KeyPressMsg{Code: tea.KeyDown}
	keySave  = tea.KeyPressMsg{Code: 's', Mod: tea.ModCtrl}
)

// runProgress plays the progress bar to its end.
func runProgress(t *testing.T, m *Model) {
	t.Helper()
	for i := 0; m.prog != nil; i++ {
		require.LessOrEqual(t, i, progressSteps+1, "progress never finished")
		m.Update(progressMsg{m.progGen})
	}
}

func TestMenuNavigationWraps(t *testing.T) {
	m := newModel(t)
	press(m, keyUp)
	assert.Equal(t, len(menuItems)-1, m.menuSel, "up from top")
	press(m, keyDown)
	assert.Equal(t, 0, m.menuSel, "down from bottom")
	press(m, chr('j'), chr('j'))
	assert.Equal(t, 2, m.menuSel)
}

func TestClassicStartsPlay(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter)
	assert.Equal(t, screenPlay, m.screen)
	assert.Equal(t, sudoku.Classic(), m.g.cur)
}

func TestRandomPuzzleUnique(t *testing.T) {
	m := newModel(t)
	press(m, keyDown, keyEnter) // Random puzzle
	require.Equal(t, screenDifficulty, m.screen)
	press(m, keyEnter) // Easy
	assert.Equal(t, screenPlay, m.screen)
	assert.Equal(t, 1, solver.Count(m.g.givens, 2))
}

func TestGivenInputKeepsBoard(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter)
	m.g.Select(sudoku.PosOf(0, 0))
	press(m, chr('9'), chr('0'))
	assert.Equal(t, uint8(5), m.g.cur[0])
	assert.True(t, m.shake.Animating(), "rejected input did not shake the cell")
	assert.Equal(t, sudoku.Pos(0), m.shakePos)
}

func TestWinDetected(t *testing.T) {
	m := newModel(t)
	full, _ := solver.Solve(sudoku.Classic())
	puzzle := full
	puzzle[10] = 0
	m.startPlay(newGame(puzzle))
	m.g.Select(10)
	press(m, chr(rune('0'+full[10])))
	assert.Equal(t, screenWin, m.screen)
}

func TestWrongDigitIsKept(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter)
	m.g.Select(sudoku.PosOf(0, 2))
	press(m, chr('5'))
	assert.Equal(t, uint8(5), m.g.cur[2])
	assert.Equal(t, screenPlay, m.screen)
}

func TestSolveAnimation(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, chr('s'))
	require.NotNil(t, m.replay, "solve did not start")
	press(m, chr('+'), chr('+'), chr('+'), chr('+'))
	assert.Equal(t, len(speeds)-1, m.replay.speed)
	for i := 0; m.replay != nil; i++ {
		require.LessOrEqual(t, i, 100000, "solve never finished")
		m.Update(solveMsg{m.solveGen})
	}
	assert.True(t, m.g.cur.Solved())
	assert.True(t, m.g.auto)
}

func TestSolveSkipWithEnter(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, chr('s'), keyEnter)
	assert.Nil(t, m.replay)
	assert.True(t, m.g.cur.Solved(), "enter did not jump to the solution")
}

func TestSolveWithBrokenBoard(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter)
	m.g.Select(sudoku.PosOf(0, 2))
	press(m, chr('5'), chr('s')) // duplicate 5 in the row
	assert.Nil(t, m.replay)
	assert.Equal(t, "No solution found", m.toastText)
}

func TestEditorRejectsConflicts(t *testing.T) {
	m := newModel(t)
	press(m, chr('j'), chr('j')) // Create your own
	press(m, keyEnter)
	require.Equal(t, screenEditor, m.screen)
	press(m, chr('5'), chr('l'), chr('5'), keyEnter)
	assert.Equal(t, screenEditor, m.screen)
	assert.Equal(t, "Conflicting digits", m.toastText)
	press(m, chr('0'))
	press(m, keyEnter)
	assert.Equal(t, screenPlay, m.screen)
	assert.Equal(t, uint8(5), m.g.givens[40])
}

func TestSaveLoadRoundTrip(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter) // classic
	m.g.Select(sudoku.PosOf(0, 2))
	press(m, chr('4'))
	m.g.elapsed = 75 * time.Second
	want := m.g.cur

	press(m, keySave)
	require.Equal(t, dlgSave, m.dlg)
	require.True(t, m.dlgP.Shown(), "save dialog did not open")
	press(m, chr('m'), chr('y'), chr('1'), keyEnter)
	require.NotNil(t, m.prog, "no progress bar; input error %q", m.inputEr)
	runProgress(t, m)
	assert.Equal(t, "Game saved!", m.toastText)
	assert.False(t, m.g.Dirty())

	m.screen = screenMenu
	m.menuSel = 3
	press(m, keyEnter) // Load game
	require.Equal(t, screenLoad, m.screen)
	require.Len(t, m.saves, 1)
	require.Equal(t, "my1", m.saves[0].Name)
	press(m, keyEnter)
	runProgress(t, m)
	assert.Equal(t, screenPlay, m.screen)
	assert.Equal(t, want, m.g.cur)
	assert.Equal(t, 75*time.Second, m.g.elapsed)
	assert.Equal(t, sudoku.Classic(), m.g.givens)
	assert.Equal(t, "Game loaded!", m.toastText)
}

func TestSaveAsksBeforeReplacingOtherGame(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, keySave, chr('a'), keyEnter)
	runProgress(t, m)
	first, err := m.st.Load(context.Background(), "a")
	require.NoError(t, err)

	m.activateMenu(0) // a new, unnamed classic game
	m.g.Select(sudoku.PosOf(0, 2))
	press(m, chr('4'), keySave, chr('a'), keyEnter)
	require.Nil(t, m.prog, "replaced another game without asking")
	require.NotEmpty(t, m.inputEr)
	g, err := m.st.Load(context.Background(), "a")
	require.NoError(t, err)
	require.Equal(t, first.Current, g.Current, "first enter changed the stored game")
	press(m, keyEnter)
	runProgress(t, m)
	g, err = m.st.Load(context.Background(), "a")
	require.NoError(t, err)
	assert.Equal(t, m.g.cur, g.Current, "second enter did not replace the game")
}

func TestSaveRejectsBadName(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, keySave, chr('a'), chr('/'), keyEnter)
	assert.Nil(t, m.prog, "bad name saved")
	assert.NotEmpty(t, m.inputEr)
}

func TestLeaveAsksWhenDirty(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, keyEsc)
	require.Equal(t, screenMenu, m.screen, "clean board should leave at once")
	press(m, keyEnter)
	m.g.Select(sudoku.PosOf(0, 2))
	press(m, chr('4'), keyEsc)
	require.Equal(t, screenPlay, m.screen, "dirty board left without asking")
	require.Equal(t, dlgLeave, m.dlg)
	require.True(t, m.dlgP.Shown())
	press(m, chr('y'))
	assert.Equal(t, screenMenu, m.screen, "confirm did not leave")
}

func TestRestartDialog(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter)
	m.g.Select(sudoku.PosOf(0, 2))
	press(m, chr('4'), chr('r'))
	require.Equal(t, uint8(4), m.g.cur[2], "restart ran without confirmation")
	press(m, chr('y'))
	assert.Equal(t, m.g.givens, m.g.cur, "restart did not restore the givens")
}

func TestExportFromLoadScreen(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, keySave, chr('e'), chr('x'), keyEnter)
	runProgress(t, m)
	m.screen = screenMenu
	m.menuSel = 3
	press(m, keyEnter, chr('e'))
	assert.NotEmpty(t, m.toastText)
	assert.NotEqual(t, "Game saved!", m.toastText)
}

func TestReloadedMachineSolveIsNotAWin(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, chr('s'), keyEnter, keySave, chr('a'), keyEnter)
	runProgress(t, m)
	m.screen = screenMenu
	m.menuSel = 3
	press(m, keyEnter, keyEnter)
	runProgress(t, m)
	require.True(t, m.g.auto, "reloaded machine-solved board lost its auto flag")
	assert.Equal(t, 81-sudoku.Classic().Clues(), m.g.machine.Clues())
	press(m, chr('1'))
	assert.NotEqual(t, screenWin, m.screen, "typing on a machine-solved board produced a win")
}

func TestSolveTwiceKeepsMachineCells(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, chr('s'), keyEnter)
	want := m.g.machine
	press(m, chr('s'))
	assert.Nil(t, m.replay)
	assert.Equal(t, want, m.g.machine, "second solve disturbed the solved board")
}

func TestClockPausedByDialog(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter)
	m.Update(clockMsg{m.clockGen})
	require.Equal(t, time.Second, m.g.elapsed)
	press(m, chr('r'))
	m.Update(clockMsg{m.clockGen})
	assert.Equal(t, time.Second, m.g.elapsed, "clock ran under a dialog")
	press(m, chr('n'))
	m.Update(clockMsg{m.clockGen})
	assert.Equal(t, 2*time.Second, m.g.elapsed, "clock did not resume")
}

func TestEditorRejectsFullBoard(t *testing.T) {
	m := newModel(t)
	m.screen = screenEditor
	m.editor.cur, _ = solver.Solve(sudoku.Classic())
	press(m, keyEnter)
	assert.Equal(t, screenEditor, m.screen, "full board accepted by the editor")
}
