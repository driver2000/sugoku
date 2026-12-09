package app

import (
	"fmt"
	"image/color"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/on"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/driver2000/sugoku/internal/generator"
	"github.com/driver2000/sugoku/internal/sudoku"
)

// The modern interface: same game, same keys, drawn larger and with more motion.

var (
	// emblem is the digits of the logo's tiles.
	emblem = [9]uint8{5, 3, 7, 6, 9, 1, 2, 8, 4}
	// cellSizes are the board sizes the modern interface picks from, biggest first.
	// A cell is about twice as wide as it is tall in columns, so it looks square.
	cellSizes = []cellSize{{11, 5}, {9, 4}, {7, 3}, {5, 2}, classicCell}
	menuMeta  = [...]struct{ icon, hint string }{
		{"◆", "the original"}, {"✦", "pick a level"}, {"✎", "enter your own"}, {"▤", "continue later"}, {"✕", "q"},
	}
	levelIcons = [...]string{"◔", "◑", "◕", "●"}
)

// pickCell returns the biggest cell size whose board fits w by h columns and rows.
func pickCell(w, h int) cellSize {
	for _, c := range cellSizes {
		if c.width() <= w && c.height() <= h {
			return c
		}
	}
	return classicCell
}

func (m *Model) modernScreen() bloom.Child {
	var c bloom.Child
	switch m.screen {
	case screenSplash:
		return m.modernSplash()
	case screenMenu:
		c = m.modernMenu()
	case screenDifficulty:
		c = m.modernDifficulty()
	case screenLoad:
		c = m.modernLoad()
	case screenEditor:
		c = m.modernEditor()
	case screenWin:
		return m.modernPlay()
	default:
		c = m.modernPlay()
	}
	return bloom.Transition(m.enter.Float(), c, m.enterFx())
}

func (m *Model) enterFx() fx.Effect {
	if m.screen == screenPlay {
		return fx.Unfold{}
	}
	return fx.Wave{From: bloom.Left}
}

// --- logo and splash --------------------------------------------------

// logoSizes are the tile sizes of the splash logo, biggest first. Like the
// board's cells they are about twice as wide as they are tall in columns.
var logoSizes = []cellSize{{15, 7}, {13, 6}, {11, 5}, {9, 4}, {7, 3}, {5, 2}, classicCell}

// logoGaps are the columns between tiles and the rows between tile rows.
func logoGaps(t cellSize) (x, y int) {
	if t.h == 1 {
		return 1, 0
	}
	return 2, 1
}

// logoHeight is the rows the logo, its wordmark and the line below take.
func logoHeight(t cellSize) int {
	_, gy := logoGaps(t)
	return 3*t.h + 2*gy + 4
}

// pickLogo returns the biggest tile size whose logo fits the terminal.
func (m *Model) pickLogo() cellSize {
	for _, t := range logoSizes {
		gx, _ := logoGaps(t)
		if 3*t.w+2*gx <= m.width-4 && logoHeight(t)+3 <= m.height {
			return t
		}
	}
	return classicCell
}

// modernLogo is a 3x3 emblem of digit tiles that light up one by one as t
// goes from 0 to 1, above the wordmark.
func modernLogo(t float64, size cellSize) bloom.Child {
	palette := []color.Color{colAccent, colMachine, colWarn, colSuccess, colError}
	gx, gy := logoGaps(size)
	rows := make([]bloom.Child, 3)
	for r := range rows {
		tiles := make([]bloom.Child, 3)
		for c := range tiles {
			i := r*3 + c
			cv, st := cellView{}, lipgloss.NewStyle().Foreground(colMuted)
			if t >= float64(i+1)/9 {
				cv.digit = emblem[i]
				st = lipgloss.NewStyle().Bold(true).Foreground(colDark).Background(palette[(i*2)%len(palette)])
			}
			tiles[c] = bloom.Text(cv.block(size.w, size.h)).Style(st).NoWrap()
		}
		rows[r] = bloom.Row(tiles...).Gap(gx)
	}
	word := strings.Join(strings.Split("SUGOKU", ""), strings.Repeat(" ", 1+size.h/2))
	return bloom.Column(
		bloom.Column(rows...).Gap(gy),
		bloom.Text(" "),
		bloom.Text(word).Style(styleLogo).NoWrap(),
		bloom.Text("sudoku for the terminal").Style(styleMuted).NoWrap(),
	).Align(bloom.Center)
}

func (m *Model) modernSplash() bloom.Child {
	return bloom.Centered(bloom.Column(
		modernLogo(m.splash.Progress(), m.pickLogo()),
		bloom.Text(" "),
		bloom.Text("press any key").Style(styleMuted),
	).Align(bloom.Center))
}

// --- menus ------------------------------------------------------------

// entry is one row of a bubbles list.
type entry struct{ title, desc string }

func (e entry) Title() string       { return e.title }
func (e entry) Description() string { return e.desc }
func (e entry) FilterValue() string { return e.title }

// listDelegate is the bubbles default delegate in the theme's colors.
func listDelegate(withDesc bool) list.DefaultDelegate {
	d := list.NewDefaultDelegate()
	d.ShowDescription = withDesc
	if !withDesc {
		d.SetSpacing(0)
	}
	d.Styles.NormalTitle = lipgloss.NewStyle().Foreground(colGiven).Padding(0, 0, 0, 2)
	d.Styles.NormalDesc = d.Styles.NormalTitle.Foreground(colMuted)
	d.Styles.SelectedTitle = lipgloss.NewStyle().
		Border(lipgloss.ThickBorder(), false, false, false, true).
		BorderForeground(colWarn).Foreground(colWarn).Bold(true).Padding(0, 0, 0, 1)
	d.Styles.SelectedDesc = d.Styles.SelectedTitle.Foreground(colLine).Bold(false)
	return d
}

// newList makes a bubbles list that only draws items; the model's own keys
// move the selection.
func newList(paginate bool) list.Model {
	l := list.New(nil, listDelegate(true), 0, 0)
	l.SetShowTitle(false)
	l.SetShowStatusBar(false)
	l.SetShowHelp(false)
	l.SetShowFilter(false)
	l.SetShowPagination(paginate)
	l.SetFilteringEnabled(false)
	return l
}

func (m *Model) menuWidth() int { return min(max(m.width-8, 30), 46) }

// fit gives l the items, the selection and a size that follows the terminal.
func (m *Model) fit(l *list.Model, items []entry, sel, width, height int, withDesc bool) {
	l.SetDelegate(listDelegate(withDesc))
	m.rowH = 1
	if withDesc {
		m.rowH = 3 // title, description, spacing
	}
	its := make([]list.Item, len(items))
	for i, e := range items {
		its[i] = e
	}
	l.SetItems(its)
	l.SetSize(width, height)
	l.Select(sel)
}

// syncLists prepares the list of the current screen for drawing.
func (m *Model) syncLists() {
	roomy := m.height >= 32 // room for a description under each title
	rows := 1
	if roomy {
		rows = 3
	}
	switch m.screen {
	case screenMenu:
		items := make([]entry, len(menuItems))
		for i, label := range menuItems {
			items[i] = entry{menuMeta[i].icon + "  " + label, menuMeta[i].hint}
		}
		m.fit(&m.menuL, items, m.menuSel, m.menuWidth(), len(items)*rows, roomy)
	case screenDifficulty:
		items := make([]entry, len(generator.Difficulties))
		for i, d := range generator.Difficulties {
			items[i] = entry{levelIcons[i] + "  " + d.String(), fmt.Sprintf("%d clues", d.Clues())}
		}
		m.fit(&m.diffL, items, m.diffSel, m.menuWidth(), len(items)*rows, roomy)
	case screenLoad:
		items := make([]entry, len(m.saves))
		for i, s := range m.saves {
			items[i] = entry{s.Name, fmt.Sprintf("%d clues · %s · %s", s.Clues, fmtDuration(s.Elapsed), s.SavedAt.Format("2006-01-02 15:04"))}
		}
		m.fit(&m.loadL, items, m.loadSel, min(m.width-4, 72), max(m.height-5, 3), true)
	}
	m.spin.Style = lipgloss.NewStyle().Foreground(colAccent)
}

// listView draws l and makes its rows clickable and the wheel move *sel.
// Rows are rowH lines tall, and l's page decides which item the first row is.
func (m *Model) listView(l *list.Model, n int, sel *int, pick func(int) tea.Cmd) bloom.Child {
	click := on.ClickAt(func(e on.Event) tea.Cmd {
		row := e.Y / m.rowH
		if row >= l.Paginator.ItemsOnPage(n) { // the page dots or padding
			return nil
		}
		return pick(l.Paginator.Page*l.Paginator.PerPage + row)
	})
	wheel := on.Scroll(func(_, dy int) tea.Cmd {
		*sel = min(max(*sel+dy, 0), n-1)
		return nil
	})
	return bloom.Text(l.View()).Trusted().On(click, wheel)
}

func (m *Model) modernMenu() bloom.Child {
	lv := m.listView(&m.menuL, len(menuItems), &m.menuSel, m.activateMenu)
	help := bloom.Text("↑/↓ choose · enter select · q quit").Style(styleMuted)
	logo := modernLogo(1, classicCell)
	if m.width >= 96 {
		return bloom.Centered(bloom.Row(
			logo,
			bloom.Text("        "),
			bloom.Column(lv, bloom.Text(" "), help),
		).Align(bloom.Center))
	}
	return bloom.Centered(bloom.Column(logo, bloom.Text(" "), lv, bloom.Text(" "), help).Align(bloom.Center))
}

func (m *Model) modernDifficulty() bloom.Child {
	return bloom.Centered(bloom.Column(
		bloom.Text("Random puzzle").Style(styleTitle),
		bloom.Text(" "),
		m.listView(&m.diffL, len(generator.Difficulties), &m.diffSel, m.activateDifficulty),
		bloom.Text(" "),
		bloom.Text("enter select · esc back").Style(styleMuted),
	).Align(bloom.Center))
}

func (m *Model) modernLoad() bloom.Child {
	var body bloom.Child = bloom.Text("No saved games").Style(styleMuted)
	if len(m.saves) > 0 {
		body = m.listView(&m.loadL, len(m.saves), &m.loadSel, func(i int) tea.Cmd { m.loadSel = i; return m.loadSelected() })
	}
	return bloom.Column(
		m.modernHeader(bloom.Text("Load game").Style(styleChipHot)),
		bloom.Fill(bloom.Centered(body)),
		bloom.Row(
			bloom.Text(" enter load · esc back ").Style(styleMuted),
			bloom.Text("[e] Export").Style(styleButton).HoverStyle(styleButtonHover).On(on.Click(m.exportSelected)),
		),
	)
}

// --- play and editor --------------------------------------------------

// modernHeader is the wordmark with chips on its right and a rule below.
func (m *Model) modernHeader(chips ...bloom.Child) bloom.Child {
	row := []bloom.Child{bloom.Text(" S U G O K U ").Style(styleLogo).NoWrap(), bloom.Grow(1, bloom.Text(" "))}
	row = append(row, chips...)
	return bloom.Column(
		bloom.Row(row...).Gap(1),
		bloom.Text(strings.Repeat("─", max(m.width, 1))).Style(styleLine).Truncate(),
	)
}

func chip(text string, st lipgloss.Style) bloom.Child { return bloom.Text(text).Style(st).NoWrap() }

// boardArea is the room the board has between the header and the footer.
func (m *Model) boardArea(footer int) (w, h int) { return m.width - 2, m.height - 2 - footer }

func (m *Model) modernPlay() bloom.Child {
	g := &m.g
	spec := m.playSpec()
	spec.alt = true

	chips := []bloom.Child{
		chip(fmtDuration(g.elapsed), styleChip),
		chip(fmt.Sprintf("%d/81", g.cur.Clues()), styleChip),
	}
	narrow := m.width < 100 // the long hints would squeeze the timer and clue chips
	switch {
	case m.replay != nil && narrow:
		chips = append(chips, chip(fmt.Sprintf("Solving %d/%d", m.replay.speed+1, len(speeds)), styleChipHot))
	case m.replay != nil:
		chips = append(chips, chip(fmt.Sprintf("Solving… speed %d/%d (+/- speed, enter skip)", m.replay.speed+1, len(speeds)), styleChipHot))
	case m.screen == screenWin && narrow:
		chips = append(chips, chip("Solved! enter: new", styleChipHot))
	case m.screen == screenWin:
		chips = append(chips, chip("Solved! enter: new game · esc: menu", styleChipHot))
	case g.auto:
		chips = append(chips, chip("Solved by the machine", styleChipHot))
	case g.assist:
		chips = append(chips, chip("conflicts", styleChipHot))
	}
	if g.name != "" {
		chips = append(chips, chip(g.name, styleChip))
	}

	helpText, footer := m.help.ShortHelpView(m.keys.ShortHelp()), 1
	if m.showHelp {
		helpText, footer = m.help.FullHelpView(m.keys.FullHelp()), 5
	}
	w, h := m.boardArea(footer)
	return bloom.Column(
		m.modernHeader(chips...),
		bloom.Fill(bloom.Centered(m.boardSized(spec, pickCell(w, h)))),
		bloom.Auto(bloom.Text(helpText).Trusted()).Collapsible(1),
	)
}

func (m *Model) modernEditor() bloom.Child {
	e := &m.editor
	spec := boardSpec{cur: e.cur, givens: e.cur, sel: e.sel, alt: true, onClick: func(p sudoku.Pos) { e.Select(p) }}
	w, h := m.boardArea(1)
	return bloom.Column(
		m.modernHeader(chip("Create your own puzzle", styleChipHot)),
		bloom.Fill(bloom.Centered(m.boardSized(spec, pickCell(w, h)))),
		bloom.Text(" 1-9 digit · 0 clear · enter play · esc menu ").Style(styleMuted).Truncate(),
	)
}

// spinnerView is the save/load indicator, a bubbles spinner.
func (m *Model) spinnerView() bloom.Child {
	return bloom.Box(styleDialog, bloom.Row(
		bloom.Text(m.spin.View()).Trusted(),
		bloom.Text("  "),
		bloom.Text(strings.TrimRight(m.prog.title, ".")+"…").Style(styleTitle),
	))
}
