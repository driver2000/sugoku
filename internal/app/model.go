package app

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"
	"time"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/anim"
	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	"charm.land/bubbles/v2/progress"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/driver2000/sugoku/internal/generator"
	"github.com/driver2000/sugoku/internal/solver"
	"github.com/driver2000/sugoku/internal/store"
	"github.com/driver2000/sugoku/internal/sudoku"
)

type screen uint8

const (
	screenSplash screen = iota
	screenMenu
	screenDifficulty
	screenLoad
	screenEditor
	screenPlay
	screenWin
)

type dialogKind uint8

const (
	dlgNone dialogKind = iota
	dlgRestart
	dlgLeave
	dlgSave
)

type originKind uint8

const (
	originClassic originKind = iota
	originRandom
	originCustom
)

const (
	progressSteps = 40
	progressStep  = 35 * time.Millisecond
	solveFrame    = time.Second / 30
	minWidth      = 60
	minHeight     = 24
)

var menuItems = []string{"Classic puzzle", "Random puzzle", "Create your own", "Load game", "Quit"}

type (
	splashDoneMsg struct{}
	clockMsg      struct{ gen int }
	solveMsg      struct{ gen int }
	progressMsg   struct{ gen int }
)

// progressJob is the saving/loading bar shown for a moment after a save or load.
type progressJob struct {
	title  string
	done   string // toast shown when the bar is full
	step   int
	loaded *store.Game // set for loads, applied when the bar is full
}

// Model is the Bubble Tea model of the whole program.
type Model struct {
	ui            *bloom.Root
	st            *store.Store
	rng           *rand.Rand
	exportDir     string
	width, height int
	screen        screen
	quit          bool

	menuSel, diffSel, loadSel int
	saves                     []store.Summary

	origin     originKind
	difficulty generator.Difficulty
	g          game
	editor     game

	replay   *replay
	solveGen int
	clockGen int
	progGen  int
	prog     *progressJob

	dlg     dialogKind
	dlgP    anim.Presence
	input   textinput.Model
	inputEr string
	replace string // taken save name the player already chose to overwrite

	splash    anim.Presence
	toast     anim.Presence
	toastText string
	shake     anim.Value
	shakePos  sudoku.Pos
	burst     anim.Value
	burstSeed uint32

	onBackground        func(dark bool)
	menuL, diffL, loadL list.Model // modern UI lists
	spin                spinner.Model
	rowH                int // lines per row of the list on screen

	modern     bool
	enter      anim.Value // 0 to 1 whenever the modern UI changes screen
	prevScreen screen

	keys     keyMap
	help     help.Model
	showHelp bool
	bar      progress.Model
}

// New builds the model. st must be open for the whole life of the program.
func New(st *store.Store) *Model {
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	in := textinput.New()
	in.SetVirtualCursor(true)
	in.CharLimit = 32
	in.Prompt = "> "
	return &Model{
		ui:        bloom.New(),
		st:        st,
		rng:       rand.New(rand.NewPCG(uint64(time.Now().UnixNano()), 0x5d)),
		exportDir: dir,
		dlgP:      anim.NewPresence(anim.Duration(180 * time.Millisecond)),
		splash:    anim.NewPresence(anim.Duration(1400*time.Millisecond), anim.Ease(anim.OutCubic)),
		toast:     anim.NewPresence(),
		shake:     anim.NewValue(1, anim.Duration(450*time.Millisecond), anim.Ease(anim.Linear)),
		burst:     anim.NewValue(1, anim.Duration(1800*time.Millisecond), anim.Ease(anim.Linear)),
		enter:     anim.NewValue(1, anim.Duration(500*time.Millisecond), anim.Ease(anim.OutCubic)),
		input:     in,
		keys:      newKeyMap(),
		help:      help.New(),
		bar:       progress.New(progress.WithWidth(40)),
		menuL:     newList(false),
		diffL:     newList(false),
		loadL:     newList(true),
		spin:      spinner.New(spinner.WithSpinner(spinner.MiniDot)),
		editor:    newGame(sudoku.Grid{}),
	}
}

// OnBackground sets what to do when the terminal reports whether its
// background is dark, such as picking a matching theme.
func (m *Model) OnBackground(f func(dark bool)) { m.onBackground = f }

// SetModern chooses the modern interface over the classic one.
func (m *Model) SetModern(on bool) { m.modern = on }

// Quit reports whether the player chose to leave the program.
func (m *Model) Quit() bool { return m.quit }

// Init implements tea.Model.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		m.ui.Init(),
		m.splash.Show(),
		tea.Tick(2200*time.Millisecond, func(time.Time) tea.Msg { return splashDoneMsg{} }),
	)
}

// Update implements tea.Model.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.BackgroundColorMsg:
		if m.onBackground != nil {
			m.onBackground(msg.IsDark())
		}
	case tea.KeyPressMsg:
		cmds = append(cmds, m.handleKey(msg))
	case splashDoneMsg:
		if m.screen == screenSplash {
			m.screen = screenMenu
		}
	case clockMsg:
		if msg.gen == m.clockGen && m.clockRuns() {
			if !m.clockPaused() {
				m.g.elapsed += time.Second
			}
			cmds = append(cmds, m.clockTick())
		}
	case solveMsg:
		cmds = append(cmds, m.solveFrame(msg))
	case progressMsg:
		cmds = append(cmds, m.progressFrame(msg))
	case spinner.TickMsg:
		var c tea.Cmd
		if m.spin, c = m.spin.Update(msg); m.prog != nil {
			cmds = append(cmds, c)
		}
	default:
		if m.dlg == dlgSave && m.dlgP.Shown() {
			var c tea.Cmd
			m.input, c = m.input.Update(msg)
			cmds = append(cmds, c)
		}
	}
	if m.screen != m.prevScreen {
		m.prevScreen = m.screen
		if m.modern && m.screen != screenWin && m.screen != screenSplash {
			cmds = append(cmds, m.enter.Play(0, 1))
		}
	}
	cmds = append(
		cmds,
		m.ui.Update(msg),
		anim.Update(msg, &m.splash, &m.dlgP, &m.toast, &m.shake, &m.burst, &m.enter),
	)
	return m, tea.Batch(cmds...)
}

func (m *Model) clockRuns() bool {
	return m.screen == screenPlay && !m.g.auto && m.replay == nil
}

// clockPaused reports whether a prompt or the save bar is covering the board.
func (m *Model) clockPaused() bool { return m.dlgP.Shown() || m.prog != nil }

func (m *Model) clockTick() tea.Cmd {
	gen := m.clockGen
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return clockMsg{gen} })
}

// startClock invalidates older clock ticks and starts a fresh one.
func (m *Model) startClock() tea.Cmd {
	m.clockGen++
	return m.clockTick()
}

func (m *Model) notify(text string) tea.Cmd {
	m.toastText = text
	return m.toast.ShowFor(2500 * time.Millisecond)
}

// --- keys -------------------------------------------------------------

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	s := msg.String()
	if s == "ctrl+c" {
		m.quit = true
		return tea.Quit
	}
	if m.prog != nil {
		return nil
	}
	if m.dlgP.Shown() {
		return m.dialogKey(msg)
	}
	switch m.screen {
	case screenSplash:
		m.screen = screenMenu
	case screenMenu:
		return m.menuKey(s)
	case screenDifficulty:
		return m.difficultyKey(s)
	case screenLoad:
		return m.loadKey(s)
	case screenEditor:
		return m.editorKey(msg)
	case screenPlay:
		return m.playKey(msg)
	case screenWin:
		switch s {
		case "enter":
			return m.newGameAgain()
		case "esc":
			m.screen = screenMenu
		}
	}
	return nil
}

// listKey moves sel through n items with wraparound and reports whether s was a move key.
func listKey(s string, sel *int, n int) bool {
	switch s {
	case "up", "k":
		*sel = (*sel + n - 1) % n
	case "down", "j":
		*sel = (*sel + 1) % n
	default:
		return false
	}
	return true
}

func (m *Model) menuKey(s string) tea.Cmd {
	if listKey(s, &m.menuSel, len(menuItems)) {
		return nil
	}
	switch s {
	case "enter":
		return m.activateMenu(m.menuSel)
	case "q":
		m.quit = true
		return tea.Quit
	}
	return nil
}

func (m *Model) activateMenu(i int) tea.Cmd {
	m.menuSel = i
	switch i {
	case 0:
		m.origin = originClassic
		return m.startPlay(newGame(sudoku.Classic()))
	case 1:
		m.screen = screenDifficulty
	case 2:
		m.editor = newGame(sudoku.Grid{})
		m.screen = screenEditor
	case 3:
		return m.openLoad()
	case 4:
		m.quit = true
		return tea.Quit
	}
	return nil
}

func (m *Model) difficultyKey(s string) tea.Cmd {
	if listKey(s, &m.diffSel, len(generator.Difficulties)) {
		return nil
	}
	switch s {
	case "enter":
		return m.activateDifficulty(m.diffSel)
	case "esc":
		m.screen = screenMenu
	}
	return nil
}

func (m *Model) activateDifficulty(i int) tea.Cmd {
	m.diffSel = i
	m.origin = originRandom
	m.difficulty = generator.Difficulties[i]
	return m.startRandom()
}

// startRandom starts a new puzzle of m.difficulty.
func (m *Model) startRandom() tea.Cmd {
	g, err := generator.Generate(m.rng, m.difficulty)
	if err != nil {
		return m.notify(err.Error())
	}
	return m.startPlay(newGame(g))
}

// newGameAgain starts another game like the one just finished.
func (m *Model) newGameAgain() tea.Cmd {
	if m.origin == originRandom {
		return m.startRandom()
	}
	m.g.Restart()
	m.g.saved = m.g.cur
	m.screen = screenPlay
	return m.startClock()
}

func (m *Model) startPlay(g game) tea.Cmd {
	m.g = g
	m.replay = nil
	m.screen = screenPlay
	return m.startClock()
}

func (m *Model) editorKey(msg tea.KeyPressMsg) tea.Cmd {
	s := msg.String()
	e := &m.editor
	switch {
	case key.Matches(msg, m.keys.Up):
		e.Move(-1, 0)
	case key.Matches(msg, m.keys.Down):
		e.Move(1, 0)
	case key.Matches(msg, m.keys.Left):
		e.Move(0, -1)
	case key.Matches(msg, m.keys.Right):
		e.Move(0, 1)
	case key.Matches(msg, m.keys.Digit):
		e.cur[e.sel] = s[0] - '0'
	case key.Matches(msg, m.keys.Clear):
		e.cur[e.sel] = 0
	case s == "esc":
		m.screen = screenMenu
	case s == "enter":
		return m.finishEditor()
	}
	return nil
}

func (m *Model) finishEditor() tea.Cmd {
	g := m.editor.cur
	switch {
	case g.Full():
		return m.notify("Leave some cells empty")
	case !g.Valid():
		return m.notify("Conflicting digits")
	case solver.Count(g, 1) == 0:
		return m.notify("This puzzle has no solution")
	}
	m.origin = originCustom
	return m.startPlay(newGame(g))
}

func (m *Model) playKey(msg tea.KeyPressMsg) tea.Cmd {
	if m.replay != nil {
		return m.replayKey(msg.String())
	}
	g := &m.g
	s := msg.String()
	switch {
	case key.Matches(msg, m.keys.Up):
		g.Move(-1, 0)
	case key.Matches(msg, m.keys.Down):
		g.Move(1, 0)
	case key.Matches(msg, m.keys.Left):
		g.Move(0, -1)
	case key.Matches(msg, m.keys.Right):
		g.Move(0, 1)
	case key.Matches(msg, m.keys.Digit):
		return m.place(s[0] - '0')
	case key.Matches(msg, m.keys.Clear):
		return m.clear()
	case key.Matches(msg, m.keys.Assist):
		g.assist = !g.assist
	case key.Matches(msg, m.keys.Help):
		m.showHelp = !m.showHelp
	case key.Matches(msg, m.keys.Solve):
		return m.startSolve()
	case key.Matches(msg, m.keys.Restart):
		return m.openDialog(dlgRestart)
	case key.Matches(msg, m.keys.Save):
		return m.openSave()
	case key.Matches(msg, m.keys.Menu):
		return m.leave()
	}
	return nil
}

func (m *Model) place(v uint8) tea.Cmd {
	g := &m.g
	if g.Given(g.sel) {
		return m.rejectGiven()
	}
	if !g.Place(v) {
		return nil
	}
	if g.Solved() && !g.auto {
		return m.win()
	}
	return nil
}

func (m *Model) clear() tea.Cmd {
	if m.g.Given(m.g.sel) {
		return m.rejectGiven()
	}
	m.g.Clear()
	return nil
}

func (m *Model) rejectGiven() tea.Cmd {
	m.shakePos = m.g.sel
	return m.shake.Play(0, 1)
}

func (m *Model) win() tea.Cmd {
	m.screen = screenWin
	m.burstSeed++
	return tea.Batch(
		m.notify("Solved in "+fmtDuration(m.g.elapsed)+"!"),
		m.burst.Play(0, 1),
	)
}

func (m *Model) leave() tea.Cmd {
	if m.g.Dirty() {
		return m.openDialog(dlgLeave)
	}
	m.screen = screenMenu
	return nil
}

// --- solve animation --------------------------------------------------

func (m *Model) startSolve() tea.Cmd {
	if m.g.auto {
		return nil
	}
	r, err := newReplay(m.g.cur)
	if err != nil {
		return m.notify("No solution found")
	}
	m.replay = r
	return m.solveTick()
}

func (m *Model) solveTick() tea.Cmd {
	m.solveGen++
	gen := m.solveGen
	return tea.Tick(solveFrame, func(time.Time) tea.Msg { return solveMsg{gen} })
}

func (m *Model) replayKey(s string) tea.Cmd {
	r := m.replay
	switch s {
	case "+", "=":
		r.faster()
	case "-", "_":
		r.slower()
	case "enter", "esc":
		m.finishSolve()
	}
	return nil
}

func (m *Model) solveFrame(msg solveMsg) tea.Cmd {
	if m.replay == nil || msg.gen != m.solveGen {
		return nil
	}
	m.replay.advance(&m.g.cur)
	if m.replay.done() {
		m.finishSolve()
		return nil
	}
	return m.solveTick()
}

func (m *Model) finishSolve() {
	m.g.machine = m.replay.finish(&m.g.cur)
	m.g.auto = true
	m.replay = nil
	m.solveGen++
}

// --- dialogs ----------------------------------------------------------

func (m *Model) openDialog(k dialogKind) tea.Cmd {
	m.dlg = k
	return m.dlgP.Show()
}

func (m *Model) closeDialog() tea.Cmd { return m.dlgP.Hide() }

func (m *Model) openSave() tea.Cmd {
	m.input.SetValue(m.g.name)
	m.input.CursorEnd()
	m.inputEr, m.replace = "", ""
	return tea.Batch(m.openDialog(dlgSave), m.input.Focus())
}

func (m *Model) dialogKey(msg tea.KeyPressMsg) tea.Cmd {
	s := msg.String()
	if m.dlg == dlgSave {
		switch s {
		case "esc":
			return m.closeDialog()
		case "enter":
			return m.submitSave()
		}
		var c tea.Cmd
		m.input, c = m.input.Update(msg)
		m.inputEr, m.replace = "", ""
		return c
	}
	switch s {
	case "y", "enter":
		return m.confirmDialog()
	case "n", "esc":
		return m.closeDialog()
	}
	return nil
}

func (m *Model) confirmDialog() tea.Cmd {
	close := m.closeDialog()
	switch m.dlg {
	case dlgRestart:
		m.g.Restart()
		m.replay = nil
		return tea.Batch(close, m.startClock())
	case dlgLeave:
		m.screen = screenMenu
	}
	return close
}

func (m *Model) submitSave() tea.Cmd {
	name := strings.TrimSpace(m.input.Value())
	if err := store.ValidName(name); err != nil {
		m.inputEr = err.Error()
		return nil
	}
	// Saving again under this game's own name is the normal case; any other
	// existing save is only replaced on a second enter.
	if name != m.g.name && name != m.replace {
		if _, err := m.st.Load(context.Background(), name); !errors.Is(err, store.ErrNotFound) {
			m.inputEr, m.replace = "Name already used: enter again to replace it", name
			return nil
		}
	}
	err := m.st.Save(context.Background(), store.Game{
		Name: name, Givens: m.g.givens, Current: m.g.cur, Elapsed: m.g.elapsed,
	})
	if err != nil {
		m.inputEr = err.Error()
		return nil
	}
	m.g.MarkSaved(name)
	m.input.Blur()
	return tea.Batch(m.closeDialog(), m.startProgress(&progressJob{title: "Saving...", done: "Game saved!"}))
}

// --- progress bar -----------------------------------------------------

func (m *Model) startProgress(j *progressJob) tea.Cmd {
	m.prog = j
	if m.modern {
		return tea.Batch(m.progressTick(), m.spin.Tick)
	}
	return m.progressTick()
}

func (m *Model) progressTick() tea.Cmd {
	m.progGen++
	gen := m.progGen
	return tea.Tick(progressStep, func(time.Time) tea.Msg { return progressMsg{gen} })
}

func (m *Model) progressFrame(msg progressMsg) tea.Cmd {
	j := m.prog
	if j == nil || msg.gen != m.progGen {
		return nil
	}
	j.step++
	if j.step < progressSteps {
		return m.progressTick()
	}
	m.prog = nil
	var cmds []tea.Cmd
	if l := j.loaded; l != nil {
		g := newGame(l.Givens)
		g.cur, g.saved, g.elapsed, g.name = l.Current, l.Current, l.Elapsed, l.Name
		// A full board can only have been saved after the machine solved it.
		if g.auto = g.cur.Solved(); g.auto {
			for p, v := range g.givens {
				if v == 0 {
					g.machine[p] = g.cur[p]
				}
			}
		}
		m.origin = originCustom
		cmds = append(cmds, m.startPlay(g))
	}
	cmds = append(cmds, m.notify(j.done))
	return tea.Batch(cmds...)
}

// --- loading and exporting -------------------------------------------

func (m *Model) openLoad() tea.Cmd {
	saves, err := m.st.List(context.Background())
	if err != nil {
		return m.notify(err.Error())
	}
	m.saves, m.loadSel = saves, 0
	m.screen = screenLoad
	return nil
}

func (m *Model) loadKey(s string) tea.Cmd {
	if len(m.saves) > 0 && listKey(s, &m.loadSel, len(m.saves)) {
		return nil
	}
	switch s {
	case "enter":
		return m.loadSelected()
	case "e":
		return m.exportSelected()
	case "esc":
		m.screen = screenMenu
	}
	return nil
}

func (m *Model) loadSelected() tea.Cmd {
	if len(m.saves) == 0 {
		return nil
	}
	g, err := m.st.Load(context.Background(), m.saves[m.loadSel].Name)
	if err != nil {
		return m.notify(err.Error())
	}
	return m.startProgress(&progressJob{title: "Loading...", done: "Game loaded!", loaded: &g})
}

func (m *Model) exportSelected() tea.Cmd {
	if len(m.saves) == 0 {
		return nil
	}
	path, err := m.st.Export(context.Background(), m.saves[m.loadSel].Name, m.exportDir)
	if err != nil {
		return m.notify(err.Error())
	}
	return m.notify("Exported to " + path)
}

// summaryLine formats one row of the load list.
func summaryLine(s store.Summary) string {
	return fmt.Sprintf("%-32s %2d clues  %s  %s", s.Name, s.Clues,
		fmtDuration(s.Elapsed), s.SavedAt.Format("2006-01-02 15:04"))
}
