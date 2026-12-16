package views

import (
	"fmt"
	"os/exec"
	"strings"
)

func clipboardCopy(texto string) error {
	candidatos := [][]string{
		{"wl-copy"},
		{"xclip", "-selection", "clipboard"},
		{"xsel", "--clipboard", "--input"},
		{"pbcopy"},
	}

	var intentos []string
	for _, args := range candidatos {
		if _, err := exec.LookPath(args[0]); err != nil {
			continue
		}
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdin = strings.NewReader(texto)
		if err := cmd.Run(); err != nil {
			intentos = append(intentos, fmt.Sprintf("%s: %v", args[0], err))
			continue
		}
		return nil
	}

	if len(intentos) == 0 {
		return fmt.Errorf("instala wl-clipboard, xclip o xsel")
	}
	return fmt.Errorf("%s", strings.Join(intentos, "; "))
}
