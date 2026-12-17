package network

import (
	"strings"
	"sync"
)

var (
	radioMu       sync.RWMutex
	wifiEnabledFn = func() bool { return isWiFiEnabledReal() }
	radioToggleFn = func(enable bool) error { return radioToggleWiFiReal(enable) }
	wifiDeviceFn  = func() string { return getWiFiDeviceReal() }
)

func SetRadioHooks(
	enabled func() bool,
	toggle func(enable bool) error,
	device func() string,
) func() {
	radioMu.Lock()
	prevEnabled, prevToggle, prevDevice := wifiEnabledFn, radioToggleFn, wifiDeviceFn
	if enabled != nil {
		wifiEnabledFn = enabled
	}
	if toggle != nil {
		radioToggleFn = toggle
	}
	if device != nil {
		wifiDeviceFn = device
	}
	radioMu.Unlock()

	return func() {
		radioMu.Lock()
		wifiEnabledFn, radioToggleFn, wifiDeviceFn = prevEnabled, prevToggle, prevDevice
		radioMu.Unlock()
	}
}

func GetWiFiDevice() string {
	radioMu.RLock()
	fn := wifiDeviceFn
	radioMu.RUnlock()
	return fn()
}

func IsWiFiEnabled() bool {
	radioMu.RLock()
	fn := wifiEnabledFn
	radioMu.RUnlock()
	return fn()
}

func RadioToggleWiFi(enable bool) error {
	radioMu.RLock()
	fn := radioToggleFn
	radioMu.RUnlock()
	return fn(enable)
}

func getWiFiDeviceReal() string {
	state, err := GetActiveConnection()
	if err != nil {
		return ""
	}
	if state.ActiveType == "wifi" {
		return state.ActiveDevice
	}

	out, err := runCmd("-t", "-f", "DEVICE,TYPE", "device", "status")
	if err != nil {
		return ""
	}
	for _, line := range parseLines(out) {
		parts := splitLine(line)
		if len(parts) >= 2 && parts[1] == "wifi" {
			return parts[0]
		}
	}
	return ""
}

func isWiFiEnabledReal() bool {
	out, err := runCmd("-t", "-f", "WIFI", "general", "status")
	if err != nil {
		return false
	}
	return out == "enabled"
}

func radioToggleWiFiReal(enable bool) error {
	action := "off"
	if enable {
		action = "on"
	}
	_, err := runCmd("radio", "wifi", action)
	return err
}

func parseLines(s string) []string {
	return strings.Split(strings.TrimSpace(s), "\n")
}

func splitLine(s string) []string {
	return strings.Split(s, ":")
}
