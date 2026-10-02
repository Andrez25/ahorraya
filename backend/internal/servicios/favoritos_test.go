package servicios

import (
	"testing"

	"github.com/Andrez25/ahorraya/internal/modelos"
)

func TestDepurarMejorOferta(t *testing.T) {
	base := func(id, precio int64, oferta *modelos.MejorOferta) modelos.Favorito {
		f := modelos.Favorito{MejorOferta: oferta}
		f.ID, f.Precio = id, precio
		return f
	}

	if o := depurarMejorOferta(base(1, 23650, &modelos.MejorOferta{ProductoID: 2, Precio: 15888})); o == nil || o.Ahorro != 7762 {
		t.Fatalf("se esperaba un ahorro de 7762, se obtuvo %+v", o)
	}
	if o := depurarMejorOferta(base(1, 15888, &modelos.MejorOferta{ProductoID: 1, Precio: 15888})); o != nil {
		t.Fatal("si el favorito ya es el más barato no debe haber mejor oferta")
	}
	if o := depurarMejorOferta(base(1, 15000, &modelos.MejorOferta{ProductoID: 2, Precio: 15000})); o != nil {
		t.Fatal("un empate de precio no es una mejor oferta")
	}
	if o := depurarMejorOferta(base(1, 15000, nil)); o != nil {
		t.Fatal("sin código de barras no hay mejor oferta")
	}
}
