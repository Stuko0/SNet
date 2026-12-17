package views

import (
	"fmt"
	"github.com/Stuko0/SNet/internal/icons"
	"github.com/Stuko0/SNet/internal/network"
	"github.com/Stuko0/SNet/internal/tui/theme"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Stuko0/SNet/internal/i18n"
)

type DashboardModel struct {
	state   *network.NetworkState
	err     error
	loading bool
	spinner spinner.Model

	wifiEnabled *bool

	toast    string
	toastErr error

	busy bool
}

func NewDashboard() DashboardModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(theme.ColorPrimary)
	return DashboardModel{
		spinner: s,
		loading: true,
	}
}

func (m DashboardModel) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		fetchState,
		fetchWiFiRadio,
	)
}

type stateMsg struct {
	state *network.NetworkState
	err   error
}

type wifiRadioMsg struct {
	enabled bool
	err     error
}

type dashboardActionMsg struct {
	action string
	name   string
	err    error
}

func fetchState() tea.Msg {
	state, err := network.GetActiveConnection()
	return stateMsg{state: state, err: err}
}

func fetchWiFiRadio() tea.Msg {
	return wifiRadioMsg{enabled: network.IsWiFiEnabled()}
}

func disconnectDevice(device string) tea.Msg {
	err := network.Disconnect(device)
	return dashboardActionMsg{action: "disconnect", name: device, err: err}
}

func toggleWiFiRadio(habilitar bool) tea.Msg {
	err := network.RadioToggleWiFi(habilitar)
	action := "radio-off"
	if habilitar {
		action = "radio-on"
	}
	return dashboardActionMsg{action: action, err: err}
}

type RefreshMsg struct{}

func RefreshCmd() tea.Msg {
	return RefreshMsg{}
}

func (m DashboardModel) Update(msg tea.Msg) (DashboardModel, tea.Cmd) {
	switch msg := msg.(type) {
	case stateMsg:
		m.loading = false
		if msg.err != nil {
			m.err = msg.err
		} else {
			m.state = msg.state
			m.err = nil
		}
		return m, nil

	case wifiRadioMsg:
		enabled := msg.enabled
		m.wifiEnabled = &enabled
		if msg.err != nil {
			m.err = msg.err
		}
		return m, nil

	case dashboardActionMsg:
		m.busy = false
		if msg.err != nil {
			m.toast = errorMessage(msg.err)
			m.toastErr = msg.err
			return m, nil
		}
		m.toastErr = nil
		switch msg.action {
		case "disconnect":
			m.toast = i18n.T("Disconnected from ") + msg.name

			m.loading = true
			return m, fetchState
		case "radio-on":
			m.toast = i18n.T("Wi-Fi enabled")
		case "radio-off":
			m.toast = i18n.T("Wi-Fi disabled")
		}
		return m, tea.Batch(fetchState, fetchWiFiRadio)

	case RefreshMsg:
		m.loading = true
		m.toast = ""
		m.toastErr = nil
		return m, tea.Batch(fetchState, fetchWiFiRadio)

	case tea.KeyMsg:
		return m.handleKey(msg)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	default:
		return m, nil
	}
}

func (m DashboardModel) handleKey(msg tea.KeyMsg) (DashboardModel, tea.Cmd) {
	if m.loading || m.busy {
		return m, nil
	}

	switch msg.String() {
	case "x":

		device := m.disconnectableDevice()
		if device == "" {
			m.toast = i18n.T("No active connection to disconnect")
			m.toastErr = fmt.Errorf("%s", i18n.T("no active connection"))
			return m, nil
		}
		m.busy = true
		m.toast = ""
		m.toastErr = nil
		return m, tea.Batch(m.spinner.Tick, func() tea.Msg {
			return disconnectDevice(device)
		})

	case "w":

		if m.wifiEnabled == nil {

			return m, fetchWiFiRadio
		}
		if m.state == nil || m.state.ActiveType == "wifi" {

			if *m.wifiEnabled {
				m.toast = i18n.T("You are connected via Wi-Fi. Disconnect first (x) to turn off the radio.")
				m.toastErr = fmt.Errorf("%s", i18n.T("WiFi active"))
				return m, nil
			}
		}
		m.busy = true
		m.toast = ""
		m.toastErr = nil
		habilitar := !*m.wifiEnabled
		return m, tea.Batch(m.spinner.Tick, func() tea.Msg {
			return toggleWiFiRadio(habilitar)
		})
	}

	return m, nil
}

func (m DashboardModel) disconnectableDevice() string {
	if m.state == nil {
		return ""
	}
	return m.state.ActiveDevice
}

func (m DashboardModel) View() string {
	if m.loading {
		return theme.CardStyle.Render(
			theme.CardTitleStyle.Render(icons.String(icons.IconNetwork)+i18n.T(" Network Status")) + "\n\n" +
				m.spinner.View() + i18n.T(" Getting status..."),
		)
	}

	if m.err != nil {
		return theme.CardStyle.Render(
			theme.CardTitleStyle.Render(icons.String(icons.IconNetwork)+i18n.T(" Network Status")) + "\n\n" +
				theme.ErrorStyle.Render(i18n.T("Error getting state: ")+errorMessage(m.err)),
		)
	}

	state := m.state
	if state == nil {
		state = &network.NetworkState{}
	}

	var statusIcon, statusText string
	switch state.Connectivity {
	case network.ConnectivityFull:
		statusIcon = theme.StatusOnline.Render("●")
		statusText = "Conectado"
	case network.ConnectivityLimited:
		statusIcon = theme.StatusLimited.Render("●")
		statusText = "Limitado"
	case network.ConnectivityNone:
		statusIcon = theme.StatusOffline.Render("●")
		statusText = "Desconectado"
	default:
		statusIcon = "○"
		statusText = "Desconocido"
	}

	var signalBars string
	if state.ActiveType == "wifi" {
		bars := ""
		for i := 0; i < 8; i++ {
			threshold := (i + 1) * 12
			if state.SignalStrength >= threshold {
				bars += "█"
			} else {
				bars += "░"
			}
		}
		signalBars = fmt.Sprintf(" %s (%d%%)", bars, state.SignalStrength)
	}

	ipDisplay := state.IPAddress
	if idx := strings.Index(ipDisplay, "/"); idx >= 0 {
		ipDisplay = ipDisplay[:idx]
	}

	var content string
	content += fmt.Sprintf("%s  %s\n", statusIcon, theme.ValueStyle.Render(statusText))
	content += "\n"

	if state.Connectivity == network.ConnectivityFull || state.Connectivity == network.ConnectivityLimited || state.ActiveSSID != "" {
		content += theme.LabelStyle.Render(i18n.T("Active network:")) + " " +
			theme.ValueStyle.Render(state.ActiveSSID) + signalBars + "\n"
		content += theme.LabelStyle.Render(i18n.T("Type:")) + " " +
			theme.ValueStyle.Render(deviceIcon(state.ActiveType)+" "+state.ActiveType) + "\n"
		if state.Speed != "" {
			content += theme.LabelStyle.Render("Velocidad:") + " " +
				theme.ValueStyle.Render(state.Speed) + "\n"
		}
		content += theme.LabelStyle.Render("IP local:") + " " +
			theme.ValueStyle.Render(ipDisplay) + "\n"
		if state.Gateway != "" {
			content += theme.LabelStyle.Render("Gateway:") + " " +
				theme.ValueStyle.Render(state.Gateway) + "\n"
		}
		if len(state.DNSServers) > 0 {
			content += theme.LabelStyle.Render("DNS:") + " " +
				theme.ValueStyle.Render(strings.Join(state.DNSServers, ", ")) + "\n"
		}
	} else {
		content += theme.WarningStyle.Render(i18n.T("  No active connection")) + "\n"
	}

	content += "\n" + theme.LabelStyle.Render("VPN activas:") + " "
	if len(state.ActiveVPNs) > 0 {
		var vpnList []string
		for _, vpn := range state.ActiveVPNs {
			vpnList = append(vpnList, theme.SuccessStyle.Render("● "+vpn))
		}
		content += strings.Join(vpnList, ", ") + "\n"
	} else {
		content += theme.ValueStyle.Render(icons.String(icons.IconClose)+" Ninguna") + "\n"
	}

	content += "\n" + theme.LabelStyle.Render(i18n.T("Device:")) + " " +
		theme.ValueStyle.Render(state.ActiveDevice) + "\n"

	if m.wifiEnabled != nil {
		status := theme.SuccessStyle.Render("enabled")
		if !*m.wifiEnabled {
			status = lipgloss.NewStyle().Foreground(theme.ColorMuted).Render("disabled")
		}
		content += theme.LabelStyle.Render("Radio Wi-Fi:") + " " + status + "\n"
	}

	content += "\n" + theme.OutputHintStyle.Render(
		"  x: Desconectar   w: Encender/apagar Wi-Fi   r: Refresh")

	var toast string
	if m.toast != "" {
		estilo := theme.SuccessStyle
		icono := icons.String(icons.IconCheck)
		if m.toastErr != nil {
			estilo = theme.ErrorStyle
			icono = icons.String(icons.IconClose)
		}
		toast = "\n" + theme.ToastStyle.Render(
			estilo.Render(icono+" "+wrapText(m.toast, innerWidth-6)))
	}

	return theme.CardStyle.Render(
		theme.CardTitleStyle.Render(icons.String(icons.IconNetwork)+i18n.T(" Network Status")) + "\n" +
			content + toast,
	)
}

func deviceIcon(t string) string {
	switch t {
	case "wifi":
		return icons.String(icons.IconWifi)
	case "ethernet":
		return icons.String(icons.IconPlug)
	case "tun":
		return icons.String(icons.IconVPN)
	case "bridge":
		return icons.String(icons.IconLink)
	default:
		return icons.String(icons.IconWrench)
	}
}
