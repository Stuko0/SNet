package views

import (
	"strings"

	"github.com/Stuko0/SNet/internal/network"
	"github.com/Stuko0/SNet/internal/tui/theme"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

func visibleWidth(s string) int {
	return lipgloss.Width(s)
}

func truncateToWidth(s string, max int) string {
	if max <= 0 {
		return ""
	}
	if visibleWidth(s) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	var b strings.Builder
	used := 0
	limit := max - 1
	for _, r := range s {
		w := lipgloss.Width(string(r))
		if used+w > limit {
			break
		}
		b.WriteRune(r)
		used += w
	}
	return b.String() + "…"
}

func truncatePlainToWidth(s string, max int) string {
	if max <= 0 {
		return ""
	}
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max == 1 {
		return "…"
	}
	return string(r[:max-1]) + "…"
}

func errorMessage(err error) string {
	if err == nil {
		return ""
	}
	return network.UserMessage(err)
}

func isTimeout(err error) bool {
	if err == nil {
		return false
	}
	return network.UserMessage(err) == network.MsgTimeout
}

func newInputRow(focused bool, label string, input textinput.Model) string {
	cursor := "  "
	if focused {
		cursor = lipgloss.NewStyle().Foreground(theme.ColorPrimary).Render("▸ ")
	}
	text := theme.LabelStyle.Render(label+":") + " " + input.View()
	return truncateToWidth(cursor+text, 72)
}

func wrapText(s string, width int) string {
	if width <= 1 {
		return s
	}

	var output []string
	for _, paragraph := range strings.Split(s, "\n") {
		words := strings.Fields(paragraph)
		if len(words) == 0 {
			output = append(output, "")
			continue
		}
		line := ""
		for _, p := range words {
			candidate := p
			if line != "" {
				candidate = line + " " + p
			}
			if len([]rune(candidate)) <= width {
				line = candidate
				continue
			}
			if line != "" {
				output = append(output, line)
			}

			remainder := []rune(p)
			for len(remainder) > width {
				output = append(output, string(remainder[:width]))
				remainder = remainder[width:]
			}
			line = string(remainder)
		}
		if line != "" {
			output = append(output, line)
		}
	}
	return strings.Join(output, "\n")
}
