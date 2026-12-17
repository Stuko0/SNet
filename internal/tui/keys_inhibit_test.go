package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Stuko0/SNet/internal/tui/views"
)

func keyRunes(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func updateM(m Model, msg tea.Msg) (Model, tea.Cmd) {
	next, cmd := m.Update(msg)
	return next.(Model), cmd
}

func TestTypingRInFilterDoesNotTriggerGlobalRefresh(t *testing.T) {
	m := NewModel()
	m.activeTab = 2
	m.saved.SetStateIdle()
	m.saved, _ = m.saved.Update(keyRunes("/"))
	if !m.saved.AcceptsText() {
		t.Fatal("filter not active after /")
	}

	m, _ = updateM(m, keyRunes("r"))

	if got := m.saved.FilterValue(); got != "r" {
		t.Fatalf("the 'r' did not reach the filter: value=%q", got)
	}
}

func TestRefreshStillWorksOutsideText(t *testing.T) {
	m := NewModel()
	m.activeTab = 2

	_, cmd := updateM(m, keyRunes("r"))
	if cmd == nil {
		t.Fatal("r should produce a RefreshMsg outside write mode")
	}
	msg := cmd()
	if _, ok := msg.(views.RefreshMsg); !ok {
		t.Fatalf("expected RefreshMsg, got %T", msg)
	}
}
