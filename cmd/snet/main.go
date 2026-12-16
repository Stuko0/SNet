package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/Stuko0/SNet/internal/tui"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/Stuko0/SNet/internal/i18n"
)

func main() {

	if !commandExists("nmcli") {
		fmt.Fprintln(os.Stderr, i18n.T("Error: nmcli no está instalado."))
		fmt.Fprintln(os.Stderr, i18n.T("Instálalo con: sudo dnf install NetworkManager-cli"))
		os.Exit(1)
	}

	escribirConfig := func() {}

	m := tui.NewModel()
	escribirConfig = m.SaveConfigHook()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-sig
		escribirConfig()
		os.Exit(0)
	}()

	p := tea.NewProgram(
		m,
		tea.WithAltScreen(),
		tea.WithMouseCellMotion(),
	)

	if _, err := p.Run(); err != nil {

		escribirConfig()
		fmt.Fprintf(os.Stderr, i18n.T("Error al ejecutar SNet: %v\n"), err)
		os.Exit(1)
	}
	escribirConfig()
}

func commandExists(cmd string) bool {
	_, err := exec.LookPath(cmd)
	return err == nil
}
