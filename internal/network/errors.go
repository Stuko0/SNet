package network

import (
	"fmt"
	"strings"
)

const (
	msgSinPermisos   = "Sin permisos para modificar la red. Agregá tu usuario al grupo 'network' o autenticate con polkit."
	msgPwdIncorrecta = "Contraseña incorrecta o el método de seguridad de la red no coincide."
	msgNoEncontrada  = "No se encontró la red o la conexión. Puede haberse alejado del alcance o haber sido eliminada."
	msgTimeout       = "NetworkManager no respondió a tiempo. Reintentá o revisá el estado con 'nmcli general status'."
	msgHardwareOcup  = "El adaptador Wi-Fi no puede hacer hotspot mientras está conectado a una red."
	msgYaActiva      = "La conexión ya estaba activa."
	msgSinNM         = "No se puede contactar a NetworkManager. Verificá que el servicio esté corriendo."
	msgGenerico      = "NetworkManager rechazó la operación"
)

const (
	MsgTimeout = msgTimeout

	MsgSinPermisos = msgSinPermisos
)

func userMessage(err error) string {
	if err == nil {
		return ""
	}

	nerr, ok := err.(*NmcliError)
	if !ok {
		return err.Error()
	}

	if nerr.IsTimeout() {
		return msgTimeout
	}

	e := strings.ToLower(nerr.Stderr)

	switch {

	case strings.Contains(e, "not authorized"),
		strings.Contains(e, "insufficient privileges"),
		strings.Contains(e, "permission denied"),
		strings.Contains(e, "could not create polkit"),
		strings.Contains(e, "requires authentication"):
		return msgSinPermisos

	case strings.Contains(e, "secrets were required"),
		strings.Contains(e, "no secrets"),
		strings.Contains(e, "password"),
		strings.Contains(e, "invalid password"),
		strings.Contains(e, "802-1x"),
		strings.Contains(e, "802.1x"),
		strings.Contains(e, "psk"):
		return msgPwdIncorrecta

	case strings.Contains(e, "timeout"),
		strings.Contains(e, "timed out"):
		return msgTimeout

	case strings.Contains(e, "not found"),
		strings.Contains(e, "no network with ssid"),
		strings.Contains(e, "not in range"),
		strings.Contains(e, "unknown connection"),
		strings.Contains(e, "does not exist"):
		return msgNoEncontrada

	case strings.Contains(e, "not compatible with"),
		strings.Contains(e, "device is busy"),
		strings.Contains(e, "busy"),
		strings.Contains(e, "ap mode"),
		strings.Contains(e, "not supported"):
		return msgHardwareOcup

	case strings.Contains(e, "already active"),
		strings.Contains(e, "already connected"):
		return msgYaActiva

	case strings.Contains(e, "could not connect to networkmanager"),
		strings.Contains(e, "networkmanager is not running"),
		strings.Contains(e, "is not available"):
		return msgSinNM
	}

	detalle := sanitizeStderr(nerr.Stderr)
	if detalle == "" {
		return msgGenerico
	}
	return msgGenerico + ": " + detalle
}

func sanitizeStderr(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "Error: ")
	s = strings.Join(strings.Fields(s), " ")
	const max = 160
	runas := []rune(s)
	if len(runas) > max {
		return string(runas[:max-1]) + "…"
	}
	return s
}

func UserMessage(err error) string { return userMessage(err) }

func redactArgs(args []string) string {
	sensibles := map[string]bool{
		"password": true, "psk": true, "802-11-wireless-security.psk": true,
		"vpn.secrets": true, "key": true, "secret": true,
	}
	out := make([]string, 0, len(args))
	ocultarSiguiente := false
	for _, a := range args {
		switch {
		case ocultarSiguiente:
			out = append(out, "****")
			ocultarSiguiente = false

		case strings.Contains(strings.ToLower(a), "password="):
			i := strings.Index(strings.ToLower(a), "password=")
			out = append(out, a[:i+len("password=")]+"****")
		case strings.Contains(strings.ToLower(a), "psk="):
			i := strings.Index(strings.ToLower(a), "psk=")
			out = append(out, a[:i+len("psk=")]+"****")
		case sensibles[strings.ToLower(a)]:
			out = append(out, a)
			ocultarSiguiente = true
		default:
			out = append(out, a)
		}
	}
	return strings.Join(out, " ")
}

func ErrorConDetalle(contexto string, err error) error {
	if err == nil {
		return nil
	}
	if msg := userMessage(err); msg != "" {
		return fmt.Errorf("%s: %s", contexto, msg)
	}
	return fmt.Errorf("%s: %w", contexto, err)
}
