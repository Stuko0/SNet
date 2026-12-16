package views

import (
	"fmt"
	"os/exec"
	"strings"
)

func clipboardCopyText(text string) error {
	candidates := [][]string{
		{"wl-copy"},
		{"xclip", "-selection", "clipboard"},
		{"xsel", "--clipboard", "--input"},
		{"pbcopy"},
	}

	var attempts []string
	for _, args := range candidates {
		if _, err := exec.LookPath(args[0]); err != nil {
			continue
		}
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err != nil {
			attempts = append(attempts, fmt.Sprintf("%s: %v", args[0], err))
			continue
		}
		return nil
	}

	if len(attempts) == 0 {
		return fmt.Errorf("instala wl-clipboard, xclip o xsel")
	}
	return fmt.Errorf("%s", strings.Join(attempts, "; "))
}
