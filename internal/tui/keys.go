package tui

import (
	"github.com/charmbracelet/bubbles/key"

	"github.com/Stuko0/SNet/internal/i18n"
)

type KeyMap struct {
	Quit     key.Binding
	Help     key.Binding
	Refresh  key.Binding
	Tab      key.Binding
	ShiftTab key.Binding
	Enter    key.Binding
	Escape   key.Binding
	Up       key.Binding
	Down     key.Binding
	Delete   key.Binding
	Edit     key.Binding
	New      key.Binding
	Back     key.Binding
}

var Keys = KeyMap{
	Quit: key.NewBinding(
		key.WithKeys("ctrl+q", "q"),
		key.WithHelp("Ctrl+q", i18n.T("Salir")),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", i18n.T("Help")),
	),
	Refresh: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", i18n.T("Refresh")),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("Tab", i18n.T("Next tab")),
	),
	ShiftTab: key.NewBinding(
		key.WithKeys("shift+tab"),
		key.WithHelp("Shift+Tab", i18n.T("Previous tab")),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("Enter", i18n.T("Select")),
	),
	Escape: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("Esc", i18n.T("Back")),
	),
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", i18n.T("Up")),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", i18n.T("Down")),
	),
	Delete: key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", i18n.T("Delete")),
	),
	Edit: key.NewBinding(
		key.WithKeys("e"),
		key.WithHelp("e", i18n.T("Edit")),
	),
	New: key.NewBinding(
		key.WithKeys("ctrl+n"),
		key.WithHelp("Ctrl+n", i18n.T("New")),
	),
	Back: key.NewBinding(
		key.WithKeys("esc", "backspace"),
		key.WithHelp("Esc", i18n.T("Cancel")),
	),
}

func (k KeyMap) FullHelp() []key.Binding {
	return []key.Binding{
		k.Tab, k.ShiftTab, k.Enter, k.Escape,
		k.Up, k.Down, k.Refresh,
		k.Delete, k.Edit, k.New,
		k.Help, k.Quit,
	}
}
