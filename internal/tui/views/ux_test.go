package views

import (
	"github.com/Stuko0/SNet/internal/i18n"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Stuko0/SNet/internal/network"
)

func TestTypingPasswordWithRDoesNotTriggerRefresh(t *testing.T) {
	m := NewWifiList()
	m.state = wifiIdle
	m.networks = []network.WiFiNetwork{{SSID: "Casa", Security: "WPA2"}}
	m.table = buildTable(m.networks)

	var cmd tea.Cmd
	m, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if cmd != nil {
		t.Log("enter launched direct connection command (known network)")
	}
	if m.state != wifiPasswordState {
		t.Fatalf("state = %v, expected wifiPasswordState", m.state)
	}

	for _, r := range "roberto" {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}

	if m.state != wifiPasswordState {
		t.Fatalf("r changed state to %v; should stay in wifiPasswordState", m.state)
	}
	if got := m.password.Value(); got != "roberto" {
		t.Fatalf("captured password = %q, expected roberto", got)
	}
}

func TestPasswordEscReturnsToIdle(t *testing.T) {
	m := NewWifiList()
	m.state = wifiPasswordState
	m.password.Focus()
	m.password.SetValue("secreto")

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.state != wifiIdle {
		t.Fatalf("state = %v, expected wifiIdle", m.state)
	}
	if m.password.Value() != "" {
		t.Errorf("password should be cleared on cancel")
	}
}

func TestPasswordPanelSurvivesKeys(t *testing.T) {
	m := NewSaved()
	m.state = savedIdle
	conns := []network.Connection{{Name: "Casa", Type: "wifi"}}
	m.conns = conns
	m.table, m.keyByRow = buildConnTable(conns)

	m, _ = m.Update(connActionMsg{action: "password", name: "Casa", pwd: strings.Repeat("a", 63)})
	if m.state != savedShowingPwd {
		t.Fatalf("state = %v, expected savedShowingPwd", m.state)
	}

	for _, r := range []rune{'y', 'r', 'q'} {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		if m.state != savedShowingPwd {
			t.Fatalf("the key %q closed the panel (state %v)", string(r), m.state)
		}
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.state != savedIdle {
		t.Fatalf("Esc should closeItem el panel, state = %v", m.state)
	}
}

func TestSavedEmptyStateDoesNotBreak(t *testing.T) {
	m := NewSaved()
	m.state = savedIdle
	m.table, m.keyByRow = buildConnTable(nil)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})

	v := m.View()
	if v == "" {
		t.Fatal("View() is empty")
	}
	if !strings.Contains(v, i18n.T("No saved connections")) {
		t.Error("missing empty-state message")
	}

	for _, line := range strings.Split(v, "\n") {
		if w := visibleWidth(line); w > innerWidth+1 {
			t.Errorf("line of %d columns overflows the panel of %d: %q", w, innerWidth, line)
		}
	}
}

func TestPanelPasswordNoDesborda(t *testing.T) {
	m := NewSaved()
	m.state = savedIdle
	conns := []network.Connection{{Name: "UnaRedConNombreBastanteLargoParaProbar", Type: "wifi"}}
	m.conns = conns
	m.table, m.keyByRow = buildConnTable(conns)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m, _ = m.Update(connActionMsg{action: "password", pwd: strings.Repeat("a", 63)})

	for _, line := range strings.Split(m.View(), "\n") {
		if w := visibleWidth(line); w > innerWidth+1 {
			t.Errorf("line of %d columns overflows the panel of %d: %q", w, innerWidth, line)
		}
	}
}

func TestVPNCreationAdvancesWithEnterAndConfirms(t *testing.T) {
	m := NewVPNList()
	m.state = vpnAddType
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'o'}})
	if m.state != vpnAddConfig {
		t.Fatalf("state = %v, expected vpnAddConfig", m.state)
	}

	m.addName.SetValue("oficina")
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.state == vpnDone {
		t.Fatal("Enter in the first field created the VPN without confirmation")
	}
	if m.addField != 1 {
		t.Errorf("Enter should avanzar al campo 1, current value is %d", m.addField)
	}

	for m.addField < m.addFieldCount()-1 {
		m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	}
	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.state != vpnConfirmAdd {
		t.Fatalf("state = %v, expected vpnConfirmAdd", m.state)
	}
	if !m.IsAdding() {
		t.Error("IsAdding() should be true during confirmation")
	}

	m, _ = m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	if m.state != vpnAddConfig {
		t.Fatalf("Esc should return to vpnAddConfig, state = %v", m.state)
	}
	if m.addName.Value() != "oficina" {
		t.Errorf("Esc lost the form data: %q", m.addName.Value())
	}
}

func TestHotspotTabBoundedWithActiveHotspot(t *testing.T) {
	m := NewHotspot()
	m.state = hotspotIdle
	m.status = &network.HotspotConfig{Active: true, SSID: "MiAP"}
	if got := m.focusFieldCount(); got != 2 {
		t.Fatalf("focusFieldCount() = %d, expected 2 with hotspot active", got)
	}

	m.focusField = 1
	m, _ = m.handleKey(tea.KeyMsg{Type: tea.KeyTab})
	if m.focusField != 1 {
		t.Errorf("con hotspot activo Tab no must moveItem el focus, current value is %d", m.focusField)
	}

	m.status = &network.HotspotConfig{Active: false}
	m.focusField = 1
	m, _ = m.handleKey(tea.KeyMsg{Type: tea.KeyTab})
	if m.focusField != 2 {
		t.Errorf("without hotspot Tab should advance to 2, current value is %d", m.focusField)
	}

	m.focusField = 3
	m, _ = m.handleKey(tea.KeyMsg{Type: tea.KeyTab})
	if m.focusField != 0 {
		t.Errorf("Tab from the last field should return to 0, current value is %d", m.focusField)
	}
}
