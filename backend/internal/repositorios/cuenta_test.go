package repositorios

import (
	"errors"
	"testing"

	"github.com/Andrez25/ahorraya/internal/modelos"
)

func TestFavoritosConMejorOferta(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioFavoritos(base.Pool)
	usuario := crearUsuario(t, "favoritos@correo.com")
	arrozJumbo, _, leche := catalogoBasico(t)

	if err := repositorio.Agregar(ctx, usuario.ID, arrozJumbo); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.Agregar(ctx, usuario.ID, arrozJumbo); err != nil {
		t.Fatalf("agregar dos veces no debe fallar: %v", err)
	}
	_ = repositorio.Agregar(ctx, usuario.ID, leche)
	if err := repositorio.Agregar(ctx, usuario.ID, 999999); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("un producto inexistente debe dar no encontrado: %v", err)
	}

	if existe, _ := repositorio.Existe(ctx, usuario.ID, arrozJumbo); !existe {
		t.Fatal("el favorito debe existir")
	}
	if total, _ := repositorio.Contar(ctx, usuario.ID); total != 2 {
		t.Fatalf("debe haber 2 favoritos: %d", total)
	}

	favoritos, total, err := repositorio.Listar(ctx, usuario.ID, 10, 0)
	if err != nil || total != 2 {
		t.Fatalf("listar: %d %v", total, err)
	}
	for _, favorito := range favoritos {
		if favorito.ID == arrozJumbo {
			if favorito.MejorOferta == nil || favorito.MejorOferta.TiendaCodigo != "d1" || favorito.MejorOferta.Precio != 3900 {
				t.Fatalf("el arroz debe mostrar la oferta más barata de D1: %+v", favorito.MejorOferta)
			}
		}
	}

	if quitado, _ := repositorio.Quitar(ctx, usuario.ID, arrozJumbo); !quitado {
		t.Fatal("debe quitar el favorito")
	}
	if quitado, _ := repositorio.Quitar(ctx, usuario.ID, arrozJumbo); quitado {
		t.Fatal("quitar dos veces no debe reportar cambios")
	}
}

func TestListasDeMercado(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioListas(base.Pool)
	usuario := crearUsuario(t, "listas@correo.com")
	otro := crearUsuario(t, "otro@correo.com")
	arrozJumbo, _, leche := catalogoBasico(t)

	lista, err := repositorio.Crear(ctx, usuario.ID, "Mercado del mes")
	if err != nil || lista.Nombre != "Mercado del mes" {
		t.Fatalf("crear: %+v %v", lista, err)
	}
	if _, err := repositorio.Obtener(ctx, lista.ID, otro.ID); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("otro usuario no debe ver la lista: %v", err)
	}

	if err := repositorio.GuardarItem(ctx, lista.ID, arrozJumbo, 2); err != nil {
		t.Fatal(err)
	}
	_ = repositorio.GuardarItem(ctx, lista.ID, leche, 1)
	_ = repositorio.GuardarItem(ctx, lista.ID, arrozJumbo, 3)
	if err := repositorio.GuardarItem(ctx, lista.ID, 999999, 1); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("un producto inexistente debe dar no encontrado: %v", err)
	}

	if total, _ := repositorio.ContarItems(ctx, lista.ID); total != 2 {
		t.Fatalf("debe haber 2 ítems: %d", total)
	}
	if existe, _ := repositorio.ExisteItem(ctx, lista.ID, leche); !existe {
		t.Fatal("la leche debe estar en la lista")
	}

	items, err := repositorio.Items(ctx, lista.ID)
	if err != nil || len(items) != 2 || items[0].Cantidad != 3 || items[0].Subtotal != 13500 {
		t.Fatalf("ítems: %+v %v", items, err)
	}

	ofertas, err := repositorio.Ofertas(ctx, lista.ID)
	if err != nil || len(ofertas) != 3 {
		t.Fatalf("debe haber ofertas del arroz en 2 tiendas y de la leche en 1: %+v %v", ofertas, err)
	}

	renombrada, err := repositorio.Renombrar(ctx, lista.ID, usuario.ID, "Mercado semanal")
	if err != nil || renombrada.Nombre != "Mercado semanal" || renombrada.CantidadItems != 2 {
		t.Fatalf("renombrar: %+v %v", renombrada, err)
	}
	if _, err := repositorio.Renombrar(ctx, lista.ID, otro.ID, "x"); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("otro usuario no debe renombrar la lista: %v", err)
	}

	listas, _ := repositorio.Listar(ctx, usuario.ID)
	if total, _ := repositorio.Contar(ctx, usuario.ID); len(listas) != 1 || total != 1 {
		t.Fatalf("listar y contar: %d %d", len(listas), total)
	}

	if quitado, _ := repositorio.QuitarItem(ctx, lista.ID, leche); !quitado {
		t.Fatal("debe quitar la leche")
	}
	if quitado, _ := repositorio.QuitarItem(ctx, lista.ID, leche); quitado {
		t.Fatal("quitar dos veces no debe reportar cambios")
	}
	if eliminada, _ := repositorio.Eliminar(ctx, lista.ID, otro.ID); eliminada {
		t.Fatal("otro usuario no debe eliminar la lista")
	}
	if eliminada, _ := repositorio.Eliminar(ctx, lista.ID, usuario.ID); !eliminada {
		t.Fatal("el dueño debe poder eliminar la lista")
	}
}

func TestAlertasDePrecio(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioAlertas(base.Pool)
	usuario := crearUsuario(t, "alertas@correo.com")
	arrozJumbo, arrozD1, leche := catalogoBasico(t)

	if precio, err := repositorio.PrecioActual(ctx, arrozJumbo); err != nil || precio != 4500 {
		t.Fatalf("precio actual: %d %v", precio, err)
	}
	if _, err := repositorio.PrecioActual(ctx, 999999); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("un producto inexistente debe dar no encontrado: %v", err)
	}

	creada, err := repositorio.Guardar(ctx, usuario.ID, arrozJumbo, nil, 5000)
	if err != nil || !creada {
		t.Fatalf("crear alerta: %v %v", creada, err)
	}
	objetivo := int64(3000)
	if creada, _ := repositorio.Guardar(ctx, usuario.ID, arrozJumbo, nil, 5000); creada {
		t.Fatal("guardar de nuevo debe actualizar, no crear")
	}
	_, _ = repositorio.Guardar(ctx, usuario.ID, arrozD1, &objetivo, 5000)
	_, _ = repositorio.Guardar(ctx, usuario.ID, leche, nil, 4000)

	alertas, err := repositorio.Listar(ctx, usuario.ID)
	if total, _ := repositorio.Contar(ctx, usuario.ID); err != nil || len(alertas) != 3 || total != 3 {
		t.Fatalf("listar: %d %d %v", len(alertas), total, err)
	}

	disparadas, err := repositorio.Disparadas(ctx)
	if err != nil || len(disparadas) != 1 || disparadas[0].PrecioActual != 4500 {
		t.Fatalf("solo debe dispararse el arroz de Jumbo (bajó de 5000 a 4500, sin objetivo): %+v %v", disparadas, err)
	}

	if err := repositorio.MarcarNotificadas(ctx, []int64{disparadas[0].AlertaID}, []int64{4500}); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.MarcarNotificadas(ctx, nil, nil); err != nil {
		t.Fatal(err)
	}
	if disparadas, _ := repositorio.Disparadas(ctx); len(disparadas) != 0 {
		t.Fatalf("una alerta notificada no debe repetirse al mismo precio: %d", len(disparadas))
	}

	alzas, err := repositorio.ActualizarReferenciasAlza(ctx)
	if err != nil || alzas != 1 {
		t.Fatalf("la leche subió de 4000 a 4200 y debe actualizar su referencia: %d %v", alzas, err)
	}

	if quitada, _ := repositorio.Quitar(ctx, usuario.ID, leche); !quitada {
		t.Fatal("debe quitar la alerta")
	}
	if quitada, _ := repositorio.Quitar(ctx, usuario.ID, leche); quitada {
		t.Fatal("quitar dos veces no debe reportar cambios")
	}
}
