package repositorios

import (
	"testing"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/pruebasbd"
)

func TestCatalogoBuscarProductos(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioCatalogo(base.Pool)
	catalogoBasico(t)
	base.CrearProducto(t, pruebasbd.Producto{Tienda: "jumbo", Sku: "J3", Nombre: "Azúcar Manuelita 1 kg", Precio: 3800})

	productos, total, err := repositorio.BuscarProductos(ctx, modelos.FiltroBusqueda{Patrones: []string{"%arroz%"}, Limite: 10})
	if err != nil || total != 2 || len(productos) != 2 {
		t.Fatalf("buscar arroz: %d %d %v", total, len(productos), err)
	}
	if productos[0].Precio != 3900 || productos[0].TiendaCodigo != "d1" {
		t.Fatalf("por defecto se ordena del más barato al más caro: %+v", productos[0])
	}
	if productos[1].Precio != 4500 {
		t.Fatalf("debe tomar el último precio capturado, no el histórico: %d", productos[1].Precio)
	}
	if productos[0].PrecioPorUnidad == nil || *productos[0].PrecioPorUnidad != 3900 {
		t.Fatalf("debe calcular el precio por unidad: %v", productos[0].PrecioPorUnidad)
	}

	sinTilde, _, _ := repositorio.BuscarProductos(ctx, modelos.FiltroBusqueda{Patrones: []string{"%azucar%"}, Limite: 10})
	if len(sinTilde) != 1 {
		t.Fatalf("la búsqueda sin tilde debe encontrar «Azúcar»: %d", len(sinTilde))
	}

	soloJumbo, total, _ := repositorio.BuscarProductos(ctx, modelos.FiltroBusqueda{
		Patrones: []string{"%arroz%", "%diana%"}, Tienda: "jumbo", Unidad: "kg", Orden: "precio_desc", Limite: 10,
	})
	if total != 1 || soloJumbo[0].TiendaCodigo != "jumbo" {
		t.Fatalf("el filtro por tienda y unidad no se aplicó: %d %+v", total, soloJumbo)
	}

	for _, orden := range []string{"nombre", "precio_unidad", "desconocido"} {
		if _, _, err := repositorio.BuscarProductos(ctx, modelos.FiltroBusqueda{Patrones: []string{"%a%"}, Orden: orden, Limite: 10}); err != nil {
			t.Fatalf("orden %q: %v", orden, err)
		}
	}

	vacio, total, err := repositorio.BuscarProductos(ctx, modelos.FiltroBusqueda{Patrones: []string{"%inexistente%"}, Limite: 10})
	if err != nil || total != 0 || vacio == nil {
		t.Fatalf("sin resultados debe devolver una lista vacía: %v %d %v", vacio, total, err)
	}
}

func TestCatalogoCompararHistorialYTiendas(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioCatalogo(base.Pool)
	arrozJumbo, _, _ := catalogoBasico(t)

	grupos, total, err := repositorio.CompararProductos(ctx, modelos.FiltroComparacion{Patrones: []string{"%arroz%"}, MinimoTiendas: 2, Limite: 10})
	if err != nil || total != 1 || len(grupos) != 1 {
		t.Fatalf("comparar: %d %v", total, err)
	}
	if grupos[0].PrecioMinimo != 3900 || grupos[0].PrecioMaximo != 4500 || grupos[0].Tiendas != 2 {
		t.Fatalf("grupo mal calculado: %+v", grupos[0])
	}
	if _, total, _ := repositorio.CompararProductos(ctx, modelos.FiltroComparacion{Patrones: []string{"%leche%"}, MinimoTiendas: 2, Limite: 10}); total != 0 {
		t.Fatalf("la leche solo está en una tienda, no debe compararse: %d", total)
	}

	historial, err := repositorio.Historial(ctx, arrozJumbo, 30)
	if err != nil || len(historial) != 2 || historial[0].Precio != 4600 {
		t.Fatalf("historial: %+v %v", historial, err)
	}
	if historial, _ := repositorio.Historial(ctx, arrozJumbo, 1); len(historial) != 1 {
		t.Fatalf("el historial debe respetar los días pedidos: %d", len(historial))
	}

	if existe, _ := repositorio.ExisteProducto(ctx, arrozJumbo); !existe {
		t.Fatal("el producto debe existir")
	}
	if existe, _ := repositorio.ExisteProducto(ctx, 999999); existe {
		t.Fatal("un id inexistente no debe existir")
	}

	tiendas, err := repositorio.ResumenTiendas(ctx)
	if err != nil {
		t.Fatal(err)
	}
	productosPorTienda := map[string]int64{}
	for _, tienda := range tiendas {
		productosPorTienda[tienda.Codigo] = tienda.Productos
	}
	if productosPorTienda["jumbo"] != 2 || productosPorTienda["d1"] != 1 {
		t.Fatalf("resumen de tiendas: %+v", productosPorTienda)
	}
}
