package servicios

import (
	"errors"
	"testing"
)

func TestValidarCorreo(t *testing.T) {
	validos := map[string]string{
		"andrez@correo.com":       "andrez@correo.com",
		"  Andrez@Correo.COM  ":   "andrez@correo.com",
		"nombre.apellido@sena.co": "nombre.apellido@sena.co",
	}
	for entrada, esperado := range validos {
		obtenido, err := validarCorreo(entrada)
		if err != nil || obtenido != esperado {
			t.Errorf("%q: se esperaba %q, se obtuvo %q (%v)", entrada, esperado, obtenido, err)
		}
	}

	invalidos := []string{"", "sinarroba", "a@b", "@correo.com", "Nombre <a@b.com>", "a b@correo.com"}
	for _, entrada := range invalidos {
		if _, err := validarCorreo(entrada); !errors.Is(err, ErrParametroInvalido) {
			t.Errorf("%q debería ser inválido", entrada)
		}
	}
}

func TestValidarContrasena(t *testing.T) {
	casos := map[string]bool{
		"Clave123":        true,
		"contraseña1":     true,
		"corta1":          false,
		"solamenteletras": false,
		"1234567890":      false,
	}
	for contrasena, valida := range casos {
		err := validarContrasena(contrasena)
		if valida && err != nil {
			t.Errorf("%q debería ser válida: %v", contrasena, err)
		}
		if !valida && !errors.Is(err, ErrParametroInvalido) {
			t.Errorf("%q debería ser inválida", contrasena)
		}
	}
}

func TestValidarNombre(t *testing.T) {
	nombre, err := validarNombre("  Sergio   Andrez  ")
	if err != nil || nombre != "Sergio Andrez" {
		t.Fatalf("se esperaba 'Sergio Andrez', se obtuvo %q (%v)", nombre, err)
	}
	if _, err := validarNombre("a"); !errors.Is(err, ErrParametroInvalido) {
		t.Fatal("un nombre de una letra debería ser inválido")
	}
}

func TestErrorContrasenaActualEsParametroInvalido(t *testing.T) {
	if !errors.Is(ErrContrasenaActual, ErrParametroInvalido) {
		t.Fatal("ErrContrasenaActual debe responder 400, no 401")
	}
}
