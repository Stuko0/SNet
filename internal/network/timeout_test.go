package network

import (
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestTimeoutForClassifiesCommands(t *testing.T) {
	cases := []struct {
		args []string
		want time.Duration
		desc string
	}{
		{[]string{"general", "status"}, timeoutQuery, "simple read"},
		{[]string{"networking", "connectivity"}, timeoutQuery, "connectivity"},
		{[]string{"-t", "-f", "NAME,TYPE", "connection", "show"}, timeoutQuery, "listing"},
		{[]string{"device", "wifi", "list", "--rescan", "yes"}, timeoutConnect, "scan"},
		{[]string{"device", "wifi", "connect", "Casa", "password", "x"}, timeoutConnect, "WiFi connection"},
		{[]string{"connection", "modify", "Casa", "ipv4.dns", "1.1.1.1"}, timeoutModify, "modify"},
		{[]string{"connection", "delete", "Casa"}, timeoutModify, "delete"},
		{[]string{"connection", "up", "Casa"}, timeoutModify, "activate"},
		{[]string{"connection", "down", "Casa"}, timeoutModify, "desactivate"},
		{[]string{"device", "disconnect", "wlan0"}, timeoutModify, "disconnect"},
		{[]string{"radio", "wifi", "off"}, timeoutModify, "radio"},
		{[]string{"connection", "add", "type", "vpn", "vpn-type", "openvpn"}, timeoutVPNActivate, "create VPN"},
	}
	for _, c := range cases {
		if got := timeoutFor(c.args); got != c.want {
			t.Errorf("%s: timeoutFor(%v) = %v, expected %v", c.desc, c.args, got, c.want)
		}
	}
}

func TestRunCmdTimeoutKillsHungProcess(t *testing.T) {

	start := time.Now()
	_, err := runCmdTimeout(time.Nanosecond, "general", "status")
	transcurrido := time.Since(start)

	if err == nil {
		t.Fatal("expected timeout error")
	}

	var nerr *NmcliError
	if !errors.As(err, &nerr) {
		t.Fatalf("expected *NmcliError, got %T", err)
	}
	if !nerr.IsTimeout() {
		t.Errorf("IsTimeout() = false; the error should mark timeout (err=%v)", err)
	}
	if nerr.Timeout != time.Nanosecond {
		t.Errorf("Timeout = %v, expected 1ns", nerr.Timeout)
	}

	if transcurrido > 3*time.Second {
		t.Errorf("took %v en cut off; should ser nearly immediate", transcurrido)
	}
}

func TestRunCmdTimeoutWithFastCommand(t *testing.T) {
	if _, err := exec.LookPath("nmcli"); err != nil {
		t.Skip("nmcli is not installed")
	}
	out, err := runCmdTimeout(10*time.Second, "general", "status")
	if err != nil {
		t.Fatalf("nmcli general status failed: %v", err)
	}
	if !strings.Contains(out, "STATE") {
		t.Errorf("unexpected output: %q", out)
	}
}

func TestIsTimeoutFalseForRegularError(t *testing.T) {

	_, err := runCmdTimeout(5*time.Second, "nonexistent-subcommand")
	if err == nil {
		t.Fatal("expected error")
	}
	var nerr *NmcliError
	if !errors.As(err, &nerr) {
		t.Fatalf("expected *NmcliError, got %T", err)
	}
	if nerr.IsTimeout() {
		t.Errorf("IsTimeout() = true, but was a regular error: %v", err)
	}
}
