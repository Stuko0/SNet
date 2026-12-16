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

func TestEscribirREnPasswordNoDisparaRefreshGlobal(t *testing.T) {
	m := newPasswordFocusedModel(t)
	if !m.wifiList.AceptaTexto() {
		t.Fatal("password no enfocado")
	}
	m, _ = updateM(m, keyRunes("r"))
	if got := m.wifiList.PasswordValor(); got != "r" {
		t.Fatalf("la 'r' no llegó a la contraseña: %q", got)
	}
}
