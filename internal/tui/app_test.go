package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Stuko0/SNet/internal/tui/views"
)

func TestRefreshMsgSoloNaViewActiva(t *testing.T) {
	m := NewModel()
	m.activeTab = 2

	vpnAntes := m.vpnList.View()
	wifiAntes := m.wifiList.View()

	next, cmd := m.Update(views.RefreshMsg{})
	m = next.(Model)

	if cmd == nil {
		t.Fatal("RefreshMsg should producir un comando")
	}

	if m.saved.View() == "" {
		t.Error("the active view should keep rendering")
	}
	if got := m.vpnList.View(); got != vpnAntes {
		t.Error("RefreshMsg should not alter the inactive VPN view")
	}
	if got := m.wifiList.View(); got != wifiAntes {
		t.Error("RefreshMsg should not alter the inactive Wi-Fi view")
	}
	if batch, ok := cmd().(tea.BatchMsg); ok {
		if len(batch) > 4 {
			t.Errorf("batch with %d commands; RefreshMsg appears to have been delivered to several views", len(batch))
		}
	}
}
