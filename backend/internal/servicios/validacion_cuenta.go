package servicios

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Andrez25/ahorraya/internal/modelos"
)

const (
	longitudMinimaContrasena = 8
	longitudMaximaContrasena = 128
	longitudMinimaNombre     = 2
	longitudMaximaNombre     = 120
	longitudMaximaCorreo     = 255
	longitudMaximaToken      = 100
)

type DatosRegistro struct {
	Nombre          string
	Correo          string
	Contrasena      string
	AceptaPolitica  bool
	VersionPolitica string
}

func validarRegistro(datos DatosRegistro) (DatosRegistro, error) {
	if err := validarPolitica(datos.AceptaPolitica, datos.VersionPolitica); err != nil {
		return DatosRegistro{}, err
	}
	nombre, err := validarNombre(datos.Nombre)
	if err != nil {
		return DatosRegistro{}, err
	}
	correo, err := validarCorreo(datos.Correo)
	if err != nil {
		return DatosRegistro{}, err
	}
	if err := validarContrasena(datos.Contrasena); err != nil {
		return DatosRegistro{}, err
	}

	datos.Nombre = nombre
	datos.Correo = correo
	return datos, nil
}

func validarNombre(nombre string) (string, error) {
	nombre = strings.Join(strings.Fields(nombre), " ")
	longitud := utf8.RuneCountInString(nombre)
	if longitud < longitudMinimaNombre || longitud > longitudMaximaNombre {
		return "", fmt.Errorf("%w: el nombre debe tener entre %d y %d caracteres",
			ErrParametroInvalido, longitudMinimaNombre, longitudMaximaNombre)
	}
	return nombre, nil
}

func validarCorreo(correo string) (string, error) {
	correo = normalizarCorreo(correo)
	errCorreo := fmt.Errorf("%w: el correo no es válido", ErrParametroInvalido)

	if correo == "" || len(correo) > longitudMaximaCorreo {
		return "", errCorreo
	}
	direccion, err := mail.ParseAddress(correo)
	if err != nil || direccion.Address != correo {
		return "", errCorreo
	}
	arroba := strings.LastIndex(correo, "@")
	if arroba < 1 || !strings.Contains(correo[arroba:], ".") {
		return "", errCorreo
	}
	return correo, nil
}

func validarContrasena(contrasena string) error {
	longitud := utf8.RuneCountInString(contrasena)
	if longitud < longitudMinimaContrasena || longitud > longitudMaximaContrasena {
		return fmt.Errorf("%w: la contraseña debe tener entre %d y %d caracteres",
			ErrParametroInvalido, longitudMinimaContrasena, longitudMaximaContrasena)
	}
	if !tieneLetraYNumero(contrasena) {
		return fmt.Errorf("%w: la contraseña debe tener al menos una letra y un número", ErrParametroInvalido)
	}
	return nil
}

func tieneLetraYNumero(texto string) bool {
	tieneLetra, tieneNumero := false, false
	for _, caracter := range texto {
		switch {
		case unicode.IsLetter(caracter):
			tieneLetra = true
		case unicode.IsDigit(caracter):
			tieneNumero = true
		}
	}
	return tieneLetra && tieneNumero
}

func validarPolitica(acepta bool, version string) error {
	if !acepta {
		return fmt.Errorf("%w: debes aceptar la política de tratamiento de datos personales para crear tu cuenta", ErrParametroInvalido)
	}
	if version != modelos.VersionPolitica {
		return fmt.Errorf("%w: la política de privacidad cambió, recarga la página para leerla y aceptarla", ErrConflicto)
	}
	return nil
}

func sonCredencialesPlausibles(correo, contrasena string) bool {
	return correo != "" &&
		len(correo) <= longitudMaximaCorreo &&
		contrasena != "" &&
		utf8.RuneCountInString(contrasena) <= longitudMaximaContrasena
}

func esTokenPlausible(token string) bool {
	return token != "" && len(token) <= longitudMaximaToken
}

func normalizarCorreo(correo string) string {
	return strings.ToLower(strings.TrimSpace(correo))
}

func truncarTexto(texto string, maximo int) string {
	runas := []rune(texto)
	if len(runas) <= maximo {
		return texto
	}
	return string(runas[:maximo])
}
