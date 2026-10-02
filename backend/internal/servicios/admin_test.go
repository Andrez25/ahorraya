package servicios

import (
	"context"
	"errors"
	"testing"
)

func TestNormalizarTermino(t *testing.T) {
	texto, err := normalizarTermino("  Crema   DENTAL ")
	if err != nil || texto != "crema dental" {
		t.Fatalf("se esperaba 'crema dental', se obtuvo %q (%v)", texto, err)
	}
	if _, err := normalizarTermino("a"); !errors.Is(err, ErrParametroInvalido) {
		t.Fatal("un término de una letra debe ser inválido")
	}
}

func TestNoPuedeQuitarseSuPropioRol(t *testing.T) {
	servicio := NuevoServicioAdmin(nil)
	if _, err := servicio.CambiarRol(context.Background(), 7, 7, "usuario"); !errors.Is(err, ErrConflicto) {
		t.Fatalf("un administrador no debe poder quitarse su propio rol, se obtuvo %v", err)
	}
	if _, err := servicio.CambiarRol(context.Background(), 7, 8, "superusuario"); !errors.Is(err, ErrParametroInvalido) {
		t.Fatalf("un rol inexistente debe ser inválido, se obtuvo %v", err)
	}
}
