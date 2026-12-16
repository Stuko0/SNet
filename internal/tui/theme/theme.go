package theme

import (
	"github.com/Stuko0/SNet/internal/i18n"
	"github.com/charmbracelet/lipgloss"
	"github.com/lrstanley/go-nf/glyphs/fa"
)

var (
	ColorPrimary   = lipgloss.AdaptiveColor{Light: "#907aa9", Dark: "#c4a7e7"}
	ColorSecondary = lipgloss.AdaptiveColor{Light: "#56949f", Dark: "#9ccfd8"}
	ColorDanger    = lipgloss.AdaptiveColor{Light: "#b4637a", Dark: "#eb6f92"}
	ColorWarning   = lipgloss.AdaptiveColor{Light: "#ea9d34", Dark: "#f6c177"}
	ColorMuted     = lipgloss.AdaptiveColor{Light: "#9893a5", Dark: "#6e6a86"}
	ColorText      = lipgloss.AdaptiveColor{Light: "#575279", Dark: "#e0def4"}
	ColorSubtle    = lipgloss.AdaptiveColor{Light: "#797593", Dark: "#908caa"}
	ColorSurface   = lipgloss.AdaptiveColor{Light: "#fffaf3", Dark: "#2a273f"}
	ColorBorder    = lipgloss.AdaptiveColor{Light: "#f2e9e1", Dark: "#393552"}
)

var (
	AppStyle = lipgloss.NewStyle().
			Padding(0, 1)

	TitleStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true).
			MarginLeft(1)

	LogoStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true)

	TabStyle = lipgloss.NewStyle().
			Padding(0, 2, 0, 0).
			Foreground(ColorSubtle)

	ActiveTabStyle = lipgloss.NewStyle().
			Padding(0, 2, 0, 0).
			Foreground(lipgloss.AdaptiveColor{Light: "#faf4ed", Dark: "#232136"}).
			Background(ColorPrimary).
			Bold(true)

	TabSeparator = lipgloss.NewStyle().
			Foreground(ColorBorder).
			SetString("│")

	FooterStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary)

	FooterKeyStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true)

	FooterDescStyle = lipgloss.NewStyle().
			Foreground(ColorSubtle)

	CardStyle = lipgloss.NewStyle().
			Border(lipgloss.ThickBorder()).
			BorderForeground(ColorBorder).
			Padding(1, 2).
			MarginBottom(1)

	CardTitleStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true).
			MarginBottom(1)

	LabelStyle = lipgloss.NewStyle().
			Foreground(ColorSubtle).
			Width(14).
			Align(lipgloss.Right)

	ValueStyle = lipgloss.NewStyle().
			Foreground(ColorText)

	StatusOnline  = lipgloss.NewStyle().Foreground(ColorSecondary).SetString("●")
	StatusOffline = lipgloss.NewStyle().Foreground(ColorDanger).SetString("●")
	StatusLimited = lipgloss.NewStyle().Foreground(ColorWarning).SetString("●")

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ColorDanger).
			Bold(true)

	SuccessStyle = lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Bold(true)

	WarningStyle = lipgloss.NewStyle().
			Foreground(ColorWarning).
			Bold(true)

	HelpStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorBorder).
			Padding(1, 2)

	HelpKeyStyle = lipgloss.NewStyle().
			Foreground(ColorPrimary).
			Bold(true)

	HelpDescStyle = lipgloss.NewStyle().
			Foreground(ColorText)

	ToastStyle = lipgloss.NewStyle().
			Padding(0, 2).
			MarginTop(1)

	TableStyle = lipgloss.NewStyle().
			MarginLeft(2).
			MarginRight(2)

	OutputHintStyle = lipgloss.NewStyle().
			Foreground(ColorSubtle)
)

var TabTitles = []string{
	" " + fa.Terminal.String() + i18n.T(" Status "),
	" " + fa.Signal.String() + " Wi-Fi  ",
	" " + fa.Database.String() + i18n.T(" Saved "),
	" " + fa.Shield.String() + " VPN   ",
	" " + fa.Bolt.String() + i18n.T(" Hotspot "),
}
