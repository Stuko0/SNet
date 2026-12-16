package views

import (
	"strings"

	"github.com/Stuko0/SNet/internal/icons"
	"github.com/Stuko0/SNet/internal/network"
	"github.com/Stuko0/SNet/internal/tui/theme"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Stuko0/SNet/internal/i18n"
)

type editorState int

const (
	editorLoading editorState = iota
	editorEditing
	editorSaving
	editorDone
	editorError
)

type Field struct {
	Label   string
	Setting string
	Input   textinput.Model
}

type EditorModel struct {
	state    editorState
	connName string
	connType string
	fields   []Field
	focusIdx int
	spinner  spinner.Model
	toast    string
	toastErr error
}

type editorSettingsMsg struct {
	values map[string]string
	err    error
}

func settingsToLoad(connType string) []string {
	settings := []string{"connection.id"}
	switch connType {
	case "wifi":
		settings = append(settings, "802-11-wireless.ssid", "802-11-wireless-security.psk")
	case "ethernet":
		settings = append(settings, "802-3-ethernet.mtu")
	case "vpn", "openvpn", "sstp":
		settings = append(settings, "vpn.user-name", "vpn.secrets")
	case "wireguard":
		settings = append(settings, "connection.interface-name")
	}

	settings = append(settings,
		"ipv4.method", "ipv4.addresses", "ipv4.gateway", "ipv4.dns",
		"ipv6.method", "ipv6.addresses", "ipv6.gateway", "ipv6.dns",
		"ipv4.routes", "connection.autoconnect",
	)
	return settings
}

func NewEditor(connName, connType string) EditorModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(theme.ColorPrimary)

	return EditorModel{
		state:    editorLoading,
		connName: connName,
		connType: connType,
		fields:   buildFields(connType),
		spinner:  s,
	}
}

func (m EditorModel) LoadCmd() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		func() tea.Msg {
			settings := settingsToLoad(m.connType)
			vals, err := network.GetConnectionSettings(m.connName, settings...)
			if err != nil {

				return editorSettingsMsg{values: nil, err: err}
			}
			return editorSettingsMsg{values: vals}
		},
	)
}

func buildFields(connType string) []Field {
	fields := []Field{
		{
			Label:   "Nombre",
			Setting: "connection.id",
			Input:   newInput(i18n.T("Nombre de la conexión"), false),
		},
	}

	switch connType {
	case "wifi":
		fields = append(fields,
			Field{
				Label:   "SSID",
				Setting: "802-11-wireless.ssid",
				Input:   newInput("SSID de la red", false),
			},
			Field{
				Label:   i18n.T("Contraseña"),
				Setting: "802-11-wireless-security.psk",
				Input:   newInput(i18n.T("Contraseña WiFi"), true),
			},
		)
	case "ethernet":
		fields = append(fields,
			Field{
				Label:   "MTU",
				Setting: "802-3-ethernet.mtu",
				Input:   newInput("MTU (ej: 1500)", false),
			},
		)
	case "vpn", "openvpn":
		fields = append(fields,
			Field{
				Label:   "Servidor",
				Setting: "vpn.data",
				Input:   newInput("Servidor (ej: vpn.example.com)", false),
			},
			Field{
				Label:   "Puerto",
				Setting: "vpn.data",
				Input:   newInput("Puerto (ej: 1194)", false),
			},
			Field{
				Label:   "Usuario",
				Setting: "vpn.user-name",
				Input:   newInput("Usuario VPN", false),
			},
			Field{
				Label:   i18n.T("Contraseña"),
				Setting: "vpn.secrets",
				Input:   newInput(i18n.T("Contraseña VPN"), true),
			},
		)
	case "wireguard":
		fields = append(fields,
			Field{
				Label:   "Interfaz",
				Setting: "connection.interface-name",
				Input:   newInput("Interfaz (ej: wg0)", false),
			},
		)
	case "sstp":
		fields = append(fields,
			Field{
				Label:   "Servidor",
				Setting: "vpn.data",
				Input:   newInput("Servidor (ej: vpn.example.com)", false),
			},
			Field{
				Label:   "Usuario",
				Setting: "vpn.user-name",
				Input:   newInput("Usuario SSTP", false),
			},
			Field{
				Label:   i18n.T("Contraseña"),
				Setting: "vpn.secrets",
				Input:   newInput(i18n.T("Contraseña SSTP"), true),
			},
		)
	}

	fields = append(fields,
		Field{
			Label:   "IPv4 (manual)",
			Setting: "ipv4.addresses",
			Input:   newInput(i18n.T("IP/Máscara (ej: 192.168.1.100/24)"), false),
		},
		Field{
			Label:   "Gateway",
			Setting: "ipv4.gateway",
			Input:   newInput("Gateway (ej: 192.168.1.1)", false),
		},
		Field{
			Label:   "DNS",
			Setting: "ipv4.dns",
			Input:   newInput("DNS (ej: 1.1.1.1,8.8.8.8)", false),
		},

		Field{
			Label:   "IPv6 (manual)",
			Setting: "ipv6.addresses",
			Input:   newInput(i18n.T("IPv6/Máscara (ej: 2001:db8::5/64)"), false),
		},
		Field{
			Label:   "IPv6 Gateway",
			Setting: "ipv6.gateway",
			Input:   newInput("Gateway v6 (ej: fe80::1)", false),
		},
		Field{
			Label:   "IPv6 DNS",
			Setting: "ipv6.dns",
			Input:   newInput("DNS v6 (ej: 2606:4700:4700::1111)", false),
		},
		Field{

			Label:   "Rutas",
			Setting: "ipv4.routes",
			Input:   newInput("Rutas (ej: 10.0.0.0/8 192.168.1.254)", false),
		},
		Field{
			Label:   "Autoconnect",
			Setting: "connection.autoconnect",
			Input:   newInput("yes/no", false),
		},
	)

	return fields
}

func setFieldValues(fields []Field, values map[string]string) {
	if values == nil {
		return
	}
	for i, f := range fields {
		val, ok := values[f.Setting]
		if !ok || val == "" {
			continue
		}

		if f.Setting == "vpn.data" {

			val = extractVPNDataValue(val, f.Label)
			if val == "" {
				continue
			}
		}

		if f.Setting == "vpn.secrets" {
			if strings.HasPrefix(val, "password=") {
				val = strings.TrimPrefix(val, "password=")
			}
		}

		fields[i].Input.SetValue(val)
	}
}

func extractVPNDataValue(data, label string) string {
	if data == "" {
		return ""
	}
	pairs := strings.Split(data, ",")
	for _, pair := range pairs {
		pair = strings.TrimSpace(pair)
		kv := strings.SplitN(pair, "=", 2)
		if len(kv) != 2 {
			continue
		}
		key := strings.TrimSpace(kv[0])
		val := strings.TrimSpace(kv[1])
		switch label {
		case "Servidor":
			if key == "remote" || key == "gateway" {
				return val
			}
		case "Puerto":
			if key == "port" {
				return val
			}
		}
	}
	return ""
}

func newInput(placeholder string, password bool) textinput.Model {
	ti := textinput.New()
	ti.Placeholder = placeholder
	ti.CharLimit = 128
	ti.Width = 40
	if password {
		ti.EchoMode = textinput.EchoPassword
		ti.EchoCharacter = '●'
	}
	return ti
}

type editorSaveMsg struct {
	err error
}

func saveConnection(name string, fields []Field) tea.Msg {

	valores := make(map[string]string, len(fields))
	for _, f := range fields {
		valores[f.Setting] = f.Input.Value()
	}

	dependencias := []struct {
		addrs  string
		metodo string
	}{
		{"ipv4.addresses", "ipv4.method"},
		{"ipv6.addresses", "ipv6.method"},
	}

	for _, d := range dependencias {
		if valores[d.addrs] == "" {
			continue
		}
		method := "manual"
		if err := network.ModifyConnection(name, d.metodo, method); err != nil {
			return editorSaveMsg{err: err}
		}
	}

	for _, f := range fields {
		val := f.Input.Value()
		if val == "" {
			continue
		}

		setting := f.Setting
		if setting == "vpn.secrets" {
			val = "password=" + val
		}
		if err := network.ModifyConnection(name, setting, val); err != nil {
			return editorSaveMsg{err: err}
		}
	}
	return editorSaveMsg{}
}

func (m EditorModel) Update(msg tea.Msg) (EditorModel, tea.Cmd) {
	switch msg := msg.(type) {

	case editorSettingsMsg:
		m.state = editorEditing
		if msg.values != nil {
			setFieldValues(m.fields, msg.values)
		}
		if len(m.fields) > 0 {
			m.fields[0].Input.Focus()
		}
		return m, nil

	case editorSaveMsg:
		if msg.err != nil {
			m.state = editorError
			m.toast = "Error al guardar: " + msgError(msg.err)
			m.toastErr = msg.err
		} else {
			m.state = editorDone

			m.toast = "Cambios guardados en " + m.connName
			m.toastErr = nil
		}
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case tea.KeyMsg:

		if m.state == editorDone || m.state == editorError {
			m.state = editorEditing
			m.toast = ""
			return m, nil
		}

		if m.state != editorEditing {
			return m, nil
		}

		switch msg.String() {
		case "tab", "down":
			m.focusIdx = (m.focusIdx + 1) % len(m.fields)
			m.updateFocus()
			return m, nil

		case "shift+tab", "up":
			m.focusIdx = (m.focusIdx - 1 + len(m.fields)) % len(m.fields)
			m.updateFocus()
			return m, nil

		case "enter":

			if m.focusIdx == len(m.fields)-1 {
				m.state = editorSaving
				return m, func() tea.Msg {
					return saveConnection(m.connName, m.fields)
				}
			}

			m.focusIdx = (m.focusIdx + 1) % len(m.fields)
			m.updateFocus()
			return m, nil

		default:
			field := &m.fields[m.focusIdx]
			var cmd tea.Cmd
			field.Input, cmd = field.Input.Update(msg)
			return m, cmd
		}
	}

	return m, nil
}

func (m *EditorModel) updateFocus() {
	for i := range m.fields {
		if i == m.focusIdx {
			m.fields[i].Input.Focus()
		} else {
			m.fields[i].Input.Blur()
		}
	}
}

func (m EditorModel) View() string {
	if m.state == editorLoading {
		return theme.CardStyle.Render(
			theme.CardTitleStyle.Render(icons.String(icons.IconSaved)+" Cargando: "+m.connName) + "\n\n" +
				m.spinner.View() + i18n.T(" Cargando configuración actual..."),
		)
	}

	if m.state == editorSaving {
		return theme.CardStyle.Render(
			theme.CardTitleStyle.Render(icons.String(icons.IconSaved)+" Editando: "+m.connName) + "\n\n" +
				"Guardando cambios...",
		)
	}

	title := theme.CardTitleStyle.Render(icons.String(icons.IconEdit) + "  Editando: " + m.connName)

	var fieldsView []string
	for i, f := range m.fields {
		label := theme.LabelStyle.Render(f.Label + ":")
		input := f.Input.View()

		cursor := " "
		if i == m.focusIdx {
			cursor = lipgloss.NewStyle().Foreground(theme.ColorPrimary).Render("▸")
		}

		fieldsView = append(fieldsView, cursor+" "+label+" "+input)
	}

	help := lipgloss.NewStyle().Foreground(theme.ColorSubtle).Render(
		i18n.T("  Tab/↓: Siguiente  Shift+Tab/↑: Anterior  Enter en último campo: Guardar  Esc: Volver"),
	)

	var toast string
	if m.state == editorDone || m.state == editorError {
		style := theme.SuccessStyle
		icon := icons.String(icons.IconCheck)
		if m.toastErr != nil {
			style = theme.ErrorStyle
			icon = icons.String(icons.IconClose)
		}
		toast = "\n" + theme.ToastStyle.Render(style.Render(icon+" "+m.toast))
	}

	return theme.CardStyle.Render(
		title + "\n\n" +
			lipgloss.JoinVertical(lipgloss.Left, fieldsView...) + "\n\n" +
			help +
			toast,
	)
}

func (m EditorModel) Init() tea.Cmd { return nil }

func (m EditorModel) IsDone() bool { return m.state == editorDone || m.state == editorError }
func (m EditorModel) AceptaTexto() bool {
	if m.state != editorEditing || len(m.fields) == 0 {
		return false
	}
	return m.fields[m.focusIdx].Input.Focused()
}
func (m EditorModel) ConnName() string { return m.connName }
