package i18n

import (
	"os"
	"strings"
)

type Lang string

const (
	Spanish Lang = "es"
	English Lang = "en"
)

var current = detect()

func detect() Lang {
	locale := os.Getenv("LC_ALL")
	if locale == "" {
		locale = os.Getenv("LC_MESSAGES")
	}
	if locale == "" {
		locale = os.Getenv("LANG")
	}
	if locale == "" {
		locale = os.Getenv("LANGUAGE")
	}
	code := strings.ToLower(strings.TrimSpace(locale))
	if code == "" || code == "c" || code == "posix" {
		return English
	}
	if strings.HasPrefix(code, "es") || strings.HasPrefix(code, "spa") {
		return Spanish
	}
	return English
}

func Current() Lang { return current }

func IsSpanish() bool { return current == Spanish }

const (
	KeyNoPermission  = "No permission to modify the network. Add your user to the 'network' group or authenticate with polkit."
	KeyBadPassword   = "Incorrect password or the network security method does not match."
	KeyNotFound      = "Network or connection not found. It may be out of range or have been removed."
	KeyTimeout       = "NetworkManager did not respond in time. Retry or check the status with 'nmcli general status'."
	KeyHardwareBusy  = "The Wi-Fi adapter cannot host a hotspot while connected to a network."
	KeyAlreadyActive = "The connection was already active."
	KeyNoNM          = "Cannot contact NetworkManager. Check that the service is running."
	KeyGeneric       = "NetworkManager rejected the operation"
)

func T(s string) string {
	if current == Spanish {
		if v, ok := es[s]; ok {
			return v
		}
	}
	return s
}
