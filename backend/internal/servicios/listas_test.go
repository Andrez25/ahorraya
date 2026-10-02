package servicios

import (
	"testing"

	"github.com/Andrez25/ahorraya/internal/modelos"
)

func itemPrueba(id int64, nombre string, cantidad int) modelos.ItemLista {
	item := modelos.ItemLista{Cantidad: cantidad}
	item.ID, item.Nombre = id, nombre
	return item
}

func TestCalcularComparacion(t *testing.T) {
	items := []modelos.ItemLista{
		itemPrueba(1, "Arroz", 2),
		itemPrueba(2, "Aceite", 1),
		itemPrueba(3, "Leche", 3),
	}
	ofertas := []modelos.OfertaItem{
		{ProductoID: 1, TiendaCodigo: "exito", TiendaNombre: "Éxito", Precio: 15000},
		{ProductoID: 2, TiendaCodigo: "exito", TiendaNombre: "Éxito", Precio: 20000},
		{ProductoID: 3, TiendaCodigo: "exito", TiendaNombre: "Éxito", Precio: 4000},
		{ProductoID: 1, TiendaCodigo: "jumbo", TiendaNombre: "Jumbo", Precio: 23000},
		{ProductoID: 2, TiendaCodigo: "jumbo", TiendaNombre: "Jumbo", Precio: 16000},
		{ProductoID: 3, TiendaCodigo: "jumbo", TiendaNombre: "Jumbo", Precio: 3500},
	}

	resultado := calcularComparacion(items, ofertas)

	if resultado.MejorTienda == nil || resultado.MejorTienda.Codigo != "exito" || resultado.MejorTienda.Total != 62000 {
		t.Fatalf("mejor tienda inesperada: %+v", resultado.MejorTienda)
	}
	if resultado.Tiendas[1].Total != 72500 {
		t.Fatalf("total de Jumbo inesperado: %d", resultado.Tiendas[1].Total)
	}
	if resultado.AhorroMaximo != 10500 {
		t.Fatalf("ahorro máximo inesperado: %d", resultado.AhorroMaximo)
	}

	dividida := resultado.CompraDividida
	if dividida.Total != 56500 || dividida.AhorroFrenteMejorTienda != 5500 {
		t.Fatalf("compra dividida inesperada: total=%d ahorro=%d", dividida.Total, dividida.AhorroFrenteMejorTienda)
	}
	if dividida.Detalle[0].TiendaCodigo != "exito" || dividida.Detalle[1].TiendaCodigo != "jumbo" {
		t.Fatalf("detalle de compra dividida inesperado: %+v", dividida.Detalle)
	}
}

func TestCalcularComparacionConFaltantes(t *testing.T) {
	items := []modelos.ItemLista{itemPrueba(1, "Arroz", 1), itemPrueba(2, "Panela", 1)}
	ofertas := []modelos.OfertaItem{
		{ProductoID: 1, TiendaCodigo: "exito", TiendaNombre: "Éxito", Precio: 5000},
		{ProductoID: 1, TiendaCodigo: "jumbo", TiendaNombre: "Jumbo", Precio: 4000},
		{ProductoID: 2, TiendaCodigo: "jumbo", TiendaNombre: "Jumbo", Precio: 3000},
	}

	resultado := calcularComparacion(items, ofertas)

	if resultado.MejorTienda == nil || resultado.MejorTienda.Codigo != "jumbo" {
		t.Fatalf("la única tienda completa es Jumbo: %+v", resultado.MejorTienda)
	}
	exito := resultado.Tiendas[1]
	if exito.Completa || len(exito.Faltantes) != 1 || exito.Faltantes[0] != "Panela" {
		t.Fatalf("a Éxito le falta la panela: %+v", exito)
	}
}

func TestCalcularComparacionSinOfertas(t *testing.T) {
	resultado := calcularComparacion([]modelos.ItemLista{itemPrueba(1, "Arroz", 1)}, nil)
	if resultado.MejorTienda != nil || len(resultado.CompraDividida.SinPrecio) != 1 {
		t.Fatalf("sin ofertas no hay mejor tienda: %+v", resultado)
	}
}
