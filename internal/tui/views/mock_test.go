package views

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Stuko0/SNet/internal/network"

	"github.com/Stuko0/SNet/internal/i18n"
)

func withMock(t *testing.T) *network.MockClient {
	t.Helper()
	mock := &network.MockClient{}
	t.Cleanup(network.SetClient(mock))
	return mock
}

func TestSavedViewLoadsFromMock(t *testing.T) {
	mock := withMock(t)
	mock.Connections = []network.Connection{
		{Name: "Casa", Type: "wifi", Device: "wlan0", Active: true},
		{Name: "Oficina", Type: "ethernet", Device: "enp0s3"},
	}

	m := NewSaved()
	msg := fetchConnections()
	listMsg, ok := msg.(connListMsg)
	if !ok {
		t.Fatalf("expected connListMsg, got %T", msg)
	}
	if listMsg.err != nil {
		t.Fatalf("unexpected error: %v", listMsg.err)
	}

	m, _ = m.Update(listMsg)
	if got := len(m.conns); got != 2 {
		t.Fatalf("loaded %d connections, expected 2", got)
	}
	if got := m.visibleConnections(); got != 2 {
		t.Errorf("visible rows = %d, expected 2", got)
	}
	if !contains(m.View(), "Casa") {
		t.Error("view does not show the mock connection")
	}
}

func TestSavedViewTranslatesMockError(t *testing.T) {
	mock := withMock(t)
	mock.ConnsErr = &network.NmcliError{
		Args:   []string{"connection", "show"},
		Stderr: "Error: Not authorized to control networking.",
	}

	listMsg, ok := fetchConnections().(connListMsg)
	if !ok {
		t.Fatal("expected connListMsg")
	}

	m := NewSaved()
	m, _ = m.Update(listMsg)
	if m.state != savedError {
		t.Errorf("state = %v, expected savedError", m.state)
	}
	if !contains(m.toast, i18n.T("No permission")) {
		t.Errorf("error was not translated: %q", m.toast)
	}
}

func TestDashboardViewWithMock(t *testing.T) {
	mock := withMock(t)
	mock.ActiveState = &network.NetworkState{
		Connectivity:   network.ConnectivityFull,
		ActiveSSID:     "Casa",
		ActiveDevice:   "wlan0",
		ActiveType:     "wifi",
		SignalStrength: 80,
		IPAddress:      "192.168.1.50/24",
	}
	mock.Connectivity = network.ConnectivityFull

	m := NewDashboard()
	msg := fetchState()
	sm, ok := msg.(stateMsg)
	if !ok {
		t.Fatalf("expected stateMsg, got %T", msg)
	}
	m, _ = m.Update(sm)

	if m.loading {
		t.Error("should stop loading")
	}
	v := m.View()
	for _, want := range []string{"Casa", "Conectado"} {
		if !contains(v, want) {
			t.Errorf("view does not contain %q", want)
		}
	}
}

func TestDashboardViewErrorWithMock(t *testing.T) {
	mock := withMock(t)
	mock.StateErr = errors.New("nmcli is not responding")

	m := NewDashboard()
	m, _ = m.Update(fetchState())
	if m.err == nil {
		t.Fatal("should record the error")
	}
	if !contains(m.View(), "nmcli is not responding") {
		t.Error("view does not show the error")
	}
}

func TestWifiScanWithMock(t *testing.T) {
	mock := withMock(t)
	mock.Networks = []network.WiFiNetwork{
		{SSID: "Casa:5G", BSSID: "AA:BB:CC:DD:EE:FF", Security: "WPA2", Signal: 90, Freq: "5180 MHz"},
		{SSID: "Vecina", Security: "WPA2", Signal: 40, Freq: "2412 MHz"},
	}

	m := NewWifiList()
	msg := scanNetworks()
	sr, ok := msg.(scanResultMsg)
	if !ok {
		t.Fatalf("expected scanResultMsg, got %T", msg)
	}
	if sr.err != nil {
		t.Fatalf("unexpected error: %v", sr.err)
	}
	m, _ = m.Update(sr)

	if m.state != wifiIdle {
		t.Errorf("state = %v, expected wifiIdle", m.state)
	}
	if !contains(m.View(), "Casa:5G") {
		t.Error("view does not show the SSID with ':'")
	}
}

func TestVPNViewWithMock(t *testing.T) {
	mock := withMock(t)
	mock.VPNs = []network.VPNConnection{
		{Name: "oficina", Type: "openvpn", Active: true},
	}

	m := NewVPNList()
	m, _ = m.Update(fetchVPNs())
	if got := len(m.vpns); got != 1 {
		t.Fatalf("loaded %d VPNs, expected 1", got)
	}
	if got := m.getSelectedName(); got != "oficina" {
		t.Errorf("getSelectedName() = %q, expected oficina", got)
	}
}

func TestHotspotViewWithMock(t *testing.T) {
	mock := withMock(t)
	mock.Hotspot = &network.HotspotConfig{
		Active: true, SSID: "MiAP", Band: "bg", Iface: "wlan0", Clients: 3,
	}

	m := NewHotspot()
	m, _ = m.Update(fetchHotspotStatus())
	if m.status == nil || !m.status.Active {
		t.Fatal("should stay active")
	}
	v := m.View()
	for _, want := range []string{"MiAP", "3"} {
		if !contains(v, want) {
			t.Errorf("view does not contain %q", want)
		}
	}
}

func TestDisconnectUsesMock(t *testing.T) {
	mock := withMock(t)
	mock.ActiveState = &network.NetworkState{
		ActiveDevice: "wlan0", ActiveType: "wifi", Connectivity: network.ConnectivityFull,
	}

	m := NewDashboard()
	m.loading = false
	m.state = mock.ActiveState

	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}})
	if cmd == nil {
		t.Fatal("'x' did not trigger a command")
	}

	if batch, ok := cmd().(tea.BatchMsg); ok {
		for _, c := range batch {
			if c != nil {
				c()
			}
		}
	}

	if got := mock.UltimaLlamada(); got != "disconnect wlan0" {
		t.Errorf("last call = %q, expected 'disconnect wlan0'", got)
	}
}

func TestRadioUsesMock(t *testing.T) {
	status := true
	var requests []bool
	restaurar := network.SetRadioHooks(
		func() bool { return status },
		func(enable bool) error { requests = append(requests, enable); status = enable; return nil },
		func() string { return "wlan0" },
	)
	t.Cleanup(restaurar)

	if !network.IsWiFiEnabled() {
		t.Error("IsWiFiEnabled should reflect the hook")
	}
	if err := network.RadioToggleWiFi(false); err != nil {
		t.Fatalf("toggle failed: %v", err)
	}
	if len(requests) != 1 || requests[0] != false {
		t.Errorf("pedidos = %v, expected [false]", requests)
	}
	if network.IsWiFiEnabled() {
		t.Error("state should have changed to disabled")
	}
}

func TestSetClientRestores(t *testing.T) {
	original := network.Cliente()

	mock := &network.MockClient{}
	restaurar := network.SetClient(mock)
	if network.Cliente() != network.Client(mock) {
		t.Error("SetClient did not install the mock")
	}
	restaurar()

	if network.Cliente() != original {
		t.Error("original client was not restored")
	}
}
