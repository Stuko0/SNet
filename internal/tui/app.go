package tui

import (
	"strings"

	"github.com/Stuko0/SNet/internal/config"
	"github.com/Stuko0/SNet/internal/tui/theme"
	"github.com/Stuko0/SNet/internal/tui/views"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/Stuko0/SNet/internal/icons"

	"github.com/Stuko0/SNet/internal/i18n"
)

const (
	appPadding = 1

	maxContentWidth = 100

	minContentWidth = 76
)

type Model struct {
	width     int
	height    int
	ready     bool
	activeTab int

	cfg *config.Config

	dashboard views.DashboardModel
	wifiList  views.WifiListModel
	saved     views.SavedModel
	vpnList   views.VPNListModel
	hotspot   views.HotspotModel

	editor *views.EditorModel

	showHelp bool
	quitting bool
}

func NewModel() Model {

	cfg, err := config.LoadConfig()
	if err != nil || cfg == nil {
		cfg = config.Default()
	}

	return Model{
		cfg:       cfg,
		activeTab: cfg.LastTab,
		dashboard: views.NewDashboard(),
		wifiList:  views.NewWifiList(),
		saved:     views.NewSaved(),
		vpnList:   views.NewVPNList(),
		hotspot:   views.NewHotspot(),
	}
}

func (m Model) saveConfig() {
	if m.cfg == nil {
		return
	}
	m.cfg.LastTab = m.activeTab
	_ = config.SaveConfig(m.cfg)
}

func (m Model) SaveConfigHook() func() {
	return func() { m.saveConfig() }
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.dashboard.Init(),
		m.wifiList.Init(),
		m.saved.Init(),
		m.vpnList.Init(),
		m.hotspot.Init(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	if m.editor != nil {
		return m.updateEditor(msg)
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.ready = true
		return m, nil

	case views.EditConnectionMsg:
		editor := views.NewEditor(msg.Name, msg.Type)
		loadCmd := editor.LoadCmd()
		m.editor = &editor
		return m, loadCmd

	case tea.KeyMsg:
		if m.showHelp {
			switch {
			case keyMatches(msg, Keys.Help), keyMatches(msg, Keys.Escape):
				m.showHelp = false
				return m, nil
			}
		}

		if m.quitting {
			switch {
			case keyMatches(msg, Keys.Quit):

				m.saveConfig()
				return m, tea.Quit
			default:
				m.quitting = false
				return m, nil
			}
		}

		switch {
		case m.activeViewAcceptsText():
			break

		case keyMatches(msg, Keys.Quit):
			m.quitting = true
			return m, nil

		case keyMatches(msg, Keys.Help):
			if m.helpBlocked() {

				break
			}
			m.showHelp = true
			return m, nil

		case keyMatches(msg, Keys.Tab):
			m.activeTab = (m.activeTab + 1) % len(theme.TabTitles)
			m.saveConfig()
			return m, func() tea.Msg { return views.RefreshMsg{} }

		case keyMatches(msg, Keys.ShiftTab):
			m.activeTab = (m.activeTab - 1 + len(theme.TabTitles)) % len(theme.TabTitles)
			m.saveConfig()
			return m, func() tea.Msg { return views.RefreshMsg{} }

		case keyMatches(msg, Keys.Refresh):
			return m, func() tea.Msg {
				return views.RefreshMsg{}
			}
		}

	case tea.MouseMsg:
		if msg.Action == tea.MouseActionRelease && msg.Button == tea.MouseButtonLeft {
			if msg.Y == 1 {
				x := 1
				for i, t := range theme.TabTitles {
					var w int
					if i == m.activeTab {
						w = lipgloss.Width(theme.ActiveTabStyle.Render(t))
					} else {
						w = lipgloss.Width(theme.TabStyle.Render(t))
					}
					if msg.X >= x && msg.X < x+w {
						if m.activeTab != i {
							m.activeTab = i
							m.saveConfig()
							return m, func() tea.Msg { return views.RefreshMsg{} }
						}
						break
					}
					x += w
				}
			}
		}
	}

	var cmds []tea.Cmd

	isLocal := false
	switch msg.(type) {
	case tea.KeyMsg, views.RefreshMsg:
		isLocal = true
	}

	if isLocal {
		var cmd tea.Cmd
		switch m.activeTab {
		case 0:
			m.dashboard, cmd = m.dashboard.Update(msg)
		case 1:
			m.wifiList, cmd = m.wifiList.Update(msg)
		case 2:
			m.saved, cmd = m.saved.Update(msg)
		case 3:
			m.vpnList, cmd = m.vpnList.Update(msg)
		case 4:
			m.hotspot, cmd = m.hotspot.Update(msg)
		}
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	} else {

		var cmd tea.Cmd
		m.dashboard, cmd = m.dashboard.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}

		m.wifiList, cmd = m.wifiList.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}

		m.saved, cmd = m.saved.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}

		m.vpnList, cmd = m.vpnList.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}

		m.hotspot, cmd = m.hotspot.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

func (m Model) activeViewAcceptsText() bool {
	switch m.activeTab {
	case 1:
		return m.wifiList.AcceptsText()
	case 2:
		return m.saved.AcceptsText()
	case 3:
		return m.vpnList.AcceptsText()
	case 4:
		return m.hotspot.AcceptsText()
	}
	return false
}

func (m Model) helpBlocked() bool {
	switch m.activeTab {
	case 1:
		return m.wifiList.IsPasswordState()
	case 3:
		return m.vpnList.IsAdding()
	}
	return false
}

func (m Model) updateEditor(msg tea.Msg) (tea.Model, tea.Cmd) {

	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if keyMatches(keyMsg, Keys.Escape) && !m.editor.IsDone() {
			m.editor = nil
			return m, nil
		}

		if keyMatches(keyMsg, Keys.Quit) {
			m.quitting = true
			return m, nil
		}
	}

	var cmd tea.Cmd
	updatedEditor, cmd := m.editor.Update(msg)
	m.editor = &updatedEditor

	if m.editor.IsDone() {
		if keyMsg, ok := msg.(tea.KeyMsg); ok && keyMatches(keyMsg, Keys.Escape) {
			m.editor = nil
			return m, func() tea.Msg { return views.RefreshMsg{} }
		}

	}

	return m, cmd
}

func (m Model) View() string {
	if !m.ready {
		return lipgloss.NewStyle().Width(80).Height(24).
			Align(lipgloss.Center, lipgloss.Center).
			Render("Inicializando SNet...")
	}

	tabRow := renderTabs(m.activeTab)

	contentWidth := m.width - 2*appPadding
	if contentWidth > maxContentWidth {
		contentWidth = maxContentWidth
	}
	if contentWidth < minContentWidth {
		contentWidth = minContentWidth
	}

	if tabWidth := lipgloss.Width(renderTabs(0)); tabWidth > contentWidth {
		contentWidth = tabWidth
	}

	var content string
	switch m.activeTab {
	case 0:
		content = m.dashboard.View()
	case 1:
		content = m.wifiList.View()
	case 2:
		content = m.saved.View()
	case 3:
		content = m.vpnList.View()
	case 4:
		content = m.hotspot.View()
	}

	content = lipgloss.NewStyle().
		Width(contentWidth).
		MaxWidth(contentWidth).
		Render(content)

	header := m.renderHeader(contentWidth)
	footer := renderFooter(m.quitting, m.showHelp, m.activeTab, contentWidth)

	normalize := func(s string) string {
		lines := strings.Split(s, "\n")
		for i, l := range lines {
			if w := lipgloss.Width(l); w < contentWidth {
				lines[i] = l + strings.Repeat(" ", contentWidth-w)
			}
		}
		return strings.Join(lines, "\n")
	}

	inner := lipgloss.JoinVertical(lipgloss.Left,
		normalize(header),
		normalize(tabRow),
		normalize(content),
		normalize(footer),
	)

	if m.width > contentWidth+2*appPadding {
		inner = lipgloss.Place(m.width-2*appPadding, 0,
			lipgloss.Center, lipgloss.Top, inner)
	}

	if m.editor != nil {
		return lipgloss.Place(m.width, m.height,
			lipgloss.Center, lipgloss.Center,
			m.editor.View(),
		)
	}

	if m.showHelp {
		return renderHelp(m.width, m.height)
	}

	if m.quitting {
		return lipgloss.Place(m.width, m.height,
			lipgloss.Center, lipgloss.Center,
			m.renderQuitConfirm(),
		)
	}

	return theme.AppStyle.Render(inner)
}

func (m Model) renderHeader(width int) string {
	izq := lipgloss.JoinHorizontal(lipgloss.Center,
		theme.LogoStyle.Render(icons.String(icons.IconLogo)+" SNet"),
		theme.TitleStyle.Render("v0.1.0"),
	)
	der := theme.LabelStyle.Render("NetworkManager TUI")

	der = lipgloss.NewStyle().Foreground(theme.ColorSubtle).Render("NetworkManager TUI")

	espacio := width - lipgloss.Width(izq) - lipgloss.Width(der)
	if espacio < 1 {
		espacio = 1
	}
	return lipgloss.JoinHorizontal(lipgloss.Center,
		izq,
		lipgloss.NewStyle().Width(espacio).Render(""),
		der,
	)
}

func (m Model) renderQuitConfirm() string {
	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.ColorDanger).
		Padding(1, 2).
		Width(40).
		Render(
			lipgloss.JoinVertical(lipgloss.Center,
				lipgloss.NewStyle().Foreground(theme.ColorDanger).Bold(true).Render(i18n.T("Quit SNet?")),
				"",
				i18n.T("Press ")+keyStyle("Ctrl+q")+i18n.T(" to confirm"),
				i18n.T("or any other key to cancel."),
			),
		)
}

func renderTabs(active int) string {
	var tabs []string
	for i, title := range theme.TabTitles {
		if i == active {
			tabs = append(tabs, theme.ActiveTabStyle.Render(title))
		} else {
			tabs = append(tabs, theme.TabStyle.Render(title))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
}

func renderFooter(quitting bool, showHelp bool, activeTab int, width int) string {
	if showHelp {
		return theme.FooterStyle.Width(width).
			Render(i18n.T("Press ? or Esc to close help"))
	}
	if quitting {
		return ""
	}

	var keys []struct{ key, desc string }

	switch activeTab {
	case 0:
		keys = []struct{ key, desc string }{
			{"x", "Desconectar"},
			{"w", "Wi-Fi on/off"},
			{"r", "Refresh"},
			{"Tab", "Navigate"},
			{"?", "Help"},
			{"Ctrl+q", "Salir"},
		}
	case 1:
		keys = []struct{ key, desc string }{
			{"↑/↓", "Navigate"},
			{"Enter", "Connect"},
			{"r", "Search"},
			{"Tab", i18n.T("Next")},
			{"?", "Help"},
		}
	case 2:
		keys = []struct{ key, desc string }{
			{"↑/↓", "Navigate"},
			{"Enter", "Connect"},
			{"/", "Search"},
			{"s", "Ordenar"},
			{"e", "Edit"},
			{"d", "Delete"},
			{"p", i18n.T("Password")},
			{"r", "Refresh"},
			{"?", "Help"},
		}
	case 3:
		keys = []struct{ key, desc string }{
			{"↑/↓", "Navigate"},
			{"Enter", "Connect/Desconectar"},
			{"e", "Edit"},
			{"Ctrl+n", "Nueva VPN"},
			{"r", "Refresh"},
			{"?", "Help"},
		}
	case 4:
		keys = []struct{ key, desc string }{
			{"Tab/↓", "Navigate"},
			{"Enter", "Iniciar/Detener"},
			{"←/→", "Banda"},
			{"r", "Refresh"},
			{"?", "Help"},
		}
	default:
		keys = []struct{ key, desc string }{
			{"Tab", "Navigate"},
			{"r", "Refresh"},
			{"?", "Help"},
			{"Ctrl+q", "Salir"},
		}
	}

	const sep = " "
	usado := 0
	var parts []string
	for _, k := range keys {
		bloque := theme.FooterKeyStyle.Render(" "+k.key+" ") +
			theme.FooterDescStyle.Render(" "+k.desc+" ")
		w := lipgloss.Width(bloque) + len(sep)
		if usado+w > width {
			break
		}
		parts = append(parts, bloque)
		usado += w
	}

	line := lipgloss.JoinHorizontal(lipgloss.Center, parts...)
	if n := len(parts); n < len(keys) {
		line += theme.FooterDescStyle.Render("…")
	}

	line = ansi.Truncate(line, width, "…")
	if w := lipgloss.Width(line); w < width {
		line += strings.Repeat(" ", width-w)
	}
	return theme.FooterStyle.Render(line)
}

func renderHelp(width, height int) string {
	helpContent := theme.HelpStyle.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			lipgloss.NewStyle().Foreground(theme.ColorPrimary).Bold(true).Render("SNet Help"),
			"",
			i18n.T("  Navigation:"),
			helpRow("Tab / Shift+Tab", i18n.T("Switch between views")),
			helpRow("↑ / ↓ / k / j", i18n.T("Navigate lists")),
			helpRow("Enter", i18n.T("Select / connect")),
			"",
			"  Acciones:",
			helpRow("r", i18n.T("Refresh status / scan")),
			helpRow("/", i18n.T("Search the list (Esc clears)")),
			helpRow("s", i18n.T("Change the list sort order")),
			helpRow("x", i18n.T("Disconnect the active connection (Status)")),
			helpRow("w", i18n.T("Turn Wi-Fi radio on/off (Status)")),
			helpRow("e", i18n.T("Edit connection")),
			helpRow("d", i18n.T("Delete connection")),
			helpRow("p", i18n.T("View saved password (Wi-Fi)")),
			helpRow("c", i18n.T("Copy the displayed password")),
			helpRow("Ctrl+n", i18n.T("New (network / VPN / hotspot)")),
			"",
			"  Notas:",
			helpRow(i18n.T("Saved"), i18n.T("press 'e' to open the connection editor")),
			helpRow("VPN", i18n.T("Enter advances a field; on the last one, it creates (Ctrl+s always)")),
			helpRow(i18n.T("Hotspot"), i18n.T("←/→ changes the band; requires 8+ characters")),
			"",
			"  General:",
			helpRow("?", i18n.T("Show this help")),
			helpRow("Ctrl+q / q", i18n.T("Salir")),
			"",
			lipgloss.NewStyle().Foreground(theme.ColorSubtle).Render(i18n.T("Press ? or Esc to close")),
		),
	)
	return lipgloss.Place(width, height,
		lipgloss.Center, lipgloss.Center,
		helpContent,
	)
}

func helpRow(key, desc string) string {
	return "  " + theme.HelpKeyStyle.Render(key) + "  " + theme.HelpDescStyle.Render(desc)
}

func keyStyle(k string) string {
	return theme.HelpKeyStyle.Render(k)
}

func keyMatches(msg tea.KeyMsg, binding key.Binding) bool {
	return key.Matches(msg, binding)
}
