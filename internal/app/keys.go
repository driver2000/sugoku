package app

import (
	"charm.land/bubbles/v2/key"
)

// keyMap lists the play-screen bindings; it also feeds the help footer.
type keyMap struct {
	Up, Down, Left, Right key.Binding
	Digit, Clear          key.Binding
	Assist, Solve         key.Binding
	Restart, Save, Menu   key.Binding
	Help                  key.Binding
}

func newKeyMap() keyMap {
	return keyMap{
		Up:      key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
		Down:    key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
		Left:    key.NewBinding(key.WithKeys("left", "h"), key.WithHelp("←/h", "left")),
		Right:   key.NewBinding(key.WithKeys("right", "l"), key.WithHelp("→/l", "right")),
		Digit:   key.NewBinding(key.WithKeys("1", "2", "3", "4", "5", "6", "7", "8", "9"), key.WithHelp("1-9", "place")),
		Clear:   key.NewBinding(key.WithKeys("0", "backspace", "delete"), key.WithHelp("0/⌫", "clear")),
		Assist:  key.NewBinding(key.WithKeys("c"), key.WithHelp("c", "conflicts")),
		Solve:   key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "solve")),
		Restart: key.NewBinding(key.WithKeys("r"), key.WithHelp("r", "restart")),
		Save:    key.NewBinding(key.WithKeys("ctrl+s"), key.WithHelp("ctrl+s", "save")),
		Menu:    key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "menu")),
		Help:    key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "more")),
	}
}

// ShortHelp implements help.KeyMap.
func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Digit, k.Clear, k.Solve, k.Save, k.Menu, k.Help}
}

// FullHelp implements help.KeyMap.
func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Left, k.Right},
		{k.Digit, k.Clear, k.Assist},
		{k.Solve, k.Restart, k.Save},
		{k.Menu, k.Help},
	}
}
