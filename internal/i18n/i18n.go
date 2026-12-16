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
	KeySinPermisos   = "Sin permisos para modificar la red. Agregá tu usuario al grupo 'network' o autenticate con polkit."
	KeyPwdIncorrecta = "Contraseña incorrecta o el método de seguridad de la red no coincide."
	KeyNoEncontrada  = "No se encontró la red o la conexión. Puede haberse alejado del alcance o haber sido eliminada."
	KeyTimeout       = "NetworkManager no respondió a tiempo. Reintentá o revisá el estado con 'nmcli general status'."
	KeyHardwareOcup  = "El adaptador Wi-Fi no puede hacer hotspot mientras está conectado a una red."
	KeyYaActiva      = "La conexión ya estaba activa."
	KeySinNM         = "No se puede contactar a NetworkManager. Verificá que el servicio esté corriendo."
	KeyGenerico      = "NetworkManager rechazó la operación"
)

func T(s string) string {
	if current == English {
		if v, ok := en[s]; ok {
			return v
		}
	}
	return s
}
