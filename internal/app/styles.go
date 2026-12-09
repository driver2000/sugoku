package app

import (
	"fmt"
	"image/color"
	"strconv"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	tint "github.com/lrstanley/bubbletint/v2"
)

// The palette and the styles derived from it; SetTheme fills them in.
var (
	colAccent, colGiven, colMachine, colError, colSuccess         color.Color
	colWarn, colMuted, colLine, colDark, colPeer, colSame, colAlt color.Color

	styleTitle, styleLogo, styleMuted, styleLine, styleError, styleOK lipgloss.Style
	styleItem, styleItemSel, styleItemHover                           lipgloss.Style
	styleButton, styleButtonHover, styleDialog, styleToast            lipgloss.Style
	styleCell, styleCellEmpty, styleCellGiven                         lipgloss.Style
	styleCellUser, styleCellMachine, styleBoard                       lipgloss.Style
	styleChip, styleChipHot, styleCard, styleCardSel                  lipgloss.Style
	styleCardRow, styleCardRowSel                                     lipgloss.Style
)

func init() { SetTheme(tint.TintCatppuccinMocha) }

// SetTheme makes every color in the program come from tint t. Call it before
// the model is created.
func SetTheme(t *tint.Tint) {
	shade := tint.Lighten
	if !t.Dark {
		shade = tint.Darken
	}
	colAccent, colGiven, colMachine = t.Blue, t.Fg, t.Purple
	colError, colSuccess, colWarn = t.Red, t.Cyan, t.Yellow
	colMuted, colLine, colDark = t.BrightBlack, t.White, t.Bg
	colPeer, colSame, colAlt = shade(t.Bg, 0.05), shade(t.Bg, 0.12), shade(t.Bg, 0.025)

	styleTitle = lipgloss.NewStyle().Bold(true).Foreground(colWarn)
	styleLogo = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	styleMuted = lipgloss.NewStyle().Foreground(colMuted)
	styleLine = lipgloss.NewStyle().Foreground(colLine)
	styleError = lipgloss.NewStyle().Foreground(colError)
	styleOK = lipgloss.NewStyle().Foreground(colSuccess).Bold(true)

	styleItem = lipgloss.NewStyle().Padding(0, 2)
	styleItemSel = styleItem.Foreground(colDark).Background(colWarn).Bold(true)
	styleItemHover = styleItem.Foreground(colDark).Background(colMuted)

	styleButton = lipgloss.NewStyle().Padding(0, 1).Foreground(colDark).Background(colLine)
	styleButtonHover = styleButton.Background(colWarn)

	styleDialog = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colWarn).Padding(1, 3)
	styleToast = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colSuccess).Padding(0, 2)

	styleBoard = lipgloss.NewStyle()
	styleCell = lipgloss.NewStyle().Align(lipgloss.Center)
	styleCellEmpty = styleCell.Foreground(colMuted)
	styleCellGiven = styleCell.Foreground(colGiven).Bold(true)
	styleCellUser = styleCell.Foreground(colAccent)
	styleCellMachine = styleCell.Foreground(colMachine)

	styleChip = lipgloss.NewStyle().Padding(0, 1).Foreground(colGiven).Background(colSame)
	styleChipHot = styleChip.Foreground(colDark).Background(colWarn).Bold(true)
	styleCard = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colMuted).Padding(0, 1)
	styleCardSel = styleCard.BorderForeground(colWarn).Bold(true)
	styleCardRow = lipgloss.NewStyle().Padding(0, 1)
	styleCardRowSel = styleCardRow.Foreground(colDark).Background(colWarn).Bold(true)
}

// cellView says how one cell must be drawn.
type cellView struct {
	digit    uint8
	given    bool
	machine  bool
	conflict bool
	selected bool
	peer     bool // shares row, column or box with the selection
	same     bool // same digit as the selection
	flash    int  // 0 none, 1 placed by the solver, 2 removed by the solver
	alt      bool // in a box drawn with the alternate background
}

// block is the cell's text: w columns by h rows, the digit in the middle.
// w must be odd.
func (c cellView) block(w, h int) string {
	d := "·"
	if c.digit != 0 {
		d = strconv.Itoa(int(c.digit))
	}
	lines := make([]string, h)
	for i := range lines {
		lines[i] = strings.Repeat(" ", w)
	}
	pad := strings.Repeat(" ", w/2)
	lines[(h-1)/2] = pad + d + pad
	return strings.Join(lines, "\n")
}

func (c cellView) style() lipgloss.Style {
	var s lipgloss.Style
	switch {
	case c.digit == 0:
		s = styleCellEmpty
	case c.given:
		s = styleCellGiven
	case c.machine:
		s = styleCellMachine
	default:
		s = styleCellUser
	}
	switch {
	case c.flash == 1:
		return s.Foreground(colDark).Background(colAccent)
	case c.flash == 2:
		return s.Foreground(colDark).Background(colError)
	case c.selected:
		return s.Foreground(colDark).Background(colWarn).Bold(true)
	case c.conflict:
		s = s.Foreground(colError).Bold(true)
	}
	switch {
	case c.same:
		return s.Background(colSame)
	case c.peer:
		return s.Background(colPeer)
	case c.alt:
		return s.Background(colAlt)
	}
	return s
}

// fmtDuration renders d as mm:ss (or h:mm:ss from one hour).
func fmtDuration(d time.Duration) string {
	s := int(d.Round(time.Second) / time.Second)
	if s >= 3600 {
		return fmt.Sprintf("%d:%02d:%02d", s/3600, s/60%60, s%60)
	}
	return fmt.Sprintf("%02d:%02d", s/60, s%60)
}
