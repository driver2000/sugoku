package app

import (
	"fmt"
	"image/color"
	"time"

	"charm.land/lipgloss/v2"
)

// The single palette. Every style in the program is derived from it.
var (
	colAccent  color.Color = lipgloss.Color("#7aa2f7") // player digits
	colGiven   color.Color = lipgloss.Color("#e0def4")
	colMachine color.Color = lipgloss.Color("#c4a7e7") // solved by the machine
	colError   color.Color = lipgloss.Color("#eb6f92")
	colSuccess color.Color = lipgloss.Color("#9ccfd8")
	colWarn    color.Color = lipgloss.Color("#f6c177")
	colMuted   color.Color = lipgloss.Color("#6e6a86")
	colLine    color.Color = lipgloss.Color("#908caa")
	colDark    color.Color = lipgloss.Color("#191724")
	colPeer    color.Color = lipgloss.Color("#26233a")
	colSame    color.Color = lipgloss.Color("#403d52")
)

var (
	styleTitle = lipgloss.NewStyle().Bold(true).Foreground(colWarn)
	styleLogo  = lipgloss.NewStyle().Bold(true).Foreground(colAccent)
	styleMuted = lipgloss.NewStyle().Foreground(colMuted)
	styleLine  = lipgloss.NewStyle().Foreground(colLine)
	styleError = lipgloss.NewStyle().Foreground(colError)
	styleOK    = lipgloss.NewStyle().Foreground(colSuccess).Bold(true)

	styleItem      = lipgloss.NewStyle().Padding(0, 2)
	styleItemSel   = styleItem.Foreground(colDark).Background(colWarn).Bold(true)
	styleItemHover = styleItem.Foreground(colDark).Background(colMuted)

	styleButton      = lipgloss.NewStyle().Padding(0, 1).Foreground(colDark).Background(colLine)
	styleButtonHover = styleButton.Background(colWarn)

	styleDialog = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colWarn).
			Padding(1, 3)
	styleToast = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colSuccess).
			Padding(0, 2)
	styleBoard = lipgloss.NewStyle()

	styleCell        = lipgloss.NewStyle().Align(lipgloss.Center)
	styleCellEmpty   = styleCell.Foreground(colMuted)
	styleCellGiven   = styleCell.Foreground(colGiven).Bold(true)
	styleCellUser    = styleCell.Foreground(colAccent)
	styleCellMachine = styleCell.Foreground(colMachine)
)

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
}

func (c cellView) text() string {
	if c.digit == 0 {
		return " · "
	}
	return fmt.Sprintf(" %d ", c.digit)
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
