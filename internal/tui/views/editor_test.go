package views

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func nmcliFalso(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	log := filepath.Join(dir, "calls.log")

	script := `#!/bin/bash
echo "$*" >> ` + log + `
if [ "$1" = "--version" ]; then echo "nmcli fake"; exit 0; fi
case "$*" in
  *"connection show"*)
    # Preloaded test values, including IPv6.
    printf '802-11-wireless-security.psk:secreto\n'
    printf 'ipv4.method:auto\n'
    printf 'ipv4.addresses:192.168.1.50/24\n'
    printf 'ipv6.method:auto\n'
    printf 'connection.autoconnect:yes\n'
    ;;
  *) : ;;
esac
`
	path := filepath.Join(dir, "nmcli")
	if err := os.WriteFile(path, []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

func leerLog(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var out []string
	for _, l := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

func TestBuildFieldsIncluyeIPv6(t *testing.T) {
	fields := buildFields("ethernet")

	porSetting := map[string]Field{}
	for _, f := range fields {
		porSetting[f.Setting] = f
	}

	for _, want := range []string{"ipv6.addresses", "ipv6.gateway", "ipv6.dns", "ipv4.routes"} {
		if _, ok := porSetting[want]; !ok {
			t.Errorf("missing field %q in the editor", want)
		}
	}

	if ph := porSetting["ipv6.addresses"].Input.Placeholder; !strings.Contains(ph, "2001:db8") {
		t.Errorf("unclear IPv6 placeholder: %q", ph)
	}
	if ph := porSetting["ipv4.routes"].Input.Placeholder; !strings.Contains(ph, "10.0.0.0/8") {
		t.Errorf("unclear routes placeholder: %q", ph)
	}
}

func TestSettingsToLoadRequestsMethods(t *testing.T) {
	got := settingsToLoad("wifi")
	joined := strings.Join(got, ",")
	for _, want := range []string{"ipv4.method", "ipv6.method", "ipv6.addresses", "ipv4.routes", "connection.id"} {
		if !strings.Contains(joined, want) {
			t.Errorf("settingsToLoad does not request %q: %v", want, got)
		}
	}
}

func TestSaveConnectionPutsManualMethodBeforeAddresses(t *testing.T) {
	log := nmcliFalso(t)

	fields := buildFields("ethernet")
	for i := range fields {
		switch fields[i].Setting {
		case "connection.id":
			fields[i].Input.SetValue("mi-network")
		case "ipv4.addresses":
			fields[i].Input.SetValue("192.168.1.100/24")
		case "ipv6.addresses":
			fields[i].Input.SetValue("2001:db8::5/64")
		}
	}

	msg := saveConnection("mi-network", fields)
	if sm, ok := msg.(editorSaveMsg); ok && sm.err != nil {
		t.Fatalf("saveConnection returned an error: %v", sm.err)
	}

	calls := leerLog(t, log)

	idxIPv4Method := indexOfContains(calls, "ipv4.method manual")
	idxIPv4Addr := indexOfContains(calls, "ipv4.addresses 192.168.1.100/24")
	idxIPv6Method := indexOfContains(calls, "ipv6.method manual")
	idxIPv6Addr := indexOfContains(calls, "ipv6.addresses 2001:db8::5/64")

	if idxIPv4Method < 0 {
		t.Fatalf("ipv4.method manual was not set. calls: %v", calls)
	}
	if idxIPv6Method < 0 {
		t.Fatalf("ipv6.method manual was not set. calls: %v", calls)
	}
	if idxIPv4Addr < 0 || idxIPv6Addr < 0 {
		t.Fatalf("addresses were not saved. calls: %v", calls)
	}
	if idxIPv4Method > idxIPv4Addr {
		t.Errorf("ipv4.method was applied AFTER ipv4.addresses (nmcli rejects it)")
	}
	if idxIPv6Method > idxIPv6Addr {
		t.Errorf("ipv6.method was applied AFTER ipv6.addresses (nmcli rejects it)")
	}
}

func TestSaveConnectionDoesNotTouchMethodWithoutAddresses(t *testing.T) {
	log := nmcliFalso(t)

	fields := buildFields("ethernet")
	for i := range fields {

		if fields[i].Setting == "connection.id" {
			fields[i].Input.SetValue("solo-name")
		}
	}

	_ = saveConnection("solo-name", fields)

	for _, l := range leerLog(t, log) {
		if strings.Contains(l, "method manual") {
			t.Errorf("should not force manual without addresses: %q", l)
		}
	}
}

func TestSaveConnectionDoesNotSaveEmptyFields(t *testing.T) {
	log := nmcliFalso(t)

	fields := buildFields("ethernet")
	for i := range fields {
		if fields[i].Setting == "connection.id" {
			fields[i].Input.SetValue("x")
		}

	}

	_ = saveConnection("x", fields)

	for _, l := range leerLog(t, log) {
		if strings.Contains(l, "connection modify x ipv6") ||
			strings.Contains(l, "connection modify x ipv4") {
			t.Errorf("a modify was sent for an empty field: %q", l)
		}
	}
}

func indexOfContains(items []string, sub string) int {
	for i, s := range items {
		if strings.Contains(s, sub) {
			return i
		}
	}
	return -1
}

func TestSaveConnectionUsaUnaSolaLlamada(t *testing.T) {
	log := nmcliFalso(t)

	fields := buildFields("ethernet")
	for i := range fields {
		switch fields[i].Setting {
		case "connection.id":
			fields[i].Input.SetValue("mi-network")
		case "ipv4.addresses":
			fields[i].Input.SetValue("192.168.1.100/24")
		case "ipv4.gateway":
			fields[i].Input.SetValue("192.168.1.1")
		case "ipv4.dns":
			fields[i].Input.SetValue("1.1.1.1")
		}
	}

	msg := saveConnection("mi-network", fields)
	if sm, ok := msg.(editorSaveMsg); ok && sm.err != nil {
		t.Fatalf("saveConnection returned an error: %v", sm.err)
	}

	var modifies []string
	for _, l := range leerLog(t, log) {
		if strings.Contains(l, "connection modify") {
			modifies = append(modifies, l)
		}
	}
	if len(modifies) != 1 {
		t.Fatalf("expected UNA llamada a connection modify, there are %d: %v", len(modifies), modifies)
	}
	call := modifies[0]
	method := strings.Index(call, "ipv4.method manual")
	addr := strings.Index(call, "ipv4.addresses 192.168.1.100/24")
	if method < 0 || addr < 0 || method > addr {
		t.Errorf("method must precede addresses in the same call: %q", call)
	}
	for _, want := range []string{"ipv4.gateway 192.168.1.1", "ipv4.dns 1.1.1.1"} {
		if !strings.Contains(call, want) {
			t.Errorf("missing %q in the call: %q", want, call)
		}
	}
}

func TestSaveConnectionAgrupaVPNData(t *testing.T) {
	log := nmcliFalso(t)

	fields := buildFields("openvpn")
	for i := range fields {
		switch {
		case fields[i].Label == "Servidor":
			fields[i].Input.SetValue("vpn.example.com")
		case fields[i].Label == "Puerto":
			fields[i].Input.SetValue("1194")
		case fields[i].Setting == "vpn.user-name":
			fields[i].Input.SetValue("juan")
		case fields[i].Setting == "vpn.secrets":
			fields[i].Input.SetValue("secreto")
		}
	}

	msg := saveConnection("mi-vpn", fields)
	if sm, ok := msg.(editorSaveMsg); ok && sm.err != nil {
		t.Fatalf("saveConnection returned an error: %v", sm.err)
	}

	calls := leerLog(t, log)
	var modifies []string
	for _, l := range calls {
		if strings.Contains(l, "connection modify") {
			modifies = append(modifies, l)
		}
	}
	if len(modifies) != 1 {
		t.Fatalf("expected UNA llamada a connection modify, there are %d: %v", len(modifies), modifies)
	}
	call := modifies[0]
	if n := strings.Count(call, "vpn.data "); n != 1 {
		t.Errorf("expected un solo vpn.data, there are %d: %q", n, call)
	}
	if !strings.Contains(call, "vpn.data remote=vpn.example.com,port=1194") {
		t.Errorf("vpn.data did not group server and port: %q", call)
	}
	if !strings.Contains(call, "vpn.secrets password=secreto") {
		t.Errorf("vpn.secrets was not formatted: %q", call)
	}
	if !strings.Contains(call, "vpn.user-name juan") {
		t.Errorf("falta vpn.user-name: %q", call)
	}
}
