package network

import (
	"strings"
	"testing"
	"time"

	"github.com/Stuko0/SNet/internal/i18n"
)

func TestNmcliErrorNoFiltraSecretos(t *testing.T) {
	cases := []struct {
		desc string
		args []string
	}{
		{"wifi password", []string{"device", "wifi", "connect", "Casa", "password", "hunter2"}},
		{"connection psk", []string{"connection", "add", "type", "wifi", "802-11-wireless-security.psk", "hunter2"}},
		{"secretos vpn", []string{"connection", "modify", "vpn1", "vpn.secrets", "password=hunter2"}},
	}
	for _, c := range cases {
		err := &NmcliError{
			Args:     c.args,
			ExitCode: 4,
			Stderr:   "Error: Connection activation failed: (7) Secrets were required, but not provided.",
		}
		msg := err.Error()
		if strings.Contains(msg, "hunter2") {
			t.Errorf("%s: PASSWORD LEAK in Error(): %q", c.desc, msg)
		}
		if strings.Contains(msg, "device wifi connect") || strings.Contains(msg, "vpn.secrets") {
			t.Errorf("%s: LEAK of the full command in Error(): %q", c.desc, msg)
		}
	}
}

func TestRedactArgsHidesSensitiveValues(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{
			[]string{"device", "wifi", "connect", "Casa", "password", "hunter2"},
			"device wifi connect Casa password ****",
		},
		{
			[]string{"connection", "modify", "x", "802-11-wireless-security.psk", "secreto"},
			"connection modify x 802-11-wireless-security.psk ****",
		},
		{

			[]string{"connection", "modify", "x", "vpn.secrets", "password=hunter2"},
			"connection modify x vpn.secrets ****",
		},
		{

			[]string{"connection", "modify", "x", "password=hunter2"},
			"connection modify x password=****",
		},
		{
			[]string{"connection", "show", "Casa"},
			"connection show Casa",
		},
	}
	for _, c := range cases {
		got := redactArgs(c.args)
		if got != i18n.T(c.want) {
			t.Errorf("redactArgs(%v) = %q, expected %q", c.args, got, c.want)
		}
		if strings.Contains(got, "hunter2") || strings.Contains(got, "secreto") {
			t.Errorf("redactArgs leaked the secret: %q", got)
		}
	}
}

func TestUserMessageTraduceLosErroresConocidos(t *testing.T) {
	cases := []struct {
		stderr string
		want   string
	}{
		{"Error: Connection activation failed: Not authorized to control networking.", msgNoPermission},
		{"Error: Could not create polkit authentication agent.", msgNoPermission},
		{"Error: Secrets were required, but not provided.", msgBadPassword},
		{"Error: 802-1x authentication failed.", msgBadPassword},
		{"Error: No network with SSID 'X' found.", msgNotFound},
		{"Error: unknown connection 'foo'.", msgNotFound},
		{"Error: device is busy.", msgHardwareBusy},
		{"Error: Connection 'x' is already active on device 'wlan0'.", msgAlreadyActive},
		{"Error: Could not connect to NetworkManager.", msgNoNM},
		{"Error: timed out waiting for activation.", msgTimeout},
	}
	for _, c := range cases {
		err := &NmcliError{Args: []string{"x"}, Stderr: c.stderr}
		got := userMessage(err)
		if got != i18n.T(c.want) {
			t.Errorf("stderr %q\n  got  %q\n  want %q", c.stderr, got, c.want)
		}

		if strings.Contains(got, "Error:") {
			t.Errorf("stderr %q: the message keeps the English prefix: %q", c.stderr, got)
		}
	}
}

func TestUserMessageTimeoutTienePrioridad(t *testing.T) {
	err := &NmcliError{
		Args:    []string{"device", "wifi", "connect", "Casa", "password", "hunter2"},
		Timeout: 5 * time.Second,
		Stderr:  "algo irrelevante",
	}
	if got := userMessage(err); got != i18n.T(msgTimeout) {
		t.Errorf("userMessage() = %q, expected the timeout message", got)
	}
	if msg := err.Error(); strings.Contains(msg, "hunter2") {
		t.Errorf("LEAK with timeout: %q", msg)
	}
}

func TestUserMessageDesconocidoNoExponeArgumentos(t *testing.T) {
	err := &NmcliError{
		Args:   []string{"device", "wifi", "connect", "Casa", "password", "hunter2"},
		Stderr: "Error: something entirely unexpected happened on device wlan0",
	}
	msg := userMessage(err)
	if strings.Contains(msg, "hunter2") {
		t.Errorf("LEAK in fallback: %q", msg)
	}
	if !strings.Contains(msg, "unexpected") {
		t.Errorf("useful detail was lost: %q", msg)
	}
	if strings.HasPrefix(msg, "Error: ") {
		t.Errorf("English prefix was not stripped: %q", msg)
	}
}

func TestSanitizeStderrRecorta(t *testing.T) {
	largo := strings.Repeat("x", 500)
	got := sanitizeStderr(largo)

	if n := len([]rune(got)); n != 160 {
		t.Errorf("sanitizeStderr returned %d runes, expected 160", n)
	}
	if !strings.HasSuffix(got, "…") {
		t.Errorf("expected elipsis, got %q", got)
	}

	if got := sanitizeStderr("a  \n b\t\tc"); got != "a b c" {
		t.Errorf("sanitizeStderr did not collapse spaces: %q", got)
	}
}

func TestDebugKeepsContext(t *testing.T) {
	err := &NmcliError{
		Args:     []string{"device", "wifi", "connect", "Casa", "password", "hunter2"},
		ExitCode: 4,
		Stderr:   "Error: Connection activation failed",
	}
	d := err.Debug()
	if strings.Contains(d, "hunter2") {
		t.Errorf("Debug() leaked the secret: %q", d)
	}
	for _, want := range []string{"nmcli", "connect", "Casa", "exit 4", "activation failed"} {
		if !strings.Contains(d, want) {
			t.Errorf("Debug() lost %q: %q", want, d)
		}
	}
}
