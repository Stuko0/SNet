package views

import (
	"fmt"
	"github.com/Stuko0/SNet/internal/icons"
	"github.com/Stuko0/SNet/internal/network"
	"github.com/Stuko0/SNet/internal/tui/theme"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/Stuko0/SNet/internal/i18n"
)

type savedState int

const (
	savedLoading savedState = iota
	savedIdle
	savedConnecting
	savedConfirmDelete
	savedShowingPwd
	savedDone
	savedError
)

type SavedModel struct {
	state    savedState
	conns    []network.Connection
	table    table.Model
	spinner  spinner.Model
	toast    string
	toastErr error
	err      error
	password string

	keyByRow []string

	pwdMsg    string
	pwdMsgErr bool

	filter   listFilter
	sortMode sortMode
}

func NewSaved() SavedModel {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(theme.ColorPrimary)
	return SavedModel{
		state:   savedLoading,
		spinner: s,
		filter:  newFilter(i18n.T("Search connection...")),
	}
}

func (m SavedModel) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, fetchConnections)
}

type connListMsg struct {
	conns []network.Connection
	err   error
}

type connActionMsg struct {
	action string
	name   string
	err    error
	pwd    string
}

func fetchConnections() tea.Msg {
	conns, err := network.GetConnections()
	return connListMsg{conns: conns, err: err}
}

func connectConnection(name string) tea.Msg {
	err := network.ConnectionUp(name)
	return connActionMsg{action: "connect", name: name, err: err}
}

func deleteConnection(name string) tea.Msg {
	err := network.DeleteConnection(name)
	return connActionMsg{action: "delete", name: name, err: err}
}

func fetchPassword(name string) tea.Msg {
	pwd, err := network.GetConnectionPassword(name)
	if err != nil || pwd == "" {
		return connActionMsg{action: "password", name: name, err: fmt.Errorf("%s", i18n.T("no password or not Wi-Fi"))}
	}
	return connActionMsg{action: "password", name: name, pwd: pwd, err: nil}
}

func (m SavedModel) Update(msg tea.Msg) (SavedModel, tea.Cmd) {
	switch msg := msg.(type) {

	case connListMsg:
		m.state = savedIdle
		if msg.err != nil {
			m.err = msg.err
			m.toast = errorMessage(msg.err)
			m.state = savedError
			break
		}
		m.conns = msg.conns

		m = m.rebuildTable()
		m.err = nil
		return m, nil

	case connActionMsg:
		switch msg.action {
		case "connect":
			m.state = savedDone
			if msg.err != nil {
				m.toast = fmt.Sprintf(i18n.T("Error connecting to %s: %s"), msg.name, errorMessage(msg.err))
				m.toastErr = msg.err
			} else {
				m.toast = icons.String(icons.IconCheck) + fmt.Sprintf(" Conectado a %s", msg.name)
				m.toastErr = nil

				return m, fetchConnections
			}
		case "delete":
			m.state = savedDone
			if msg.err != nil {
				m.toast = fmt.Sprintf("Error al deleteItem %s: %s", msg.name, errorMessage(msg.err))
				m.toastErr = msg.err
			} else {
				m.toast = icons.String(icons.IconCheck) + fmt.Sprintf(" Eliminada: %s", msg.name)
				m.toastErr = nil

				return m, fetchConnections
			}
		case "password":
			m.state = savedShowingPwd
			if msg.err != nil {
				m.toast = errorMessage(msg.err)
				m.toastErr = msg.err
				m.password = ""
				return m, nil
			}
			m.password = msg.pwd
		}
		return m, nil

	case RefreshMsg:
		m.state = savedLoading
		m.toast = ""
		m.toastErr = nil
		return m, tea.Batch(m.spinner.Tick, fetchConnections)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case tea.KeyMsg:
		if m.state == savedDone || m.state == savedError {
			m.state = savedIdle
			m.toast = ""
			m.toastErr = nil
			return m, nil
		}
		if m.state == savedConfirmDelete {
			return m.handleDeleteConfirm(msg)
		}
		if m.state == savedShowingPwd {
			switch msg.String() {
			case "esc", "ctrl+c":
				m.state = savedIdle
				m.password = ""
				m.pwdMsg = ""
				m.pwdMsgErr = false
			case "c":

				if m.password != "" {
					if err := clipboardCopyText(m.password); err != nil {
						m.pwdMsg = icons.String(icons.IconClose) + i18n.T(" Could not copy: ") + err.Error()
						m.pwdMsgErr = true
					} else {
						m.pwdMsg = icons.String(icons.IconCheck) + i18n.T(" Password copied to clipboard")
						m.pwdMsgErr = false
					}
				}
			}
			return m, nil
		}
		if m.state == savedIdle {
			return m.handleIdleKey(msg)
		}
	}

	return m, nil
}

func (m SavedModel) handleFilterKey(msg tea.KeyMsg) (SavedModel, tea.Cmd) {
	switch msg.String() {
	case "enter":

		m.filter.active = false
		m.filter.input.Blur()
		m = m.rebuildTable()
		return m, nil

	case "esc":

		m.filter.close()
		m = m.rebuildTable()
		return m, nil

	case "ctrl+c":
		return m, nil

	case "up":
		m.table.MoveUp(1)
		return m, nil

	case "down":
		m.table.MoveDown(1)
		return m, nil

	default:

		before := m.filter.query()
		var cmd tea.Cmd
		m.filter.input, cmd = m.filter.input.Update(msg)
		if m.filter.query() != before {
			m = m.rebuildTable()
		}
		return m, cmd
	}
}

func (m SavedModel) handleDeleteConfirm(msg tea.KeyMsg) (SavedModel, tea.Cmd) {
	switch msg.String() {
	case "enter", "y":
		name := m.getSelectedName()
		m.state = savedLoading
		return m, tea.Batch(m.spinner.Tick, func() tea.Msg {
			return deleteConnection(name)
		})
	case "esc", "n", "q":
		m.state = savedIdle
		return m, nil
	default:
		return m, nil
	}
}

func (m SavedModel) handleIdleKey(msg tea.KeyMsg) (SavedModel, tea.Cmd) {

	if m.filter.active {
		return m.handleFilterKey(msg)
	}

	sel := m.getSelectedName()

	switch msg.String() {
	case "/":
		m.filter.open()
		return m, nil

	case "s":
		m.sortMode = m.sortMode.next()
		m = m.rebuildTable()
		return m, nil
	case "enter":
		if sel == "" {
			return m, nil
		}
		m.state = savedConnecting
		return m, tea.Batch(m.spinner.Tick, func() tea.Msg {
			return connectConnection(sel)
		})

	case "d":
		if sel == "" {
			return m, nil
		}
		m.state = savedConfirmDelete
		return m, nil

	case "e":
		if sel == "" {
			return m, nil
		}
		connType := m.getSelectedType()
		return m, func() tea.Msg {
			return EditConnectionMsg{Name: sel, Type: connType}
		}

	case "p":
		if sel == "" {
			return m, nil
		}
		m.state = savedLoading
		return m, tea.Batch(m.spinner.Tick, func() tea.Msg {
			return fetchPassword(sel)
		})

	case "r":
		m.state = savedLoading
		m.toast = ""
		return m, tea.Batch(m.spinner.Tick, fetchConnections)

	case "up", "k":
		m.table.MoveUp(1)
		return m, nil

	case "down", "j":
		m.table.MoveDown(1)
		return m, nil

	case "esc":

		if !m.filter.isEmpty() {
			m.filter.close()
			m = m.rebuildTable()
		}
		return m, nil

	default:
		var cmd tea.Cmd
		m.table, cmd = m.table.Update(msg)
		return m, cmd
	}
}

func (m SavedModel) getSelectedName() string {
	idx := m.table.Cursor()
	if idx < 0 || idx >= len(m.keyByRow) {
		return ""
	}
	return m.keyByRow[idx]
}

func (m SavedModel) rebuildTable() SavedModel {
	visible := filterAndSort(
		m.conns,
		m.filter,
		m.sortMode,
		func(c network.Connection) []string { return []string{c.Name, c.Type, c.Device} },
		compareConnections,
	)
	m.table, m.keyByRow = buildConnTable(visible)
	return m
}

func compareConnections(a, b network.Connection, sortMode sortMode) bool {
	switch sortMode {
	case sortName:
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	case sortType:
		if a.Type != b.Type {
			return a.Type < b.Type
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	case sortStatus:

		if a.Active != b.Active {
			return a.Active
		}
		return strings.ToLower(a.Name) < strings.ToLower(b.Name)
	}
	return false
}

func (m SavedModel) visibleConnections() int { return len(m.keyByRow) }

func (m SavedModel) getSelectedType() string {
	selName := m.getSelectedName()
	for _, c := range m.conns {
		if c.Name == selName {
			return c.Type
		}
	}
	return ""
}

func (m SavedModel) selectedIsWiFi() bool {
	selName := m.getSelectedName()
	for _, c := range m.conns {
		if c.Name == selName {
			return c.Type == "wifi" || c.Type == "802-11-wireless"
		}
	}
	return false
}

type EditConnectionMsg struct {
	Name string
	Type string
}

const savedCardWidth = 72

func savedCard(contenido string) string {
	return theme.CardStyle.
		Width(savedCardWidth).
		Render(contenido)
}

func (m SavedModel) FilterValue() string { return m.filter.Value() }

func (m *SavedModel) SetStateIdle() { m.state = savedIdle }

func (m SavedModel) AcceptsText() bool {
	return m.state == savedIdle && m.filter.active && m.filter.input.Focused()
}

func (m SavedModel) View() string {

	if m.state == savedLoading {
		label := "Cargando connections..."
		return savedCard(
			theme.CardTitleStyle.Render(icons.String(icons.IconSaved)+i18n.T(" Saved Connections")) + "\n\n" +
				m.spinner.View() + " " + label,
		)
	}

	if m.state == savedConnecting {
		return savedCard(
			theme.CardTitleStyle.Render(icons.String(icons.IconSaved)+i18n.T(" Saved Connections")) + "\n\n" +
				m.spinner.View() + " Conectando a " + m.getSelectedName() + "...",
		)
	}

	if m.state == savedConfirmDelete {
		return m.renderDeleteConfirm()
	}

	if m.state == savedShowingPwd {
		view := m.renderTableView()

		pwd := m.renderPasswordBox()
		bloque := lipgloss.JoinVertical(lipgloss.Left, view, "", pwd)
		return lipgloss.NewStyle().MaxWidth(innerWidth).Render(bloque)
	}
	if m.state == savedDone || m.state == savedError {
		view := m.renderTableView()
		toast := m.renderToast()
		return lipgloss.JoinVertical(lipgloss.Top, view, toast)
	}

	return m.renderTableView()
}

const (
	innerWidth = 76

	pwdBoxWidth = 60

	savedTableWidth = 28 + 10 + 14 + 6 + 6
)

func (m SavedModel) renderPasswordBox() string {
	name := m.getSelectedName()
	if len([]rune(name)) > pwdBoxWidth-6 {
		name = truncatePlainToWidth(name, pwdBoxWidth-6)
	}

	header := lipgloss.NewStyle().Foreground(theme.ColorPrimary).Bold(true).
		Render(icons.String(icons.IconKey) + i18n.T(" Password for ") + name)

	var body string
	if m.password == "" {
		body = theme.WarningStyle.Render(i18n.T("No saved password for this connection"))
	} else {

		body = theme.ValueStyle.Render(wrapText(m.password, pwdBoxWidth-10))
	}

	hint := theme.OutputHintStyle.Render(i18n.T("  p: View password   c: Copy   Esc: Close"))
	if m.pwdMsg != "" {
		estilo := theme.SuccessStyle
		if m.pwdMsgErr {
			estilo = theme.ErrorStyle
		}
		hint = estilo.Render("  " + m.pwdMsg)
	}

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.ColorPrimary).
		Padding(1, 3).
		Width(pwdBoxWidth).
		Render(
			lipgloss.JoinVertical(lipgloss.Left,
				header,
				"",
				body,
				"",
				hint,
			),
		)
}

func (m SavedModel) renderTableView() string {
	title := theme.CardTitleStyle.Render(icons.String(icons.IconSaved) + i18n.T(" Saved Connections"))

	stats := fmt.Sprintf("  %d connections", len(m.conns))
	if !m.filter.isEmpty() {
		stats += fmt.Sprintf(i18n.T(" · %d of %d"), m.visibleConnections(), len(m.conns))
	}

	if ind := sortIndicator(m.sortMode); ind != "" {
		stats += " · " + ind
	}
	stats += "    "

	var searchBox string
	if m.filter.active {
		searchBox = "\n  " + theme.CardTitleStyle.Render("Search: ") + m.filter.input.View()
	}

	var body string
	if len(m.conns) == 0 {

		mensaje := lipgloss.NewStyle().Foreground(theme.ColorText).
			Render(i18n.T("No saved connections")) + "\n" +
			theme.OutputHintStyle.Render(i18n.T("Press 'r' to refresh"))
		body = "\n" + theme.TableStyle.Render(
			lipgloss.Place(savedTableWidth, 3, lipgloss.Center, lipgloss.Center, mensaje))
	} else if m.visibleConnections() == 0 {

		mensaje := lipgloss.NewStyle().Foreground(theme.ColorWarning).
			Render(i18n.T("No connections match the search")) + "\n" +
			theme.OutputHintStyle.Render(i18n.T("Esc to clear the filter"))
		body = "\n" + theme.TableStyle.Render(
			lipgloss.Place(savedTableWidth, 3, lipgloss.Center, lipgloss.Center, mensaje))
	} else {
		body = "\n" + theme.TableStyle.Render(m.table.View())
	}

	helpText := i18n.T("  ↑/↓: Navigate  Enter: Connect  /: Search  s: Sort  e: Edit  d: Delete  p: Password  r: Refresh")
	if m.filter.active {
		helpText = i18n.T("  Type to filter   Enter: Keep filter   Esc: Clear   ↑/↓: Navigate")
	}
	if m.state == savedShowingPwd {
		helpText = i18n.T("  ↑/↓: Navigate  p: View password  c: Copy  Esc: Close panel")
	}
	if m.state == savedConfirmDelete {
		helpText = "  Enter/y: Confirmar  Esc/n: Cancel"
	}

	help := theme.OutputHintStyle.Render(wrapText(helpText, savedCardWidth-6))

	return savedCard(
		title + searchBox + "\n" +
			stats + "\n" +
			body + "\n" +
			help,
	)
}

func sortIndicator(o sortMode) string {
	if o == sortNatural {
		return ""
	}
	return "sort: " + o.String()
}

func (m SavedModel) renderDeleteConfirm() string {
	sel := m.getSelectedName()
	if len([]rune(sel)) > 40 {
		sel = truncatePlainToWidth(sel, 40)
	}
	confirmBox := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(theme.ColorDanger).
		Padding(1, 2).
		Width(50).
		Render(
			lipgloss.JoinVertical(lipgloss.Center,
				lipgloss.NewStyle().Foreground(theme.ColorDanger).Bold(true).Render(icons.String(icons.IconTrash)+i18n.T("Delete connection")),
				"",
				theme.ValueStyle.Render(i18n.T("Delete \\\"")+sel+i18n.T("\\\" permanently?")),
				"",
				theme.OutputHintStyle.Render("  Enter/y: Confirmar  Esc/n: Cancel"),
			),
		)

	tableView := m.renderTableView()
	return lipgloss.JoinVertical(lipgloss.Top,
		tableView,
		"",
		confirmBox,
	)
}

func (m SavedModel) renderToast() string {
	var style lipgloss.Style
	icon := icons.String(icons.IconCheck)
	if m.toastErr != nil {
		style = theme.ErrorStyle
		icon = icons.String(icons.IconClose)
	} else {
		style = theme.SuccessStyle
	}
	return theme.ToastStyle.Render(style.Render(icon + " " + m.toast))
}

func buildConnTable(conns []network.Connection) (table.Model, []string) {

	columns := []table.Column{
		{Title: i18n.T("Name"), Width: 26},
		{Title: i18n.T("Type"), Width: 9},
		{Title: i18n.T("Device"), Width: 13},
		{Title: "Auto", Width: 5},
		{Title: "", Width: 5},
	}

	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true).
		Bold(true).
		Foreground(theme.ColorPrimary)
	s.Selected = s.Selected.
		Foreground(theme.ColorPrimary).
		Background(theme.ColorSurface).
		Bold(true)
	s.Cell = s.Cell.
		Foreground(theme.ColorText)

	t := table.New(
		table.WithColumns(columns),
		table.WithStyles(s),
		table.WithHeight(12),
	)

	var rows []table.Row
	var keys []string
	for _, c := range conns {
		status := ""
		if c.Active {
			status = "●"
		}
		auto := icons.String(icons.IconCheck)
		if !c.Autoconnect {
			auto = icons.String(icons.IconClose)
		}
		rows = append(rows, table.Row{
			truncatePlainToWidth(c.Name, 26),
			connTypeIcon(c.Type),
			truncatePlainToWidth(c.Device, 13),
			auto,
			status,
		})
		keys = append(keys, c.Name)
	}
	t.SetRows(rows)
	return t, keys
}

func connTypeIcon(t string) string {
	switch t {
	case "wifi":
		return icons.String(icons.IconWifi) + " WiFi"
	case "ethernet":
		return icons.String(icons.IconPlug) + " Eth"
	case "vpn", "openvpn":
		return icons.String(icons.IconVPN) + " VPN"
	case "wireguard":
		return icons.String(icons.IconVPN) + " WG"
	case "bridge":
		return icons.String(icons.IconLink) + " Br"
	default:
		if len(t) > 8 {
			return t[:8]
		}
		return t
	}
}

func truncateString(s string, max int) string {
	if len(s) > max {
		return s[:max-1] + "…"
	}
	if len(s) < max {
		return s + strings.Repeat(" ", max-len(s))
	}
	return s
}
