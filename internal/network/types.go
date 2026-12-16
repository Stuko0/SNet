package network

import "fmt"

type Client interface {
	GetGeneralStatus() string
	GetConnectivity() ConnectivityStatus
	GetActiveConnection() (*NetworkState, error)
	ScanWiFi(rescan bool) ([]WiFiNetwork, error)
	GetConnections() ([]Connection, error)
	GetVPNs() ([]VPNConnection, error)
	ConnectToWiFi(ssid, password string) error
	Disconnect(device string) error
	DeleteConnection(name string) error
	GetConnectionPassword(name string) (string, error)
	GetConnectionSettings(name string, settings ...string) (map[string]string, error)
	ModifyConnection(name string, settings ...string) error
	ConnectionUp(name string) error
	ConnectionDown(name string) error
	AddWiFiConnection(ssid, password string) error
	HotspotStart(cfg HotspotConfig) error
	HotspotStop() error
	HotspotStatus() (*HotspotConfig, error)
	GetHotspotIface() string
	AddOpenVPNConnection(name, remote, port, username, password string) error
	AddWireGuardConnection(name, iface, configFile string) error
	AddSSTPConnection(name, server, username, password string) error
}

var _ Client = (*NmcliClient)(nil)

type NmcliClient struct{}

func NewClient() *NmcliClient { return &NmcliClient{} }

type NetworkState struct {
	Connectivity   ConnectivityStatus
	ActiveSSID     string
	ActiveDevice   string
	ActiveType     string
	SignalStrength int
	IPAddress      string
	Gateway        string
	DNSServers     []string
	Speed          string
	ActiveVPNs     []string
}

type ConnectivityStatus int

const (
	ConnectivityUnknown ConnectivityStatus = iota
	ConnectivityNone
	ConnectivityPortal
	ConnectivityLimited
	ConnectivityFull
)

func (c ConnectivityStatus) String() string {
	switch c {
	case ConnectivityNone:
		return "none"
	case ConnectivityPortal:
		return "portal"
	case ConnectivityLimited:
		return "limited"
	case ConnectivityFull:
		return "full"
	default:
		return "unknown"
	}
}

type WiFiNetwork struct {
	SSID     string
	BSSID    string
	Security string
	Signal   int
	Freq     string
	Channel  int
	Known    bool
	Active   bool
}

type Connection struct {
	Name        string
	UUID        string
	Type        string
	Device      string
	Autoconnect bool
	Active      bool
}

type VPNConnection struct {
	Name        string
	UUID        string
	Type        string
	Active      bool
	Autoconnect bool
}

type HotspotConfig struct {
	SSID     string
	Password string
	Band     string
	Iface    string
	Active   bool
	Clients  int
}

func (n WiFiNetwork) SignalBars() string {
	switch {
	case n.Signal >= 80:
		return "████████"
	case n.Signal >= 60:
		return "██████░░"
	case n.Signal >= 40:
		return "████░░░░"
	case n.Signal >= 20:
		return "██░░░░░░"
	default:
		return "█░░░░░░░"
	}
}

func (n WiFiNetwork) String() string {
	return fmt.Sprintf("%-25s %-10s %s %s", n.SSID, n.Security, n.SignalBars(), n.Freq)
}
