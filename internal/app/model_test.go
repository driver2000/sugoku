package app

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/driver2000/sugoku/internal/solver"
	"github.com/driver2000/sugoku/internal/store"
	"github.com/driver2000/sugoku/internal/sudoku"
)

func newModel(t *testing.T) *Model {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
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
		if i > progressSteps+1 {
			t.Fatal("progress never finished")
		}
		m.Update(progressMsg{m.progGen})
	}
}

func TestMenuNavigationWraps(t *testing.T) {
	m := newModel(t)
	press(m, keyUp)
	if m.menuSel != len(menuItems)-1 {
		t.Errorf("up from top = %d", m.menuSel)
	}
	press(m, keyDown)
	if m.menuSel != 0 {
		t.Errorf("down from bottom = %d", m.menuSel)
	}
	press(m, chr('j'), chr('j'))
	if m.menuSel != 2 {
		t.Errorf("jj = %d", m.menuSel)
	}
}

func TestClassicStartsPlay(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter)
	if m.screen != screenPlay || m.g.cur != sudoku.Classic() {
		t.Errorf("screen %d, board %s", m.screen, m.g.cur)
	}
}

func TestRandomPuzzleUnique(t *testing.T) {
	m := newModel(t)
	press(m, keyDown, keyEnter) // Random puzzle
	if m.screen != screenDifficulty {
		t.Fatalf("screen = %d", m.screen)
	}
	press(m, keyEnter) // Easy
	if m.screen != screenPlay || solver.Count(m.g.givens, 2) != 1 {
		t.Errorf("screen %d, solutions %d", m.screen, solver.Count(m.g.givens, 2))
	}
}

func TestGivenInputKeepsBoard(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter)
	m.g.Select(sudoku.PosOf(0, 0))
	press(m, chr('9'), chr('0'))
	if m.g.cur[0] != 5 {
		t.Errorf("given became %d", m.g.cur[0])
	}
	if !m.shake.Animating() || m.shakePos != 0 {
		t.Error("rejected input did not shake the cell")
	}
}

func TestWinDetected(t *testing.T) {
	m := newModel(t)
	full, _ := solver.Solve(sudoku.Classic())
	puzzle := full
	puzzle[10] = 0
	m.startPlay(newGame(puzzle))
	m.g.Select(10)
	press(m, chr(rune('0'+full[10])))
	if m.screen != screenWin {
		t.Errorf("screen = %d, want win", m.screen)
	}
}

func TestWrongDigitIsKept(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter)
	m.g.Select(sudoku.PosOf(0, 2))
	press(m, chr('5'))
	if m.g.cur[2] != 5 || m.screen != screenPlay {
		t.Errorf("cell = %d, screen %d", m.g.cur[2], m.screen)
	}
}

func TestSolveAnimation(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, chr('s'))
	if m.replay == nil {
		t.Fatal("solve did not start")
	}
	press(m, chr('+'), chr('+'), chr('+'), chr('+'))
	if m.replay.speed != len(speeds)-1 {
		t.Errorf("speed = %d", m.replay.speed)
	}
	for i := 0; m.replay != nil; i++ {
		if i > 100000 {
			t.Fatal("solve never finished")
		}
		m.Update(solveMsg{m.solveGen})
	}
	if !m.g.cur.Solved() || !m.g.auto {
		t.Errorf("board %s auto=%v", m.g.cur, m.g.auto)
	}
}

func TestSolveSkipWithEnter(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, chr('s'), keyEnter)
	if m.replay != nil || !m.g.cur.Solved() {
		t.Error("enter did not jump to the solution")
	}
}

func TestSolveWithBrokenBoard(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter)
	m.g.Select(sudoku.PosOf(0, 2))
	press(m, chr('5'), chr('s')) // duplicate 5 in the row
	if m.replay != nil || m.toastText != "No solution found" {
		t.Errorf("replay=%v toast=%q", m.replay != nil, m.toastText)
	}
}

func TestEditorRejectsConflicts(t *testing.T) {
	m := newModel(t)
	press(m, chr('j'), chr('j')) // Create your own
	press(m, keyEnter)
	if m.screen != screenEditor {
		t.Fatalf("screen = %d", m.screen)
	}
	press(m, chr('5'), chr('l'), chr('5'), keyEnter)
	if m.screen != screenEditor || m.toastText != "Conflicting digits" {
		t.Errorf("screen %d toast %q", m.screen, m.toastText)
	}
	press(m, chr('0'))
	press(m, keyEnter)
	if m.screen != screenPlay || m.g.givens[40] != 5 {
		t.Errorf("screen %d givens[40]=%d", m.screen, m.g.givens[40])
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter) // classic
	m.g.Select(sudoku.PosOf(0, 2))
	press(m, chr('4'))
	m.g.elapsed = 75 * time.Second
	want := m.g.cur

	press(m, keySave)
	if m.dlg != dlgSave || !m.dlgP.Shown() {
		t.Fatal("save dialog did not open")
	}
	press(m, chr('m'), chr('y'), chr('1'), keyEnter)
	if m.prog == nil {
		t.Fatalf("no progress bar; input error %q", m.inputEr)
	}
	runProgress(t, m)
	if m.toastText != "Game saved!" || m.g.Dirty() {
		t.Errorf("toast %q dirty %v", m.toastText, m.g.Dirty())
	}

	m.screen = screenMenu
	m.menuSel = 3
	press(m, keyEnter) // Load game
	if m.screen != screenLoad || len(m.saves) != 1 || m.saves[0].Name != "my1" {
		t.Fatalf("screen %d saves %v", m.screen, m.saves)
	}
	press(m, keyEnter)
	runProgress(t, m)
	if m.screen != screenPlay || m.g.cur != want || m.g.elapsed != 75*time.Second || m.g.givens != sudoku.Classic() {
		t.Errorf("loaded board/elapsed wrong: %v %v", m.g.elapsed, m.g.cur == want)
	}
	if m.toastText != "Game loaded!" {
		t.Errorf("toast %q", m.toastText)
	}
}

func TestSaveAsksBeforeReplacingOtherGame(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, keySave, chr('a'), keyEnter)
	runProgress(t, m)
	first, err := m.st.Load(context.Background(), "a")
	if err != nil {
		t.Fatal(err)
	}

	m.activateMenu(0) // a new, unnamed classic game
	m.g.Select(sudoku.PosOf(0, 2))
	press(m, chr('4'), keySave, chr('a'), keyEnter)
	if m.prog != nil || m.inputEr == "" {
		t.Fatalf("replaced another game without asking: prog=%v err=%q", m.prog != nil, m.inputEr)
	}
	if g, _ := m.st.Load(context.Background(), "a"); g.Current != first.Current {
		t.Fatal("first enter changed the stored game")
	}
	press(m, keyEnter)
	runProgress(t, m)
	if g, _ := m.st.Load(context.Background(), "a"); g.Current != m.g.cur {
		t.Error("second enter did not replace the game")
	}
}

func TestSaveRejectsBadName(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, keySave, chr('a'), chr('/'), keyEnter)
	if m.prog != nil || m.inputEr == "" {
		t.Errorf("bad name saved: prog=%v err=%q", m.prog != nil, m.inputEr)
	}
}

func TestLeaveAsksWhenDirty(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, keyEsc)
	if m.screen != screenMenu {
		t.Fatal("clean board should leave at once")
	}
	press(m, keyEnter)
	m.g.Select(sudoku.PosOf(0, 2))
	press(m, chr('4'), keyEsc)
	if m.screen != screenPlay || m.dlg != dlgLeave || !m.dlgP.Shown() {
		t.Fatalf("dirty board left without asking (screen %d)", m.screen)
	}
	press(m, chr('y'))
	if m.screen != screenMenu {
		t.Error("confirm did not leave")
	}
}

func TestRestartDialog(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter)
	m.g.Select(sudoku.PosOf(0, 2))
	press(m, chr('4'), chr('r'))
	if m.g.cur[2] != 4 {
		t.Fatal("restart ran without confirmation")
	}
	press(m, chr('y'))
	if m.g.cur != m.g.givens {
		t.Error("restart did not restore the givens")
	}
}

func TestExportFromLoadScreen(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, keySave, chr('e'), chr('x'), keyEnter)
	runProgress(t, m)
	m.screen = screenMenu
	m.menuSel = 3
	press(m, keyEnter, chr('e'))
	if m.toastText == "" || m.toastText == "Game saved!" {
		t.Errorf("toast = %q", m.toastText)
	}
}

func TestReloadedMachineSolveIsNotAWin(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, chr('s'), keyEnter, keySave, chr('a'), keyEnter)
	runProgress(t, m)
	m.screen = screenMenu
	m.menuSel = 3
	press(m, keyEnter, keyEnter)
	runProgress(t, m)
	if !m.g.auto {
		t.Fatal("reloaded machine-solved board lost its auto flag")
	}
	if m.g.machine.Clues() != 81-sudoku.Classic().Clues() {
		t.Errorf("reloaded machine cells = %d", m.g.machine.Clues())
	}
	press(m, chr('1'))
	if m.screen == screenWin {
		t.Error("typing on a machine-solved board produced a win")
	}
}

func TestSolveTwiceKeepsMachineCells(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter, chr('s'), keyEnter)
	want := m.g.machine
	press(m, chr('s'))
	if m.replay != nil || m.g.machine != want {
		t.Error("second solve disturbed the solved board")
	}
}

func TestClockPausedByDialog(t *testing.T) {
	m := newModel(t)
	press(m, keyEnter)
	m.Update(clockMsg{m.clockGen})
	if m.g.elapsed != time.Second {
		t.Fatalf("elapsed = %v", m.g.elapsed)
	}
	press(m, chr('r'))
	m.Update(clockMsg{m.clockGen})
	if m.g.elapsed != time.Second {
		t.Errorf("clock ran under a dialog: %v", m.g.elapsed)
	}
	press(m, chr('n'))
	m.Update(clockMsg{m.clockGen})
	if m.g.elapsed != 2*time.Second {
		t.Errorf("clock did not resume: %v", m.g.elapsed)
	}
}

func TestEditorRejectsFullBoard(t *testing.T) {
	m := newModel(t)
	m.screen = screenEditor
	m.editor.cur, _ = solver.Solve(sudoku.Classic())
	press(m, keyEnter)
	if m.screen != screenEditor {
		t.Error("full board accepted by the editor")
	}
}
