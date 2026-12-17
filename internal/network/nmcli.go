package network

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	timeoutQuery       = 10 * time.Second
	timeoutConnect     = 45 * time.Second
	timeoutVPNActivate = 60 * time.Second
	timeoutModify      = 20 * time.Second
)

func timeoutFor(args []string) time.Duration {
	if v := os.Getenv("SNet_TEST_TIMEOUT_MS"); v != "" {
		if ms, err := strconv.Atoi(v); err == nil && ms > 0 {
			return time.Duration(ms) * time.Millisecond
		}
	}

	joined := strings.Join(args, " ")

	switch {

	case strings.Contains(joined, "vpn-type") ||
		(strings.Contains(joined, "connection up") && strings.Contains(joined, "vpn")):
		return timeoutVPNActivate

	case strings.Contains(joined, "wifi connect"), strings.Contains(joined, "wifi list"):
		return timeoutConnect

	case strings.Contains(joined, "connection add"),
		strings.Contains(joined, "connection modify"),
		strings.Contains(joined, "connection delete"),
		strings.Contains(joined, "connection up"),
		strings.Contains(joined, "connection down"),
		strings.Contains(joined, "device disconnect"),
		strings.Contains(joined, "radio wifi"):
		return timeoutModify
	}

	return timeoutQuery
}

func runCmd(args ...string) (string, error) {
	return runCmdTimeout(timeoutFor(args), args...)
}

func runCmdTimeout(timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "nmcli", args...)
	cmd.Env = append(cmd.Environ(), "LC_ALL=C")

	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process == nil {
			return nil
		}

		if err := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); err != nil {
			return cmd.Process.Kill()
		}
		return nil
	}

	cmd.WaitDelay = 2 * time.Second

	out, err := cmd.Output()
	if err != nil {

		if ctx.Err() == context.DeadlineExceeded {
			return "", &NmcliError{
				Args:    args,
				Timeout: timeout,
				Stderr:  fmt.Sprintf("nmcli did not respond in %s (timeout)", timeout),
			}
		}
		if exitErr, ok := err.(*exec.ExitError); ok {
			return "", &NmcliError{Args: args, ExitCode: exitErr.ExitCode(), Stderr: string(exitErr.Stderr)}
		}
		return "", &NmcliError{Args: args, Stderr: err.Error()}
	}
	return strings.TrimRight(string(out), "\n"), nil
}

type NmcliError struct {
	Args     []string
	ExitCode int
	Stderr   string

	Timeout time.Duration
}

func (e *NmcliError) IsTimeout() bool { return e.Timeout > 0 }

func (e *NmcliError) Error() string {
	if msg := userMessage(e); msg != "" {
		return msg
	}
	return "nmcli: " + sanitizeStderr(e.Stderr)
}

func (e *NmcliError) Debug() string {
	var b strings.Builder
	b.WriteString("nmcli ")
	b.WriteString(redactArgs(e.Args))
	if e.ExitCode != 0 {
		fmt.Fprintf(&b, " (exit %d)", e.ExitCode)
	}
	if e.Stderr != "" {
		b.WriteString(": ")
		b.WriteString(sanitizeStderr(e.Stderr))
	}
	return b.String()
}

func (c *NmcliClient) GetGeneralStatus() string {
	out, err := runCmd("general", "status")
	if err != nil {
		return ""
	}
	return out
}

func (c *NmcliClient) GetConnectivity() ConnectivityStatus {
	out, err := runCmd("networking", "connectivity")
	if err != nil {
		return ConnectivityUnknown
	}
	switch strings.TrimSpace(out) {
	case "full":
		return ConnectivityFull
	case "limited":
		return ConnectivityLimited
	case "portal":
		return ConnectivityPortal
	case "none":
		return ConnectivityNone
	default:
		return ConnectivityUnknown
	}
}

func (c *NmcliClient) GetActiveConnection() (*NetworkState, error) {
	state := &NetworkState{
		Connectivity: c.GetConnectivity(),
	}

	out, err := runCmd("-t", "-f", "NAME,TYPE,DEVICE", "connection", "show", "--active")
	if err != nil {
		return state, err
	}

	for _, line := range strings.Split(out, "\n") {
		parts := splitTerse(line)
		if len(parts) < 3 {
			continue
		}
		name, iftype, device := parts[0], parts[1], parts[2]

		if isVPNSection(iftype) {
			state.ActiveVPNs = append(state.ActiveVPNs, name)
		} else if iftype == "802-11-wireless" || iftype == "802-3-ethernet" || iftype == "wifi" || iftype == "ethernet" {

			state.ActiveDevice = device
			if iftype == "802-11-wireless" || iftype == "wifi" {
				state.ActiveType = "wifi"
			} else {
				state.ActiveType = "ethernet"
			}
			state.ActiveSSID = name
		}
	}

	if state.ActiveDevice != "" {
		devInfo, _ := runCmd("-t", "-f", "GENERAL.STATE,IP4.ADDRESS,IP4.GATEWAY,IP4.DNS,GENERAL.SPEED,WIFI.SIGNAL", "device", "show", state.ActiveDevice)
		for _, line := range strings.Split(devInfo, "\n") {
			key, val := terseDeviceField(line)
			switch key {
			case "IP4.ADDRESS":
				state.IPAddress = val
			case "IP4.GATEWAY":
				state.Gateway = val
			case "IP4.DNS":
				if val != "" {
					state.DNSServers = append(state.DNSServers, val)
				}
			case "GENERAL.SPEED":
				state.Speed = val
			case "WIFI.SIGNAL":
				fmt.Sscanf(val, "%d", &state.SignalStrength)
			}
		}
	}

	return state, nil
}
func terseDeviceField(line string) (string, string) {
	idx := strings.Index(line, ":")
	if idx < 0 {
		return "", ""
	}
	key := line[:idx]
	val := line[idx+1:]
	if bracket := strings.Index(key, "["); bracket >= 0 {
		key = key[:bracket]
	}
	return key, val
}

func (c *NmcliClient) ScanWiFi(rescan bool) ([]WiFiNetwork, error) {
	args := []string{"-t", "-f", "SSID,BSSID,SECURITY,SIGNAL,FREQ,CHAN,MODE", "device", "wifi", "list"}
	if rescan {
		args = append(args, "--rescan", "yes")
	} else {
		args = append(args, "--rescan", "no")
	}

	out, err := runCmd(args...)
	if err != nil {
		return nil, err
	}

	known := getKnownSSIDs()

	lines := strings.Split(out, "\n")
	seen := make(map[string]bool)
	var networks []WiFiNetwork

	for _, line := range lines {
		parts := splitTerse(line)
		if len(parts) < 7 {
			continue
		}
		ssid := parts[0]
		if ssid == "" || seen[ssid] {
			continue
		}
		signal := 0
		fmt.Sscanf(parts[3], "%d", &signal)

		networks = append(networks, WiFiNetwork{
			SSID:     ssid,
			BSSID:    parts[1],
			Security: parts[2],
			Signal:   signal,
			Freq:     parts[4],
			Channel:  0,
			Known:    known[ssid],
		})
		seen[ssid] = true
	}

	return networks, nil
}

func getKnownSSIDs() map[string]bool {
	out, err := runCmd("-t", "-f", "NAME,TYPE", "connection", "show")
	if err != nil {
		return nil
	}
	result := make(map[string]bool)
	for _, line := range strings.Split(out, "\n") {
		parts := splitTerse(line)
		if len(parts) >= 2 && parts[1] == "wifi" {
			result[parts[0]] = true
		}
	}
	return result
}

func (c *NmcliClient) GetConnections() ([]Connection, error) {
	out, err := runCmd("-t", "-f", "NAME,UUID,TYPE,DEVICE,AUTOCONNECT,ACTIVE", "connection", "show")
	if err != nil {
		return nil, err
	}

	var conns []Connection
	for _, line := range strings.Split(out, "\n") {
		parts := splitTerse(line)
		if len(parts) < 6 {
			continue
		}
		conns = append(conns, Connection{
			Name:        parts[0],
			UUID:        parts[1],
			Type:        parts[2],
			Device:      parts[3],
			Autoconnect: parts[4] == "yes",
			Active:      parts[5] == "yes",
		})
	}
	return conns, nil
}

func (c *NmcliClient) GetVPNs() ([]VPNConnection, error) {
	out, err := runCmd("-t", "-f", "NAME,UUID,TYPE,DEVICE,AUTOCONNECT,ACTIVE", "connection", "show")
	if err != nil {
		return nil, err
	}

	var vpns []VPNConnection
	for _, line := range strings.Split(out, "\n") {
		parts := splitTerse(line)
		if len(parts) < 6 {
			continue
		}
		if isVPNSection(parts[2]) {
			vpns = append(vpns, VPNConnection{
				Name:        parts[0],
				UUID:        parts[1],
				Type:        parts[2],
				Active:      parts[5] == "yes",
				Autoconnect: parts[4] == "yes",
			})
		}
	}
	return vpns, nil
}

func isVPNSection(t string) bool {
	vpnTypes := []string{"vpn", "openvpn", "wireguard", "l2tp", "sstp", "pptp", "tun"}
	for _, vt := range vpnTypes {
		if t == vt {
			return true
		}
	}
	return false
}

func (c *NmcliClient) ConnectToWiFi(ssid, password string) error {
	if password == "" {
		_, err := runCmd("device", "wifi", "connect", ssid)
		return err
	}
	_, err := runCmd("device", "wifi", "connect", ssid, "password", password)
	return err
}

func (c *NmcliClient) Disconnect(device string) error {
	_, err := runCmd("device", "disconnect", device)
	return err
}

func (c *NmcliClient) DeleteConnection(name string) error {
	_, err := runCmd("connection", "delete", name)
	return err
}

var DefaultClient Client = &NmcliClient{}

var clientMu sync.RWMutex

func SetClient(c Client) func() {
	clientMu.Lock()
	previous := DefaultClient
	DefaultClient = c
	clientMu.Unlock()

	return func() {
		clientMu.Lock()
		DefaultClient = previous
		clientMu.Unlock()
	}
}

func ResetClient() {
	clientMu.Lock()
	DefaultClient = &NmcliClient{}
	clientMu.Unlock()
}

func Cliente() Client {
	clientMu.RLock()
	defer clientMu.RUnlock()
	return DefaultClient
}

func GetGeneralStatus() string                    { return DefaultClient.GetGeneralStatus() }
func GetConnectivity() ConnectivityStatus         { return DefaultClient.GetConnectivity() }
func GetActiveConnection() (*NetworkState, error) { return DefaultClient.GetActiveConnection() }
func ScanWiFi(rescan bool) ([]WiFiNetwork, error) { return DefaultClient.ScanWiFi(rescan) }
func GetConnections() ([]Connection, error)       { return DefaultClient.GetConnections() }
func GetVPNs() ([]VPNConnection, error)           { return DefaultClient.GetVPNs() }
func ConnectToWiFi(ssid, password string) error   { return DefaultClient.ConnectToWiFi(ssid, password) }
func Disconnect(device string) error              { return DefaultClient.Disconnect(device) }
func DeleteConnection(name string) error          { return DefaultClient.DeleteConnection(name) }
func GetConnectionPassword(name string) (string, error) {
	return DefaultClient.GetConnectionPassword(name)
}
func GetConnectionSettings(name string, settings ...string) (map[string]string, error) {
	return DefaultClient.GetConnectionSettings(name, settings...)
}
func ModifyConnection(name string, settings ...string) error {
	return DefaultClient.ModifyConnection(name, settings...)
}
func ConnectionUp(name string) error   { return DefaultClient.ConnectionUp(name) }
func ConnectionDown(name string) error { return DefaultClient.ConnectionDown(name) }
func AddWiFiConnection(ssid, password string) error {
	return DefaultClient.AddWiFiConnection(ssid, password)
}
func HotspotStart(cfg HotspotConfig) error   { return DefaultClient.HotspotStart(cfg) }
func HotspotStop() error                     { return DefaultClient.HotspotStop() }
func HotspotStatus() (*HotspotConfig, error) { return DefaultClient.HotspotStatus() }
func GetHotspotIface() string                { return DefaultClient.GetHotspotIface() }
func AddOpenVPNConnection(name, remote, port, username, password string) error {
	return DefaultClient.AddOpenVPNConnection(name, remote, port, username, password)
}
func AddWireGuardConnection(name, iface, configFile string) error {
	return DefaultClient.AddWireGuardConnection(name, iface, configFile)
}
func AddSSTPConnection(name, server, username, password string) error {
	return DefaultClient.AddSSTPConnection(name, server, username, password)
}
