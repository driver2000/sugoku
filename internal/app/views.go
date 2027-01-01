package app

import (
	"fmt"
	"image"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"

	"github.com/driver2000/sugoku/internal/generator"
	"github.com/driver2000/sugoku/internal/solver"
	"github.com/driver2000/sugoku/internal/sudoku"
)

// logo is the splash art of the original game.
var logo = []string{
	" SSSS U   U DDD    OOO  K    K U   U",
	"S     U   U D  D  O   O K   K  U   U",
	"S     U   U D   D O   O K  K   U   U",
	" SSS  U   U D   D O   O KKK    U   U",
	"    S U   U D   D O   O K  K   U   U",
	"    S U   U D  D  O   O K   K  U   U",
	"SSSS   UUU  DDD    OOO  K    K  UUU ",
}

var (
	boardID  = bloom.NewID("board")
	dialogID = bloom.NewID("dialog")
	cellIDs  = func() (ids [81]bloom.ID) {
		base := bloom.NewID("cell")
		for i := range ids {
			ids[i] = base.Sub(i)
		}
		return
	}()
)

// View implements tea.Model.
func (m *Model) View() tea.View {
	v := m.ui.ViewSize(m.width, m.height, bloom.MinSize(minWidth, minHeight, m.layout()))
	v.AltScreen = true
	return v
}

func (m *Model) layout() bloom.Child {
	var base bloom.Child
	switch {
	case m.modern:
		m.syncLists()
		base = m.modernScreen()
	case m.screen == screenSplash:
		base = m.splashView()
	case m.screen == screenMenu:
		base = m.menuView()
	case m.screen == screenDifficulty:
		base = m.difficultyView()
	case m.screen == screenLoad:
		base = m.loadView()
	case m.screen == screenEditor:
		base = m.editorView()
	default:
		base = m.playView()
	}
	if m.burst.Animating() {
		if r, ok := m.ui.Frame().Rect(boardID); ok {
			base = bloom.Transition(m.burst.Float(), base, fx.Burst{
				At:    image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2),
				Count: 90,
				Seed:  m.burstSeed,
			})
		}
	}

	var layers []bloom.LayerNode
	if m.dlgP.Visible() {
		layers = append(layers, bloom.Layer(m.dialogView()).
			ID(dialogID).
			Modal().
			On(on.ClickOutside(m.closeDialog)).
			Backdrop(fx.Dim{Amount: 0.6}).
			Presence(m.dlgP, fx.Fade{}))
	}
	if m.prog != nil {
		layers = append(layers, bloom.Layer(m.progressLayer()).Modal().Backdrop(fx.Dim{Amount: 0.6}))
	}
	if m.toast.Visible() {
		layers = append(layers, bloom.Layer(bloom.Box(styleToast, bloom.Text(m.toastText).Style(styleOK))).
			Anchor(bloom.Center, bloom.Start).
			Margin(1).
			Presence(m.toast, fx.Slide{From: bloom.Top}))
	}
	return bloom.Overlay(base, layers...)
}

// --- screens ----------------------------------------------------------

func logoView() bloom.Child {
	rows := make([]bloom.Child, len(logo))
	for i, l := range logo {
		rows[i] = bloom.Text(l).Style(styleLogo).NoWrap()
	}
	return bloom.Column(rows...)
}

func (m *Model) splashView() bloom.Child {
	return bloom.Centered(bloom.Column(
		bloom.Present(m.splash, logoView(), fx.Slide{From: bloom.Left}),
		bloom.Text(" "),
		bloom.Text("press any key").Style(styleMuted),
	).Align(bloom.Center))
}

// choiceList renders a vertical list of selectable items.
func choiceList(items []string, sel int, pick func(i int) tea.Cmd) bloom.Child {
	rows := make([]bloom.Child, len(items))
	for i, it := range items {
		st := styleItem
		if i == sel {
			st = styleItemSel
		}
		rows[i] = bloom.Text(it).Style(st).HoverStyle(styleItemHover).NoWrap().
			On(on.Click(func() tea.Cmd { return pick(i) }))
	}
	return bloom.Column(rows...).Align(bloom.Center)
}

func (m *Model) menuView() bloom.Child {
	return bloom.Centered(bloom.Column(
		logoView(),
		bloom.Text(" "),
		choiceList(menuItems, m.menuSel, m.activateMenu),
		bloom.Text(" "),
		bloom.Text("↑/↓ choose · enter select · q quit").Style(styleMuted),
	).Align(bloom.Center))
}

func (m *Model) difficultyView() bloom.Child {
	items := make([]string, len(generator.Difficulties))
	for i, d := range generator.Difficulties {
		items[i] = fmt.Sprintf("%-7s %d clues", d, generator.Clues[d])
	}
	return bloom.Centered(bloom.Column(
		bloom.Text("Random puzzle").Style(styleTitle),
		bloom.Text(" "),
		choiceList(items, m.diffSel, m.activateDifficulty),
		bloom.Text(" "),
		bloom.Text("enter select · esc back").Style(styleMuted),
	).Align(bloom.Center))
}

func (m *Model) loadView() bloom.Child {
	var body bloom.Child = bloom.Text("No saved games").Style(styleMuted)
	if len(m.saves) > 0 {
		body = bloom.List(len(m.saves), func(i int) bloom.Child {
			st := styleItem
			if i == m.loadSel {
				st = styleItemSel
			}
			return bloom.Text(summaryLine(m.saves[i])).Style(st).HoverStyle(styleItemHover).NoWrap().
				On(on.Click(func() tea.Cmd { m.loadSel = i; return m.loadSelected() }))
		}).Keep(m.loadSel)
	}
	export := bloom.Text("[e] Export").Style(styleButton).HoverStyle(styleButtonHover).
		On(on.Click(m.exportSelected))
	return bloom.Column(
		bloom.Text(" Load game").Style(styleTitle),
		bloom.Fill(bloom.Box(styleBoard, body)),
		bloom.Row(
			bloom.Text(" enter load · esc back ").Style(styleMuted),
			export,
		),
	)
}

func (m *Model) editorView() bloom.Child {
	e := &m.editor
	spec := boardSpec{cur: e.cur, givens: e.cur, sel: e.sel, onClick: func(p sudoku.Pos) { e.Select(p) }}
	return bloom.Column(
		bloom.Text(" Create your own puzzle").Style(styleTitle),
		bloom.Fill(bloom.Centered(m.board(spec))),
		bloom.Text(" 1-9 digit · 0 clear · enter play · esc menu ").Style(styleMuted).Truncate(),
	)
}

func (m *Model) playSpec() boardSpec {
	g := &m.g
	spec := boardSpec{
		cur: g.cur, givens: g.givens, machine: g.machine, sel: g.sel,
		onClick: func(p sudoku.Pos) {
			if m.replay == nil && m.screen == screenPlay {
				g.Select(p)
			}
		},
	}
	if g.assist {
		for _, p := range g.Conflicts() {
			spec.conflict[p] = true
		}
	}
	if m.replay != nil {
		spec.flash = &m.replay.flash
		spec.kind = &m.replay.kind
	}
	return spec
}

func (m *Model) playView() bloom.Child {
	g := &m.g
	spec := m.playSpec()

	status := fmt.Sprintf(" %s  ·  %d/81", fmtDuration(g.elapsed), g.cur.Clues())
	if st := m.playState(); st != "" {
		status += "  ·  " + st
	}
	if g.name != "" {
		status += "  ·  " + g.name
	}

	helpText := m.help.ShortHelpView(m.keys.ShortHelp())
	if m.showHelp {
		helpText = m.help.FullHelpView(m.keys.FullHelp())
	}
	return bloom.Column(
		bloom.Text(" SUGOKU").Style(styleTitle),
		bloom.Text(status).Style(styleLine).Truncate(),
		bloom.Fill(bloom.Centered(m.board(spec))),
		bloom.Auto(bloom.Text(helpText).Trusted()).Collapsible(1),
	)
}

// playState names what is special about the play screen right now, "" when
// nothing is. Both interfaces show it next to the timer.
func (m *Model) playState() string {
	short := m.width < 100 // the long hints would squeeze the timer
	switch {
	case m.replay != nil && short:
		return fmt.Sprintf("Solving %d/%d", m.replay.speed+1, len(speeds))
	case m.replay != nil:
		return fmt.Sprintf("Solving… speed %d/%d (+/- speed, enter skip)", m.replay.speed+1, len(speeds))
	case m.screen == screenWin && short:
		return "Solved! enter: new"
	case m.screen == screenWin:
		return "Solved! enter: new game · esc: menu"
	case m.g.auto:
		return "Solved by the machine"
	case m.g.assist:
		return "conflicts: on"
	}
	return ""
}

// --- board ------------------------------------------------------------

// boardSpec is everything the board renderer needs.
type boardSpec struct {
	cur, givens, machine sudoku.Grid
	conflict             [81]bool
	sel                  sudoku.Pos
	flash                *[81]uint8
	kind                 *[81]solver.Kind
	onClick              func(sudoku.Pos)
	alt                  bool // shade every other box
}

// cellSize is the size of one board cell in terminal columns and rows. The
// width must be odd so the digit sits in the middle.
type cellSize struct{ w, h int }

// classicCell is the board of the classic interface.
var classicCell = cellSize{3, 1}

// width and height are those of the whole board, lines included.
func (c cellSize) width() int  { return 9*c.w + 4 }
func (c cellSize) height() int { return 9*c.h + 4 }

// rule draws one horizontal line of the board's frame.
func rule(l, mid, r, fill string, c cellSize) string {
	seg := strings.Repeat(fill, 3*c.w)
	return l + seg + mid + seg + mid + seg + r
}

func (m *Model) board(s boardSpec) bloom.Child { return m.boardSized(s, classicCell) }

func (m *Model) boardSized(s boardSpec, size cellSize) bloom.Child {
	selDigit := s.cur[s.sel]
	line := func(t string) bloom.Child { return bloom.Text(t).Style(styleLine).NoWrap() }
	bar := line(strings.Repeat("┃\n", size.h-1) + "┃")
	var rows []bloom.Child
	for r := range 9 {
		switch r {
		case 0:
			rows = append(rows, line(rule("┏", "┳", "┓", "━", size)))
		case 3, 6:
			rows = append(rows, line(rule("┣", "╋", "┫", "━", size)))
		}
		cells := make([]bloom.Child, 0, 13)
		for c := range 9 {
			if c%3 == 0 {
				cells = append(cells, bloom.Fixed(1, bar))
			}
			p := sudoku.PosOf(r, c)
			cells = append(cells, bloom.Fixed(size.w, m.cell(s, p, selDigit, size)))
		}
		cells = append(cells, bloom.Fixed(1, bar))
		rows = append(rows, bloom.Row(cells...))
	}
	rows = append(rows, line(rule("┗", "┻", "┛", "━", size)))
	return bloom.Box(styleBoard, bloom.Fixed(size.width(), bloom.Column(rows...))).ID(boardID)
}

func (m *Model) cell(s boardSpec, p sudoku.Pos, selDigit uint8, size cellSize) bloom.Child {
	cv := cellView{
		digit:    s.cur[p],
		given:    s.givens[p] != 0,
		machine:  s.machine[p] != 0,
		conflict: s.conflict[p],
		selected: p == s.sel,
		peer:     p != s.sel && sudoku.Peers(p, s.sel),
		same:     selDigit != 0 && s.cur[p] == selDigit,
		alt:      s.alt && (p.Row()/3+p.Col()/3)%2 == 1,
	}
	if s.flash != nil && s.flash[p] > 0 {
		cv.flash = 1
		if s.kind[p] == solver.Unplace {
			cv.flash = 2
		}
	}
	var n bloom.Child = bloom.Text(cv.block(size.w, size.h)).Style(cv.style()).NoWrap().ID(cellIDs[p]).
		On(on.Click(func() tea.Cmd { s.onClick(p); return nil }))
	if m.shake.Animating() && p == m.shakePos && m.screen == screenPlay {
		n = bloom.Transition(m.shake.Float(), n, fx.Shake{Amount: 1, Times: 3})
	}
	return n
}

// --- dialogs and progress ---------------------------------------------

func button(label string, fn func() tea.Cmd) bloom.Child {
	return bloom.Text(label).Style(styleButton).HoverStyle(styleButtonHover).On(on.Click(fn))
}

func (m *Model) dialogView() bloom.Child {
	var title, body string
	switch m.dlg {
	case dlgRestart:
		title, body = "Restart?", "Go back to the puzzle as it was at the start."
	case dlgLeave:
		title, body = "Leave game?", "The board has changes since the last save."
	case dlgSave:
		return bloom.Box(styleDialog, bloom.Column(
			bloom.Text("Save game").Style(styleTitle),
			bloom.Text("Name (letters, digits, - or _):").Style(styleMuted),
			bloom.Text(m.input.View()).Trusted(),
			bloom.Text(m.inputEr).Style(styleError),
			bloom.Row(
				button("Save (enter)", m.submitSave), bloom.Text("  "),
				button("Cancel (esc)", m.closeDialog),
			),
		))
	}
	return bloom.Box(styleDialog, bloom.Column(
		bloom.Text(title).Style(styleTitle),
		bloom.Text(body),
		bloom.Text(" "),
		bloom.Row(
			button("Yes (y)", m.confirmDialog), bloom.Text("  "),
			button("No (n)", m.closeDialog),
		),
	))
}

func (m *Model) progressLayer() bloom.Child {
	if m.modern {
		return m.spinnerView()
	}
	return m.progressView()
}

func (m *Model) progressView() bloom.Child {
	j := m.prog
	return bloom.Box(styleDialog, bloom.Column(
		bloom.Text(j.title).Style(styleTitle),
		bloom.Text(m.bar.ViewAs(float64(j.step)/progressSteps)).Trusted(),
	))
}
