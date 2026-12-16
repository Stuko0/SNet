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

func TestEscribirREnFiltroNoDisparaRefreshGlobal(t *testing.T) {
	m := NewModel()
	m.activeTab = 2
	m.saved.SetEstadoIdle()
	m.saved, _ = m.saved.Update(keyRunes("/"))
	if !m.saved.AceptaTexto() {
		t.Fatal("filtro no activo tras /")
	}

	m, _ = updateM(m, keyRunes("r"))

	if got := m.saved.FiltroValor(); got != "r" {
		t.Fatalf("la 'r' no llegó al filtro: valor=%q", got)
	}
}

func TestRefreshSigueFuncionandoFueraDeTexto(t *testing.T) {
	m := NewModel()
	m.activeTab = 2

	_, cmd := updateM(m, keyRunes("r"))
	if cmd == nil {
		t.Fatal("la 'r' debería producir un RefreshMsg fuera de modo escritura")
	}
	msg := cmd()
	if _, ok := msg.(views.RefreshMsg); !ok {
		t.Fatalf("se esperaba RefreshMsg, se obtuvo %T", msg)
	}
}
