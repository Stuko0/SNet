package i18n

import "testing"

func TestDetectOSLanguage(t *testing.T) {
	cases := []struct {
		locale string
		want   Lang
	}{
		{"es_ES.UTF-8", Spanish},
		{"es_AR.UTF-8", Spanish},
		{"es", Spanish},
		{"en_US.UTF-8", English},
		{"C", English},
		{"POSIX", English},
		{"", English},
	}
	for _, c := range cases {
		t.Setenv("LC_ALL", c.locale)
		t.Setenv("LC_MESSAGES", "")
		t.Setenv("LANG", "")
		t.Setenv("LANGUAGE", "")
		if got := detect(); got != c.want {
			t.Errorf("detect(%q) = %q, want %q", c.locale, got, c.want)
		}
	}
}

func TestDetectFallsBackToLang(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "es_BO.UTF-8")
	t.Setenv("LANGUAGE", "")
	if got := detect(); got != Spanish {
		t.Errorf("detect() = %q, want es", got)
	}
}

func TestTReturnsSpanishTranslation(t *testing.T) {
	t.Setenv("LC_ALL", "es_ES.UTF-8")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")
	t.Setenv("LANGUAGE", "")
	orig := current
	current = detect()
	defer func() { current = orig }()
	if got := T(KeyNoPermission); got == KeyNoPermission {
		t.Error("T() did not translate the message into Spanish")
	}
}

func TestTPreservesEnglishText(t *testing.T) {
	orig := current
	current = English
	defer func() { current = orig }()
	if got := T(KeyNoPermission); got != KeyNoPermission {
		t.Errorf("T() = %q, want the original English text", got)
	}
}

func TestAllVisibleTextHasTranslation(t *testing.T) {
	missing := []string{}
	for k := range es {
		if k == "" {
			missing = append(missing, "(empty key)")
		}
	}
	for _, k := range []string{
		KeyNoPermission, KeyBadPassword, KeyNotFound, KeyTimeout,
		KeyHardwareBusy, KeyAlreadyActive, KeyNoNM, KeyGeneric,
		"No permission", "Password", "Quit", "Help", "Connect",
		"Search connection...", "Search: ", "Navigate", "Refresh", "Back",
		"Signal", "Security", "Status", "Name", "Type", "Device",
		"Next tab", "Previous tab", "Edit", "Delete",
	} {
		if _, ok := es[k]; !ok {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		t.Errorf("text without translation: %v", missing)
	}
}
