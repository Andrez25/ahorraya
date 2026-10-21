package repositorios

import (
	"context"
	"os"
	"testing"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/pruebasbd"
)

var base *pruebasbd.BaseDePrueba

func TestMain(m *testing.M) {
	os.Exit(pruebasbd.Ejecutar(m, "repositorios", &base))
}

func preparar(t *testing.T) context.Context {
	t.Helper()
	pruebasbd.Requerir(t, base)
	base.Vaciar(t)
	return context.Background()
}

func crearUsuario(t *testing.T, correo string) modelos.Usuario {
	t.Helper()
	usuario, err := NuevoRepositorioUsuarios(base.Pool).Crear(context.Background(), "Usuario Prueba", correo, "hash", modelos.VersionPolitica)
	if err != nil {
		t.Fatalf("crear usuario: %v", err)
	}
	return usuario
}

func catalogoBasico(t *testing.T) (arrozJumbo, arrozD1, lecheJumbo int64) {
	t.Helper()
	arrozJumbo = base.CrearProducto(t, pruebasbd.Producto{Tienda: "jumbo", Sku: "J1", EAN: "7701", Nombre: "Arroz Diana 1 kg", Precio: 4500}, 0, 3)
	arrozD1 = base.CrearProducto(t, pruebasbd.Producto{Tienda: "d1", Sku: "D1", EAN: "7701", Nombre: "Arroz Diana 1 kg", Precio: 3900})
	lecheJumbo = base.CrearProducto(t, pruebasbd.Producto{Tienda: "jumbo", Sku: "J2", EAN: "7702", Nombre: "Leche Alquería 1 L", Precio: 4200})
	return
}
