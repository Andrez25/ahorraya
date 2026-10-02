package servicios

import (
	"testing"

	"github.com/Andrez25/ahorraya/internal/modelos"
)

func TestAgruparPorUsuario(t *testing.T) {
	grupos := agruparPorUsuario([]modelos.AlertaDisparada{
		{UsuarioID: 1, ProductoNombre: "Arroz"},
		{UsuarioID: 2, ProductoNombre: "Leche"},
		{UsuarioID: 1, ProductoNombre: "Aceite"},
	})

	if len(grupos) != 2 {
		t.Fatalf("se esperaban 2 grupos (un correo por usuario), se obtuvieron %d", len(grupos))
	}
	if len(grupos[0]) != 2 || grupos[0][1].ProductoNombre != "Aceite" {
		t.Fatalf("el usuario 1 debe recibir arroz y aceite en el mismo correo: %+v", grupos[0])
	}
}
