package views

import (
	"strings"
	"testing"

	"github.com/Stuko0/SNet/internal/network"
)

func TestBuildConnTableMapsRealNames(t *testing.T) {

	largos := []network.Connection{
		{Name: "Wired connection with a very long name that does not fit", Type: "ethernet", Device: "enp0s3"},
		{Name: "MiWiFi", Type: "wifi", Device: "wlp0s20f3", Active: true, Autoconnect: true},
	}

	tabla, keys := buildConnTable(largos)
	if len(keys) != len(largos) {
		t.Fatalf("keyByRow tiene %d entradas, expected %d", len(keys), len(largos))
	}
	if keys[0] != largos[0].Name {
		t.Errorf("keyByRow[0] = %q, expected the real name %q", keys[0], largos[0].Name)
	}
	cell := tabla.Rows()[0][0]
	if cell == keys[0] {
		t.Errorf("visible cell should be truncated, but equals the real name")
	}
	if !strings.HasSuffix(cell, "…") {
		t.Errorf("la cell truncada should terminar en elipsis, es %q", cell)
	}
	if width := visibleWidth(cell); width > 28 {
		t.Errorf("la cell excede la columna de 28: %d", width)
	}
	if keys[1] != "MiWiFi" {
		t.Errorf("keyByRow[1] = %q, expected MiWiFi", keys[1])
	}
}

func TestGetSelectedNameUsesCursorNotRow(t *testing.T) {
	conns := []network.Connection{
		{Name: "aaaa-very-long-connection-name-to-truncate", Type: "ethernet"},
		{Name: "bbbb", Type: "wifi"},
	}
	m := SavedModel{}
	m.conns = conns
	m.table, m.keyByRow = buildConnTable(conns)

	if got := m.getSelectedName(); got != conns[0].Name {
		t.Errorf("getSelectedName() = %q, expected %q", got, conns[0].Name)
	}
	if !m.selectedIsWiFi() {

		t.Log("cursor 0 is not WiFi (correct)")
	}
	m.table.MoveDown(1)
	if got := m.getSelectedName(); got != "bbbb" {
		t.Errorf("tras bajar, getSelectedName() = %q, expected bbbb", got)
	}
	if !m.selectedIsWiFi() {
		t.Errorf("bbbb es wifi, selectedIsWiFi() should ser true")
	}
}

func TestTruncatePlainToWidthRuneSafe(t *testing.T) {
	cases := []struct {
		in   string
		max  int
		want string
	}{
		{"hola", 10, "hola"},
		{"long-password", 8, "long-pa…"},
		{"long-password", 1, "…"},
		{"password", 0, ""},
		{"áéíóú", 4, "áéí…"},
	}
	for _, c := range cases {
		if got := truncatePlainToWidth(c.in, c.max); got != c.want {
			t.Errorf("truncatePlainToWidth(%q, %d) = %q, expected %q", c.in, c.max, got, c.want)
		}
	}
}

func TestStyledTruncationDoesNotOverflow(t *testing.T) {

	row := "▸  " + "Name:" + " " + strings.Repeat("x", 200)
	got := truncateToWidth(row, 72)
	if width := visibleWidth(got); width > 72 {
		t.Errorf("the row measures %d columnas, should fit in 72: %q", width, got)
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("expected ellipsis at the end, got %q", got)
	}
}

func TestWrapTextDoesNotOverflowPanel(t *testing.T) {
	psk := strings.Repeat("a", 63)
	wrapped := wrapText(psk, 54)
	for _, line := range strings.Split(wrapped, "\n") {
		if n := len([]rune(line)); n > 54 {
			t.Errorf("line of %d runes exceeds the width 54", n)
		}
	}
	if strings.ReplaceAll(wrapped, "\n", "") != psk {
		t.Errorf("wrapText changed the content")
	}
}
