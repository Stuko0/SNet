package network

import (
	"reflect"
	"testing"
)

func TestTerseDeviceField(t *testing.T) {
	cases := []struct {
		line    string
		wantKey string
		wantVal string
	}{
		{"IP4.ADDRESS:192.168.1.10/24", "IP4.ADDRESS", "192.168.1.10/24"},
		{"IP4.ADDRESS[1]:192.168.1.10/24", "IP4.ADDRESS", "192.168.1.10/24"},
		{"IP4.GATEWAY:", "IP4.GATEWAY", ""},
		{"IP4.DNS[2]:8.8.8.8", "IP4.DNS", "8.8.8.8"},
		{"GENERAL.SPEED:1000", "GENERAL.SPEED", "1000"},
		{"WIFI.SIGNAL:75", "WIFI.SIGNAL", "75"},
		{"no separator", "", ""},
	}
	for _, c := range cases {
		key, val := terseDeviceField(c.line)
		if key != c.wantKey || val != c.wantVal {
			t.Errorf("terseDeviceField(%q) = (%q, %q), expected (%q, %q)",
				c.line, key, val, c.wantKey, c.wantVal)
		}
	}
}
func TestParseDeviceState(t *testing.T) {
	devInfo := "GENERAL.STATE:100 (connected)\n" +
		"IP4.ADDRESS[1]:10.0.0.5/24\n" +
		"IP4.GATEWAY:10.0.0.1\n" +
		"IP4.DNS[1]:1.1.1.1\n" +
		"IP4.DNS[2]:8.8.8.8\n" +
		"GENERAL.SPEED:300\n" +
		"WIFI.SIGNAL:67\n"

	state := &NetworkState{}
	for _, line := range splitLines(devInfo) {
		key, val := terseDeviceField(line)
		switch key {
		case "IP4.ADDRESS":
			state.IPAddress = val
		case "IP4.GATEWAY":
			state.Gateway = val
		case "IP4.DNS":
			if val != "" {
				state.DNSServers = append(state.DNSServers, val)
			}
		case "GENERAL.SPEED":
			state.Speed = val
		case "WIFI.SIGNAL":
			scanInt(val, &state.SignalStrength)
		}
	}

	if state.IPAddress != "10.0.0.5/24" || state.Gateway != "10.0.0.1" ||
		state.Speed != "300" || state.SignalStrength != 67 {
		t.Errorf("parse incompleto: %+v", state)
	}
	if want := []string{"1.1.1.1", "8.8.8.8"}; !reflect.DeepEqual(state.DNSServers, want) {
		t.Errorf("DNS = %v, expected %v", state.DNSServers, want)
	}
}

func splitLines(s string) []string {
	var out []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, s[start:i])
			start = i + 1
		}
	}
	return append(out, s[start:])
}

func scanInt(s string, dst *int) {
	for _, r := range s {
		if r < '0' || r > '9' {
			return
		}
		*dst = *dst*10 + int(r-'0')
	}
}
