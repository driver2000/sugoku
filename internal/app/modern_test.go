package app

import (
	"context"
	"regexp"
	"strings"
	"testing"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		assert.Equal(t, c.want, pickCell(c.w, c.h), "pickCell(%d, %d)", c.w, c.h)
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
				assert.GreaterOrEqual(t, last, 0, "%dx%d screen %d: last item not found", sz[0], sz[1], sc)
				assert.GreaterOrEqual(t, help, 0, "%dx%d screen %d: help not found", sz[0], sz[1], sc)
				assert.LessOrEqual(t, help-last, 4, "%dx%d screen %d: list padded below its last item", sz[0], sz[1], sc)
			}
			for _, l := range lines {
				if !assert.LessOrEqual(t, lipgloss.Width(l), sz[0], "%dx%d screen %d: line too wide", sz[0], sz[1], sc) {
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
	assert.Greater(t, rows(120, 50), rows(60, 24), "board did not grow")
}

func TestModernSpinnerReplacesBar(t *testing.T) {
	m := newModern(t, 80, 30)
	m.activateMenu(0)
	m.startProgress(&progressJob{title: "Saving...", done: "Game saved!"})
	first := strings.Join(show(m), "\n")
	require.Contains(t, first, "Saving…")
	require.Contains(t, first, spinner.MiniDot.Frames[0])
	m.Update(m.spin.Tick())
	assert.Contains(t, strings.Join(show(m), "\n"), spinner.MiniDot.Frames[1], "spinner did not turn")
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
	require.Failf(t, "text not on screen", "%q", text)
}

func TestModernListsTakeClicks(t *testing.T) {
	for _, h := range []int{24, 40} { // rows without and with a description line
		m := newModern(t, 100, h)
		click(t, m, "Create your own")
		assert.Equal(t, screenEditor, m.screen, "height %d: clicking the menu row", h)
		m = newModern(t, 100, h)
		m.screen = screenDifficulty
		m.Update(tea.WindowSizeMsg{Width: 100, Height: h})
		click(t, m, "Hard")
		assert.Equal(t, screenPlay, m.screen, "height %d: clicking Hard", h)
		assert.Equal(t, 26, generator.Clues[m.difficulty], "height %d: clicking Hard", h)
	}
}

func TestModernSplashGrowsWithTerminal(t *testing.T) {
	m := newModern(t, 60, 24)
	small := m.pickLogo()
	m.Update(tea.WindowSizeMsg{Width: 140, Height: 60})
	assert.Greater(t, m.pickLogo().w, small.w, "logo tile at 140x60 is not bigger than at 60x24")
}

func TestModernLoadClickOnLaterPage(t *testing.T) {
	m := newModern(t, 100, 24)
	for _, n := range []string{"g1", "g2", "g3", "g4", "g5", "g6", "g7", "g8"} {
		require.NoError(t, m.st.Save(context.Background(), store.Game{Name: n, Givens: sudoku.Classic(), Current: sudoku.Classic()}))
	}
	m.openLoad()
	m.loadSel = len(m.saves) - 1
	show(m)
	require.NotZero(t, m.loadL.Paginator.Page, "test needs the selection on a later page")
	want := m.saves[m.loadSel].Name
	click(t, m, want)
	require.NotNil(t, m.prog)
	require.NotNil(t, m.prog.loaded)
	assert.Equal(t, want, m.prog.loaded.Name)
}

func TestModernLoadClickOnPageDots(t *testing.T) {
	m := newModern(t, 100, 24)
	for _, n := range []string{"g1", "g2", "g3", "g4", "g5", "g6", "g7", "g8"} {
		require.NoError(t, m.st.Save(context.Background(), store.Game{Name: n, Givens: sudoku.Classic(), Current: sudoku.Classic()}))
	}
	m.openLoad()
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	click(t, m, "•")
	assert.Nil(t, m.prog, "clicking the page dots started a load")
}

func TestModernHeaderKeepsChipsWhole(t *testing.T) {
	m := newModern(t, 60, 24)
	m.activateMenu(0)
	m.screen = screenWin
	head := show(m)[0]
	assert.Contains(t, head, "00:00")
	assert.Contains(t, head, "Solved! enter: new")
}
