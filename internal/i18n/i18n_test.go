package i18n

import "testing"

func TestDetectIdiomaDelSO(t *testing.T) {
	casos := []struct {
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
	for _, c := range casos {
		t.Setenv("LC_ALL", c.locale)
		t.Setenv("LC_MESSAGES", "")
		t.Setenv("LANG", "")
		t.Setenv("LANGUAGE", "")
		if got := detect(); got != c.want {
			t.Errorf("detect(%q) = %q, se esperaba %q", c.locale, got, c.want)
		}
	}
}

func TestDetectSinLCAllUsaLang(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "es_BO.UTF-8")
	t.Setenv("LANGUAGE", "")
	if got := detect(); got != Spanish {
		t.Errorf("detect() = %q, se esperaba es", got)
	}
}

func TestTRetornaTraduccionEnIngles(t *testing.T) {
	t.Setenv("LC_ALL", "en_US.UTF-8")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "")
	t.Setenv("LANGUAGE", "")
	orig := current
	current = detect()
	defer func() { current = orig }()
	if got := T(KeySinPermisos); got == KeySinPermisos {
		t.Error("T() no tradujo el mensaje en inglés")
	}
}

func TestTConservaElTextoEnEspanol(t *testing.T) {
	orig := current
	current = Spanish
	defer func() { current = orig }()
	if got := T(KeySinPermisos); got != KeySinPermisos {
		t.Errorf("T() = %q, se esperaba el original en español", got)
	}
}

func TestTodoTextoVisibleTieneTraduccion(t *testing.T) {
	faltan := []string{}
	for k := range en {
		if k == "" {
			faltan = append(faltan, "(clave vacía)")
		}
	}
	for _, k := range []string{
		KeySinPermisos, KeyPwdIncorrecta, KeyNoEncontrada, KeyTimeout,
		KeyHardwareOcup, KeyYaActiva, KeySinNM, KeyGenerico,
		"Sin permisos", "Contraseña", "Salir", "Ayuda", "Conectar",
		"Buscar conexión...", "Buscar", "Navegar", "Refrescar", "Volver",
		"Señal", "Seguridad", "Estado", "Nombre", "Tipo", "Dispositivo",
		"Siguiente pestaña", "Pestaña anterior", "Editar", "Eliminar",
	} {
		if _, ok := en[k]; !ok {
			faltan = append(faltan, k)
		}
	}
	if len(faltan) > 0 {
		t.Errorf("claves sin traducir: %v", faltan)
	}
}
