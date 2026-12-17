package views

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Stuko0/SNet/internal/network"
)

func readyState() DashboardModel {
	m := NewDashboard()
	m.loading = false
	si := true
	m.wifiEnabled = &si
	m.state = &network.NetworkState{
		Connectivity: network.ConnectivityFull,
		ActiveSSID:   "Casa",
		ActiveDevice: "wlan0",
		ActiveType:   "wifi",
	}
	return m
}

func TestDashboardXDisconnects(t *testing.T) {
	m := readyState()

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	if cmd == nil {
		t.Fatal("'x' did not trigger any command")
	}
	if !updated.busy {
		t.Error("should remain in busy while the action runs")
	}
	if actual := updated.disconnectableDevice(); actual != "wlan0" {
		t.Errorf("device = %q, expected wlan0", actual)
	}

	msg := cmd()
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		t.Fatalf("expected tea.BatchMsg, got %T", msg)
	}
	encontrado := false
	for _, c := range batch {
		if c == nil {
			continue
		}
		if am, ok := c().(dashboardActionMsg); ok {
			encontrado = true
			if am.action != "disconnect" {
				t.Errorf("action = %q, expected disconnect", am.action)
			}
			if am.name != "wlan0" {
				t.Errorf("name = %q, expected wlan0", am.name)
			}
		}
	}
	if !encontrado {
		t.Error("batch did not include the disconnect action")
	}
}

func TestDashboardXWithoutConnectionWarns(t *testing.T) {
	m := NewDashboard()
	m.loading = false
	m.state = &network.NetworkState{Connectivity: network.ConnectivityNone}

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	if cmd != nil {
		t.Error("should not launch a command without an active connection")
	}
	if updated.toast == "" {
		t.Error("should warn that there is no connection to disconnect")
	}
	if updated.busy {
		t.Error("should not stay busy")
	}
}

func TestDashboardWTogglesRadio(t *testing.T) {
	m := NewDashboard()
	m.loading = false
	disabled := false
	m.wifiEnabled = &disabled

	m.state = &network.NetworkState{ActiveType: "ethernet"}

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	if cmd == nil {
		t.Fatal("'w' did not trigger any command")
	}
	if !updated.busy {
		t.Error("should quedar busy")
	}

	msg := cmd()
	batch, ok := msg.(tea.BatchMsg)
	if !ok {
		t.Fatalf("expected tea.BatchMsg, got %T", msg)
	}
	encontrado := false
	for _, c := range batch {
		if c == nil {
			continue
		}
		if am, ok := c().(dashboardActionMsg); ok {
			encontrado = true

			if am.action != "radio-on" {
				t.Errorf("action = %q, expected radio-on", am.action)
			}
		}
	}
	if !encontrado {
		t.Error("batch did not include the radio action")
	}
}

func TestDashboardWDoesNotTurnOffConnectedWiFi(t *testing.T) {
	m := readyState()

	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'w'}})
	if cmd != nil {
		t.Error("should not turn off the radio while connected via Wi-Fi")
	}
	if updated.toast == "" {
		t.Error("should warn why it cannot be turned off")
	}
	if updated.busy {
		t.Error("should not stay busy")
	}
	if updated.wifiEnabled == nil || !*updated.wifiEnabled {
		t.Error("radio state should not change")
	}
}

func TestDashboardRadioMsgUpdatesState(t *testing.T) {
	m := NewDashboard()
	if m.wifiEnabled != nil {
		t.Fatal("starts at nil (not queried)")
	}
	m, _ = m.Update(wifiRadioMsg{enabled: false})
	if m.wifiEnabled == nil || *m.wifiEnabled {
		t.Error("should remain in false")
	}
	m, _ = m.Update(wifiRadioMsg{enabled: true})
	if m.wifiEnabled == nil || !*m.wifiEnabled {
		t.Error("should remain in true")
	}
}

func TestDashboardActionErrorShowsMessage(t *testing.T) {
	m := readyState()
	m.busy = true

	err := &network.NmcliError{
		Args:   []string{"device", "disconnect", "wlan0"},
		Stderr: "Error: Not authorized to control networking.",
	}
	updated, _ := m.Update(dashboardActionMsg{action: "disconnect", name: "wlan0", err: err})

	if updated.busy {
		t.Error("should not stay busy tras el error")
	}
	if updated.toastErr == nil {
		t.Error("should record the error")
	}
	if updated.toast != network.MsgNoPermission {
		t.Errorf("toast = %q, expected the permission message", updated.toast)
	}
}

func TestDashboardSuccessfulActionRefreshes(t *testing.T) {
	m := readyState()
	m.busy = true

	updated, cmd := m.Update(dashboardActionMsg{action: "disconnect", name: "wlan0"})
	if updated.busy {
		t.Error("should not stay busy")
	}
	if updated.toast == "" {
		t.Error("should confirm the disconnect")
	}
	if !updated.loading {
		t.Error("should return to loading to refresh the state")
	}
	if cmd == nil {
		t.Error("should trigger the refresh")
	}
}

func TestDashboardIgnoresKeysWhileLoading(t *testing.T) {
	m := readyState()
	m.loading = true
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	if cmd != nil {
		t.Error("no should accept acciones mientras carga")
	}
}

func TestDashboardViewShowsRadioAndShortcuts(t *testing.T) {
	m := readyState()
	v := m.View()
	for _, want := range []string{"Radio Wi-Fi:", "enabled", "x: Desconectar", "w:"} {
		if !contains(v, want) {
			t.Errorf("view does not contain %q", want)
		}
	}

	disabled := false
	m.wifiEnabled = &disabled
	if v := m.View(); !contains(v, "disabled") {
		t.Error("with the radio off it should say 'disabled'")
	}

	m.wifiEnabled = nil
	if v := m.View(); contains(v, "Radio Wi-Fi:") {
		t.Error("without radio data the row should not be shown")
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
