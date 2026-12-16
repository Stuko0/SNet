package network

import (
	"reflect"
	"testing"
)

func TestSplitTerseDesescapa(t *testing.T) {
	cases := []struct {
		in   string
		want []string
		desc string
	}{
		{"a:b:c", []string{"a", "b", "c"}, "no escapes"},
		{`Casa\:5G:802-11-wireless`, []string{"Casa:5G", "802-11-wireless"}, "colon in the name"},
		{`WiFi\: invitados:wifi:conectado`, []string{"WiFi: invitados", "wifi", "conectado"}, "colon with space"},
		{`back\\slash:wifi`, []string{`back\slash`, "wifi"}, "barra invertida escapada"},
		{`a\\\:b:c`, []string{`a\:b`, "c"}, "escaped backslash followed by escaped colon"},
		{``, []string{""}, "empty"},
		{`:`, []string{"", ""}, "separator only"},
		{`foo\:bar`, []string{"foo:bar"}, "no extra field"},
		{`trailing\`, []string{`trailing\`}, "barra final suelta"},
		{`Casa:AA\:BB\:CC:WPA2:90`, []string{"Casa", "AA:BB:CC", "WPA2", "90"}, "BSSID with colons"},
	}
	for _, c := range cases {
		got := splitTerse(c.in)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: splitTerse(%q) = %#v, expected %#v", c.desc, c.in, got, c.want)
		}
	}
}

func TestSplitTerseNoRompeElCasoComun(t *testing.T) {
	lines := []string{
		"Blacksoul cafe:802-11-wireless:wlan0:yes",
		"tailscale0:tun:tailscale0:yes",
		"lo:loopback:lo:yes",
		"wlan0:wifi:connected:Casa",
	}
	for _, l := range lines {
		got := splitTerse(l)
		want := splitSimple(l)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("splitTerse(%q) = %#v, expected %#v (igual que Split)", l, got, want)
		}
	}
}

func TestSplitTerseNPreservesValuesWithColons(t *testing.T) {
	cases := []struct {
		in   string
		n    int
		want []string
	}{
		{"802-11-wireless.ssid:Casa", 2, []string{"802-11-wireless.ssid", "Casa"}},
		{"ipv4.dns:1.1.1.1,8.8.8.8", 2, []string{"ipv4.dns", "1.1.1.1,8.8.8.8"}},
		{"vpn.data:remote=vpn.example.com,port=1194", 2, []string{"vpn.data", "remote=vpn.example.com,port=1194"}},
		{`a:b\:c`, 2, []string{"a", "b:c"}},
		{"solo-un-campo", 2, []string{"solo-un-campo"}},
	}
	for _, c := range cases {
		got := splitTerseN(c.in, c.n)
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("splitTerseN(%q, %d) = %#v, expected %#v", c.in, c.n, got, c.want)
		}
	}
}

func splitSimple(s string) []string {
	var parts []string
	cur := ""
	for _, r := range s {
		if r == ':' {
			parts = append(parts, cur)
			cur = ""
			continue
		}
		cur += string(r)
	}
	return append(parts, cur)
}
