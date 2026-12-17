package network

import (
	"errors"
	"strings"
	"sync"
)

type MockClient struct {
	mu sync.Mutex

	Connectivity  ConnectivityStatus
	ActiveState   *NetworkState
	StateErr      error
	Networks      []WiFiNetwork
	ScanErr       error
	Connections   []Connection
	ConnsErr      error
	VPNs          []VPNConnection
	VPNsErr       error
	Password      string
	PasswordErr   error
	Settings      map[string]string
	SettingsErr   error
	Hotspot       *HotspotConfig
	HotspotErr    error
	HotspotIface  string
	GeneralStatus string

	ConnectErr error
	DeleteErr  error
	ModifyErr  error
	UpErr      error
	DownErr    error
	AddWiFiErr error
	AddVPNErr  error

	Calls []string
}

func (m *MockClient) recordCall(s string) {
	m.mu.Lock()
	m.Calls = append(m.Calls, s)
	m.mu.Unlock()
}

func (m *MockClient) CallsCon(sub string) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var out []string
	for _, l := range m.Calls {
		if containsStr(l, sub) {
			out = append(out, l)
		}
	}
	return out
}

func (m *MockClient) UltimaLlamada() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.Calls) == 0 {
		return ""
	}
	return m.Calls[len(m.Calls)-1]
}

func (m *MockClient) Reset() {
	m.mu.Lock()
	m.Calls = nil
	m.mu.Unlock()
}

func containsStr(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func (m *MockClient) GetGeneralStatus() string {
	m.recordCall("general status")
	return m.GeneralStatus
}

func (m *MockClient) GetConnectivity() ConnectivityStatus {
	m.recordCall("connectivity")
	return m.Connectivity
}

func (m *MockClient) GetActiveConnection() (*NetworkState, error) {
	m.recordCall("active connection")
	if m.StateErr != nil {
		return nil, m.StateErr
	}
	if m.ActiveState == nil {
		return &NetworkState{}, nil
	}
	return m.ActiveState, nil
}

func (m *MockClient) ScanWiFi(rescan bool) ([]WiFiNetwork, error) {
	m.recordCall("scan wifi")
	if m.ScanErr != nil {
		return nil, m.ScanErr
	}
	return m.Networks, nil
}

func (m *MockClient) GetConnections() ([]Connection, error) {
	m.recordCall("get connections")
	if m.ConnsErr != nil {
		return nil, m.ConnsErr
	}
	return m.Connections, nil
}

func (m *MockClient) GetVPNs() ([]VPNConnection, error) {
	m.recordCall("get vpns")
	if m.VPNsErr != nil {
		return nil, m.VPNsErr
	}
	return m.VPNs, nil
}

func (m *MockClient) ConnectToWiFi(ssid, password string) error {

	m.recordCall("connect wifi " + ssid)
	return m.ConnectErr
}

func (m *MockClient) Disconnect(device string) error {
	m.recordCall("disconnect " + device)
	return m.DownErr
}

func (m *MockClient) DeleteConnection(name string) error {
	m.recordCall("delete " + name)
	return m.DeleteErr
}

func (m *MockClient) GetConnectionPassword(name string) (string, error) {
	m.recordCall("password " + name)
	if m.PasswordErr != nil {
		return "", m.PasswordErr
	}
	if m.Password == "" {
		return "", errors.New("no password")
	}
	return m.Password, nil
}

func (m *MockClient) GetConnectionSettings(name string, settings ...string) (map[string]string, error) {
	m.recordCall("settings " + name)
	if m.SettingsErr != nil {
		return nil, m.SettingsErr
	}
	return m.Settings, nil
}

func (m *MockClient) ModifyConnection(name string, settings ...string) error {
	m.recordCall("modify " + name + " " + strings.Join(settings, " "))
	return m.ModifyErr
}

func (m *MockClient) ConnectionUp(name string) error {
	m.recordCall("up " + name)
	return m.UpErr
}

func (m *MockClient) ConnectionDown(name string) error {
	m.recordCall("down " + name)
	return m.DownErr
}

func (m *MockClient) AddWiFiConnection(ssid, password string) error {
	m.recordCall("add wifi " + ssid)
	return m.AddWiFiErr
}

func (m *MockClient) HotspotStart(cfg HotspotConfig) error {
	m.recordCall("hotspot start " + cfg.SSID)
	return m.HotspotErr
}

func (m *MockClient) HotspotStop() error {
	m.recordCall("hotspot stop")
	return m.HotspotErr
}

func (m *MockClient) HotspotStatus() (*HotspotConfig, error) {
	m.recordCall("hotspot status")
	if m.HotspotErr != nil {
		return nil, m.HotspotErr
	}
	if m.Hotspot == nil {
		return &HotspotConfig{Active: false}, nil
	}
	return m.Hotspot, nil
}

func (m *MockClient) GetHotspotIface() string {
	m.recordCall("hotspot iface")
	return m.HotspotIface
}

func (m *MockClient) AddOpenVPNConnection(name, remote, port, username, password string) error {
	m.recordCall("add openvpn " + name)
	return m.AddVPNErr
}

func (m *MockClient) AddWireGuardConnection(name, iface, configFile string) error {
	m.recordCall("add wireguard " + name)
	return m.AddVPNErr
}

func (m *MockClient) AddSSTPConnection(name, server, username, password string) error {
	m.recordCall("add sstp " + name)
	return m.AddVPNErr
}

var _ Client = (*MockClient)(nil)
