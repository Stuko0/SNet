package views

import (
	"fmt"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Stuko0/SNet/internal/network"

	"github.com/Stuko0/SNet/internal/i18n"
)

func connsDePrueba() []network.Connection {
	return []network.Connection{
		{Name: "Zeta", Type: "wifi", Device: "wlan0"},
		{Name: "alfa", Type: "ethernet", Device: "enp0s3"},
		{Name: "Beta:5G", Type: "wifi", Device: "wlan0", Active: true},
		{Name: "tailscale0", Type: "tun", Device: "tailscale0"},
	}
}

func savedListo() SavedModel {
	m := NewSaved()
	m.state = savedIdle
	m.conns = connsDePrueba()
	return m.rebuildTable()
}

func typeText(m SavedModel, text string) SavedModel {
	for _, r := range text {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	return m
}

func TestFilterOpensWithSlash(t *testing.T) {
	m := savedListo()
	if m.filter.active {
		t.Fatal("el buscador no should estar abierto al start")
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	if !m.filter.active {
		t.Error("'/' should openItem el buscador")
	}
}

func TestFilterReducesRows(t *testing.T) {
	m := savedListo()
	total := m.visibleConnections()
	if total != 4 {
		t.Fatalf("without filter there should be 4, shown %d", total)
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = typeText(m, "wifi")

	if got := m.visibleConnections(); got != 2 {
		t.Errorf("con 'wifi' expected 2 matches, got %d (%v)", got, m.keyByRow)
	}
	for _, n := range m.keyByRow {
		if n != "Zeta" && n != "Beta:5G" {
			t.Errorf("%q appears, which should not match 'wifi'", n)
		}
	}
}

func TestFilterIsCaseInsensitive(t *testing.T) {
	m := savedListo()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = typeText(m, "ALFA")
	if got := m.visibleConnections(); got != 1 {
		t.Errorf("'ALFA' should matchear 'alfa', there are %d", got)
	}
	if len(m.keyByRow) > 0 && m.keyByRow[0] != "alfa" {
		t.Errorf("coincidencia = %q, expected alfa", m.keyByRow[0])
	}
}

func TestFilterMatchesByDevice(t *testing.T) {
	m := savedListo()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = typeText(m, "enp0s3")
	if got := m.visibleConnections(); got != 1 {
		t.Errorf("'enp0s3' should matchear 1, there are %d", got)
	}
}

func TestFilterWithColonDoesNotBreak(t *testing.T) {
	m := savedListo()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = typeText(m, "beta:5g")
	if got := m.visibleConnections(); got != 1 {
		t.Fatalf("'beta:5g' should matchear 1, there are %d (%v)", got, m.keyByRow)
	}
	if m.keyByRow[0] != "Beta:5G" {
		t.Errorf("coincidencia = %q, expected Beta:5G", m.keyByRow[0])
	}
}

func TestFilterEnterKeepsEscClears(t *testing.T) {
	m := savedListo()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = typeText(m, "wifi")

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.filter.active {
		t.Error("Enter should closeItem el input")
	}
	if got := m.visibleConnections(); got != 2 {
		t.Errorf("Enter should keep the filter (2), there are %d", got)
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.filter.active {
		t.Error("Esc should closeItem el input")
	}
	if got := m.visibleConnections(); got != 4 {
		t.Errorf("Esc should clear the filter (4), there are %d", got)
	}
}

func TestFilterCapturesShortcutKeys(t *testing.T) {
	m := savedListo()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})

	for _, r := range []rune{'d', 'e', 'r'} {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}

	if m.state != savedIdle {
		t.Errorf("state = %v; 'd' opened the delete dialog instead of typing", m.state)
	}
	if got := m.filter.input.Value(); got != "der" {
		t.Errorf("input has %q, expected 'der'", got)
	}
}

func TestSortCyclesAndSortsByName(t *testing.T) {
	m := savedListo()

	if m.keyByRow[0] != "Zeta" {
		t.Errorf("natural sort should start with Zeta, starts with %q", m.keyByRow[0])
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	if m.sortMode != sortName {
		t.Fatalf("'s' should move to ordenNombre, current value is %v", m.sortMode)
	}

	esperado := []string{"alfa", "Beta:5G", "tailscale0", "Zeta"}
	for i, want := range esperado {
		if i < len(m.keyByRow) && m.keyByRow[i] != want {
			t.Errorf("ordenNombre[%d] = %q, expected %q", i, m.keyByRow[i], want)
		}
	}
}

func TestSortStatusPutsActiveFirst(t *testing.T) {
	m := savedListo()

	for i := 0; i < 3; i++ {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	}
	if m.sortMode != sortStatus {
		t.Fatalf("sort = %v, expected sortStatus", m.sortMode)
	}
	if len(m.keyByRow) == 0 || m.keyByRow[0] != "Beta:5G" {
		t.Errorf("the active one (Beta:5G) should come first, list: %v", m.keyByRow)
	}
}

func TestSortCyclesFull(t *testing.T) {
	m := savedListo()
	for i := 0; i < 4; i++ {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	}
	if m.sortMode != sortNatural {
		t.Errorf("after 4 changes it should return to natural, current value is %v", m.sortMode)
	}
}

func TestRefreshPreservesFilter(t *testing.T) {
	m := savedListo()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = typeText(m, "wifi")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	m, _ = m.Update(connListMsg{conns: connsDePrueba()})

	if got := m.visibleConnections(); got != 2 {
		t.Errorf("refresh lost the filter: there are %d, expected 2", got)
	}
}

func TestFilterNoMatchesDiffersFromEmptyList(t *testing.T) {
	m := savedListo()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = typeText(m, "zzzz-nonexistent")

	if got := m.visibleConnections(); got != 0 {
		t.Fatalf("expected 0 coincidencias, there are %d", got)
	}
	v := m.View()
	if !contains(v, i18n.T("No connections match the search")) {
		t.Error("should warn that the filter does not match, not that there are no connections")
	}
	if contains(v, "No saved connections") {
		t.Error("should not say there are no connections when there are some, only filtered")
	}
}

func TestIndicatorDoesNotStickToCount(t *testing.T) {
	m := savedListo()
	m.sortMode = sortType

	v := m.View()
	if contains(v, "connectionsorden") {
		t.Error("sort indicator stuck to the count without a separator")
	}
	if !contains(v, fmt.Sprintf("  %d connections · sort: %s", 4, i18n.T("type"))) {
		t.Errorf("expected sort indicator in the view")
	}
}

func TestSortIndicatorOnlyWhenNotNatural(t *testing.T) {
	m := savedListo()
	if v := m.View(); contains(v, "sort:") {
		t.Error("with natural sort the criterion should not be shown")
	}
}

func TestGetSelectedNameUsesFilteredRow(t *testing.T) {
	m := savedListo()
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'/'}})
	m = typeText(m, "tailscale")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if got := m.getSelectedName(); got != "tailscale0" {
		t.Errorf("getSelectedName() = %q, expected tailscale0", got)
	}
}
