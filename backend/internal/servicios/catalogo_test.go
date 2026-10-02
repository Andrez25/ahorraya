package servicios

import (
	"errors"
	"reflect"
	"testing"
)

func TestConstruirPatrones(t *testing.T) {
	casos := []struct {
		nombre   string
		consulta string
		esperado []string
		invalido bool
	}{
		{"una palabra", "arroz", []string{"%arroz%"}, false},
		{"tildes y mayúsculas", "  Azúcar MORENA ", []string{"%azucar%", "%morena%"}, false},
		{"eñe", "Piña", []string{"%pina%"}, false},
		{"comodines escapados", "100%_puro", []string{`%100\%\_puro%`}, false},
		{"muy corta", "a", nil, true},
		{"vacía", "   ", nil, true},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			patrones, err := construirPatrones(caso.consulta)
			if caso.invalido {
				if !errors.Is(err, ErrParametroInvalido) {
					t.Fatalf("se esperaba ErrParametroInvalido, se obtuvo %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("error inesperado: %v", err)
			}
			if !reflect.DeepEqual(patrones, caso.esperado) {
				t.Fatalf("se esperaba %v, se obtuvo %v", caso.esperado, patrones)
			}
		})
	}
}

func TestNormalizarPaginacion(t *testing.T) {
	casos := []struct {
		pagina, tamano, paginaEsperada, tamanoEsperado int
	}{
		{0, 0, 1, tamanoPorDefecto},
		{3, 10, 3, 10},
		{1, 1000, 1, tamanoMaximo},
		{100000, 20, paginaMaxima, 20},
	}

	for _, caso := range casos {
		pagina, tamano := normalizarPaginacion(caso.pagina, caso.tamano)
		if pagina != caso.paginaEsperada || tamano != caso.tamanoEsperado {
			t.Fatalf("(%d, %d): se esperaba (%d, %d), se obtuvo (%d, %d)",
				caso.pagina, caso.tamano, caso.paginaEsperada, caso.tamanoEsperado, pagina, tamano)
		}
	}
}

func TestNuevaPaginacion(t *testing.T) {
	if p := nuevaPaginacion(1, 20, 41); p.TotalPaginas != 3 {
		t.Fatalf("se esperaban 3 páginas, se obtuvieron %d", p.TotalPaginas)
	}
	if p := nuevaPaginacion(1, 20, 0); p.TotalPaginas != 0 {
		t.Fatalf("se esperaban 0 páginas, se obtuvieron %d", p.TotalPaginas)
	}
}
