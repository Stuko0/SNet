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

func cortarPorAncho(s string, max int) string {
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

func cortarPorAnchoPlano(s string, max int) string {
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

func msgError(err error) string {
	if err == nil {
		return ""
	}
	return network.UserMessage(err)
}

func esTimeout(err error) bool {
	if err == nil {
		return false
	}
	return network.UserMessage(err) == network.MsgTimeout
}

func nuevaFilaInput(focused bool, label string, input textinput.Model) string {
	cursor := "  "
	if focused {
		cursor = lipgloss.NewStyle().Foreground(theme.ColorPrimary).Render("▸ ")
	}
	texto := theme.LabelStyle.Render(label+":") + " " + input.View()
	return cortarPorAncho(cursor+texto, 72)
}

func wrapTexto(s string, ancho int) string {
	if ancho <= 1 {
		return s
	}

	var salida []string
	for _, parrafo := range strings.Split(s, "\n") {
		palabras := strings.Fields(parrafo)
		if len(palabras) == 0 {
			salida = append(salida, "")
			continue
		}
		linea := ""
		for _, p := range palabras {
			candidata := p
			if linea != "" {
				candidata = linea + " " + p
			}
			if len([]rune(candidata)) <= ancho {
				linea = candidata
				continue
			}
			if linea != "" {
				salida = append(salida, linea)
			}

			resto := []rune(p)
			for len(resto) > ancho {
				salida = append(salida, string(resto[:ancho]))
				resto = resto[ancho:]
			}
			linea = string(resto)
		}
		if linea != "" {
			salida = append(salida, linea)
		}
	}
	return strings.Join(salida, "\n")
}
