package tui

import (
	"testing"

	"github.com/Stuko0/SNet/internal/tui/views"
)

func newPasswordFocusedModel(t *testing.T) Model {
	t.Helper()
	m := NewModel()
	m.activeTab = 1
	m.wifiList = views.NewWifiListPasswordFocusedForTest()
	return m
}

func TestTypingRInPasswordDoesNotTriggerGlobalRefresh(t *testing.T) {
	m := newPasswordFocusedModel(t)
	if !m.wifiList.AcceptsText() {
		t.Fatal("password not focused")
	}
	m, _ = updateM(m, keyRunes("r"))
	if got := m.wifiList.PasswordValue(); got != "r" {
		t.Fatalf("the 'r' did not reach the password: %q", got)
	}
}
