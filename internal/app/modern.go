package app

import (
	"fmt"
	"image/color"
	"strings"

	"bloomfx.dev/bloom"
	"bloomfx.dev/bloom/fx"
	"bloomfx.dev/bloom/on"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/driver2000/sugoku/internal/generator"
	"github.com/driver2000/sugoku/internal/sudoku"
)

// The modern interface: same game, same keys, drawn larger and with more motion.

var (
	spinFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	// emblem is the digits of the logo's tiles.
	emblem = [9]uint8{5, 3, 7, 6, 9, 1, 2, 8, 4}
	// cellSizes are the board sizes the modern interface picks from, biggest first.
	cellSizes = []cellSize{{9, 5}, {7, 3}, {5, 3}, {5, 2}, classicCell}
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

// modernLogo is a 3x3 emblem of digit tiles that light up one by one as t
// goes from 0 to 1, above the wordmark.
func modernLogo(t float64) bloom.Child {
	palette := []color.Color{colAccent, colMachine, colWarn, colSuccess, colError}
	rows := make([]bloom.Child, 3)
	for r := range rows {
		tiles := make([]bloom.Child, 3)
		for c := range tiles {
			i := r*3 + c
			txt, st := " · ", lipgloss.NewStyle().Foreground(colMuted)
			if t >= float64(i+1)/9 {
				txt = fmt.Sprintf(" %d ", emblem[i])
				st = lipgloss.NewStyle().Bold(true).Foreground(colDark).Background(palette[(i*2)%len(palette)])
			}
			tiles[c] = bloom.Text(txt).Style(st).NoWrap()
		}
		rows[r] = bloom.Row(tiles...).Gap(1)
	}
	return bloom.Column(
		bloom.Column(rows...),
		bloom.Text(" "),
		bloom.Text("S U G O K U").Style(styleLogo).NoWrap(),
		bloom.Text("sudoku for the terminal").Style(styleMuted).NoWrap(),
	).Align(bloom.Center)
}

func (m *Model) modernSplash() bloom.Child {
	return bloom.Centered(bloom.Column(
		modernLogo(m.splash.Progress()),
		bloom.Text(" "),
		bloom.Text("press any key").Style(styleMuted),
	).Align(bloom.Center))
}

// --- menus ------------------------------------------------------------

type menuEntry struct{ icon, label, hint string }

// modernList draws entries as cards whose width follows the terminal: bordered
// when there is room for the height, plain rows otherwise.
func (m *Model) modernList(items []menuEntry, sel int, pick func(int) tea.Cmd) bloom.Child {
	width := min(max(m.width-8, 30), 46)
	boxed := m.height >= 32
	inner := width - 2
	if boxed {
		inner -= 2
	}
	rows := make([]bloom.Child, len(items))
	for i, it := range items {
		hint := it.hint
		if width < 40 {
			hint = ""
		}
		left := it.icon + "  " + it.label
		gap := max(inner-lipgloss.Width(left)-lipgloss.Width(hint), 1)
		txt := bloom.Text(left + strings.Repeat(" ", gap) + hint).NoWrap()
		click := on.Click(func() tea.Cmd { return pick(i) })
		switch {
		case boxed && i == sel:
			rows[i] = bloom.Box(styleCardSel, txt).On(click)
		case boxed:
			rows[i] = bloom.Box(styleCard, txt).On(click).HoverStyle(styleCardSel)
		case i == sel:
			rows[i] = txt.Style(styleCardRowSel).On(click)
		default:
			rows[i] = txt.Style(styleCardRow).HoverStyle(styleItemHover).On(click)
		}
	}
	return bloom.Column(rows...).Align(bloom.Center)
}

func (m *Model) modernMenu() bloom.Child {
	items := make([]menuEntry, len(menuItems))
	for i, l := range menuItems {
		items[i] = menuEntry{menuMeta[i].icon, l, menuMeta[i].hint}
	}
	list := m.modernList(items, m.menuSel, m.activateMenu)
	help := bloom.Text("↑/↓ choose · enter select · q quit").Style(styleMuted)
	logo := modernLogo(1)
	if m.width >= 96 {
		return bloom.Centered(bloom.Row(
			logo,
			bloom.Text("        "),
			bloom.Column(list, bloom.Text(" "), help).Align(bloom.Center),
		).Align(bloom.Center))
	}
	return bloom.Centered(bloom.Column(logo, bloom.Text(" "), list, bloom.Text(" "), help).Align(bloom.Center))
}

func (m *Model) modernDifficulty() bloom.Child {
	items := make([]menuEntry, len(generator.Difficulties))
	for i, d := range generator.Difficulties {
		items[i] = menuEntry{levelIcons[i], d.String(), fmt.Sprintf("%d clues", d.Clues())}
	}
	return bloom.Centered(bloom.Column(
		bloom.Text("Random puzzle").Style(styleTitle),
		bloom.Text(" "),
		m.modernList(items, m.diffSel, m.activateDifficulty),
		bloom.Text(" "),
		bloom.Text("enter select · esc back").Style(styleMuted),
	).Align(bloom.Center))
}

func (m *Model) modernLoad() bloom.Child {
	return bloom.Column(
		m.modernHeader(bloom.Text("Load game").Style(styleChipHot)),
		bloom.Fill(bloom.Box(styleCard, m.loadBody())),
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
	switch {
	case m.replay != nil:
		chips = append(chips, chip(fmt.Sprintf("Solving… speed %d/%d (+/- speed, enter skip)", m.replay.speed+1, len(speeds)), styleChipHot))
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

// spinnerView is the save/load indicator: a braille spinner that turns while
// the fixed-length progress steps count up.
func (m *Model) spinnerView() bloom.Child {
	j := m.prog
	return bloom.Box(styleDialog, bloom.Row(
		bloom.Text(spinFrames[j.step/2%len(spinFrames)]).Style(styleLogo),
		bloom.Text("  "),
		bloom.Text(strings.TrimRight(j.title, ".")+"…").Style(styleTitle),
	))
}
