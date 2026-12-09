package app

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"charm.land/lipgloss/v2"
	"github.com/driver2000/sugoku/internal/generator"
	"github.com/driver2000/sugoku/internal/store"
	"github.com/driver2000/sugoku/internal/sudoku"
)

func newModern(t *testing.T, w, h int) *Model {
	t.Helper()
	m := newModel(t)
	m.SetModern(true)
	m.Update(tea.WindowSizeMsg{Width: w, Height: h})
	return m
}

var ansiCode = regexp.MustCompile("\x1b\\[[0-9;:]*[A-Za-z]")

// show draws the current screen with its enter animation finished.
func show(m *Model) []string {
	m.enter.Set(1)
	return strings.Split(ansiCode.ReplaceAllString(m.View().Content, ""), "\n")
}

func TestPickCell(t *testing.T) {
	for _, c := range []struct {
		w, h int
		want cellSize
	}{
		{20, 10, classicCell},
		{58, 20, classicCell},
		{78, 24, cellSize{5, 2}},
		{60, 40, cellSize{5, 2}},
		{100, 40, cellSize{9, 4}},
		{78, 40, cellSize{7, 3}},
		{200, 80, cellSize{11, 5}},
	} {
		if got := pickCell(c.w, c.h); got != c.want {
			t.Errorf("pickCell(%d, %d) = %v, want %v", c.w, c.h, got, c.want)
		}
	}
}

func TestModernFitsTerminal(t *testing.T) {
	for _, sz := range [][2]int{{60, 24}, {80, 24}, {80, 40}, {100, 30}, {132, 50}, {200, 70}} {
		for _, sc := range []screen{screenMenu, screenDifficulty, screenPlay, screenEditor} {
			m := newModern(t, sz[0], sz[1])
			if sc == screenPlay {
				m.activateMenu(0)
			}
			m.screen = sc
			m.Update(tea.WindowSizeMsg{Width: sz[0], Height: sz[1]})
			lines := show(m)
			if sc == screenMenu || sc == screenDifficulty {
				// The list must be sized to its rows, not padded to fill the screen.
				lastItem, last, help := "Quit", -1, -1
				if sc == screenDifficulty {
					lastItem = string(generator.Difficulties[len(generator.Difficulties)-1])
				}
				for y, l := range lines {
					if strings.Contains(l, lastItem) {
						last = y
					}
					if strings.Contains(l, "enter select") {
						help = y
					}
				}
				if last < 0 || help < 0 || help-last > 4 {
					t.Errorf("%dx%d screen %d: last item at line %d, help at %d", sz[0], sz[1], sc, last, help)
				}
			}
			for _, l := range lines {
				if w := lipgloss.Width(l); w > sz[0] {
					t.Errorf("%dx%d screen %d: line is %d wide", sz[0], sz[1], sc, w)
					break
				}
			}
		}
	}
}

func TestModernBoardGrowsWithTerminal(t *testing.T) {
	rows := func(w, h int) int {
		m := newModern(t, w, h)
		m.activateMenu(0)
		return strings.Count(strings.Join(show(m), "\n"), "┃")
	}
	if small, big := rows(60, 24), rows(120, 50); big <= small {
		t.Errorf("board did not grow: %d bars at 60x24, %d at 120x50", small, big)
	}
}

func TestModernSpinnerReplacesBar(t *testing.T) {
	m := newModern(t, 80, 30)
	m.activateMenu(0)
	m.startProgress(&progressJob{title: "Saving...", done: "Game saved!"})
	first := strings.Join(show(m), "\n")
	if !strings.Contains(first, "Saving…") || !strings.Contains(first, spinner.MiniDot.Frames[0]) {
		t.Fatalf("no spinner in:\n%s", first)
	}
	m.Update(m.spin.Tick())
	if next := strings.Join(show(m), "\n"); !strings.Contains(next, spinner.MiniDot.Frames[1]) {
		t.Errorf("spinner did not turn:\n%s", next)
	}
}

// click clicks the left button on the first cell of the line holding text.
func click(t *testing.T, m *Model, text string) {
	t.Helper()
	for y, l := range show(m) {
		if x := strings.Index(l, text); x >= 0 {
			x = len([]rune(l[:x]))
			m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
			m.Update(tea.MouseReleaseMsg{X: x, Y: y, Button: tea.MouseLeft})
			return
		}
	}
	t.Fatalf("%q not on screen", text)
}

func TestModernListsTakeClicks(t *testing.T) {
	for _, h := range []int{24, 40} { // rows without and with a description line
		m := newModern(t, 100, h)
		click(t, m, "Create your own")
		if m.screen != screenEditor {
			t.Errorf("height %d: clicking the menu row opened screen %d", h, m.screen)
		}
		m = newModern(t, 100, h)
		m.screen = screenDifficulty
		m.Update(tea.WindowSizeMsg{Width: 100, Height: h})
		click(t, m, "Hard")
		if m.screen != screenPlay || generator.Clues[m.difficulty] != 26 {
			t.Errorf("height %d: clicking Hard started screen %d, %d clues", h, m.screen, generator.Clues[m.difficulty])
		}
	}
}

func TestModernSplashGrowsWithTerminal(t *testing.T) {
	m := newModern(t, 60, 24)
	small := m.pickLogo()
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 60})
	if big := m.pickLogo(); big.w <= small.w {
		t.Errorf("logo tile %v at 140x60 is not bigger than %v at 60x24", big, small)
	}
}

func TestModernLoadClickOnLaterPage(t *testing.T) {
	m := newModern(t, 100, 24)
	for _, n := range []string{"g1", "g2", "g3", "g4", "g5", "g6", "g7", "g8"} {
		if err := m.st.Save(context.Background(), store.Game{Name: n, Givens: sudoku.Classic(), Current: sudoku.Classic()}); err != nil {
			t.Fatal(err)
		}
	}
	m.openLoad()
	m.loadSel = len(m.saves) - 1
	show(m)
	if m.loadL.Paginator.Page == 0 {
		t.Fatal("test needs the selection on a later page")
	}
	want := m.saves[m.loadSel].Name
	click(t, m, want)
	if m.prog == nil || m.prog.loaded == nil || m.prog.loaded.Name != want {
		t.Errorf("clicking %q did not load it: %+v", want, m.prog)
	}
}

func TestModernLoadClickOnPageDots(t *testing.T) {
	m := newModern(t, 100, 24)
	for _, n := range []string{"g1", "g2", "g3", "g4", "g5", "g6", "g7", "g8"} {
		if err := m.st.Save(context.Background(), store.Game{Name: n, Givens: sudoku.Classic(), Current: sudoku.Classic()}); err != nil {
			t.Fatal(err)
		}
	}
	m.openLoad()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	click(t, m, "•")
	if m.prog != nil {
		t.Errorf("clicking the page dots loaded %q", m.prog.loaded.Name)
	}
}

func TestModernHeaderKeepsChipsWhole(t *testing.T) {
	m := newModern(t, 60, 24)
	m.activateMenu(0)
	m.screen = screenWin
	if head := show(m)[0]; !strings.Contains(head, "00:00") || !strings.Contains(head, "Solved! enter: new") {
		t.Errorf("header chips are cut: %q", head)
	}
}
