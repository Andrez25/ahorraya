package repositorios

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/scraping"
)

func TestAdminRolesYUsuarios(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioAdmin(base.Pool)
	usuario := crearUsuario(t, "admin@correo.com")
	crearUsuario(t, "cliente@correo.com")

	if rol, err := repositorio.RolDe(ctx, usuario.ID); err != nil || rol != modelos.RolUsuario {
		t.Fatalf("rol inicial: %q %v", rol, err)
	}
	if _, err := repositorio.RolDe(ctx, 999999); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("un usuario inexistente debe dar no encontrado: %v", err)
	}

	promovido, err := repositorio.CambiarRolPorCorreo(ctx, "ADMIN@correo.com", modelos.RolAdministrador)
	if err != nil || promovido.Rol != modelos.RolAdministrador {
		t.Fatalf("promover por correo: %+v %v", promovido, err)
	}
	if total, _ := NuevoRepositorioUsuarios(base.Pool).ContarAdministradores(ctx); total != 1 {
		t.Fatalf("debe haber un administrador: %d", total)
	}
	if degradado, err := repositorio.CambiarRol(ctx, usuario.ID, modelos.RolUsuario); err != nil || degradado.Rol != modelos.RolUsuario {
		t.Fatalf("cambiar rol: %+v %v", degradado, err)
	}
	if _, err := repositorio.CambiarRol(ctx, 999999, modelos.RolUsuario); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("cambiar el rol de un usuario inexistente: %v", err)
	}

	_ = NuevoRepositorioUsuarios(base.Pool).RegistrarIntentoFallido(ctx, usuario.ID, 1, time.Hour)
	desbloqueado, err := repositorio.Desbloquear(ctx, usuario.ID)
	if err != nil || desbloqueado.BloqueadoHasta != nil {
		t.Fatalf("desbloquear: %+v %v", desbloqueado, err)
	}

	usuarios, total, err := repositorio.Usuarios(ctx, "", 10, 0)
	if err != nil || total != 2 || len(usuarios) != 2 {
		t.Fatalf("listar usuarios: %d %v", total, err)
	}
	if _, total, _ := repositorio.Usuarios(ctx, "%cliente%", 10, 0); total != 1 {
		t.Fatalf("filtrar usuarios por correo: %d", total)
	}
}

func TestAdminTiendasYEstadisticas(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioAdmin(base.Pool)
	catalogoBasico(t)
	crearUsuario(t, "estadisticas@correo.com")

	tiendas, err := repositorio.Tiendas(ctx)
	if err != nil || len(tiendas) == 0 {
		t.Fatalf("tiendas: %v", err)
	}

	pausa, activa, categoria := int32(2500), false, "Mercado"
	tienda, err := repositorio.ActualizarTienda(ctx, "jumbo", modelos.CambiosTienda{Activa: &activa, PausaMs: &pausa, CategoriaRaiz: &categoria})
	if err != nil || tienda.Activa || tienda.PausaMs != 2500 || tienda.CategoriaRaiz != "Mercado" || tienda.Productos != 2 {
		t.Fatalf("actualizar tienda: %+v %v", tienda, err)
	}
	vacia := ""
	if tienda, _ := repositorio.ActualizarTienda(ctx, "jumbo", modelos.CambiosTienda{CategoriaRaiz: &vacia, Excluidas: &vacia}); tienda.CategoriaRaiz != "" {
		t.Fatalf("una categoría vacía debe borrarse: %q", tienda.CategoriaRaiz)
	}
	if _, err := repositorio.ActualizarTienda(ctx, "no-existe", modelos.CambiosTienda{}); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("una tienda inexistente debe dar no encontrado: %v", err)
	}

	estadisticas, err := repositorio.Estadisticas(ctx)
	if err != nil || estadisticas.Usuarios != 1 || estadisticas.ProductosActivos != 3 || estadisticas.PreciosGuardados != 4 {
		t.Fatalf("estadísticas: %+v %v", estadisticas, err)
	}
}

func TestAdminTerminosYSolicitudesDeScraping(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioAdmin(base.Pool)
	usuario := crearUsuario(t, "scraping@correo.com")

	termino, err := repositorio.CrearTermino(ctx, "arroz")
	if err != nil || !termino.Activo {
		t.Fatalf("crear término: %+v %v", termino, err)
	}
	if _, err := repositorio.CrearTermino(ctx, "arroz"); !errors.Is(err, modelos.ErrDuplicado) {
		t.Fatalf("un término repetido debe dar duplicado: %v", err)
	}
	if cambiado, err := repositorio.CambiarEstadoTermino(ctx, termino.ID, false); err != nil || cambiado.Activo {
		t.Fatalf("desactivar término: %+v %v", cambiado, err)
	}
	if _, err := repositorio.CambiarEstadoTermino(ctx, 9999, true); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("un término inexistente debe dar no encontrado: %v", err)
	}
	if terminos, _ := repositorio.Terminos(ctx); len(terminos) != 1 {
		t.Fatalf("debe haber un término: %d", len(terminos))
	}
	if eliminado, _ := repositorio.EliminarTermino(ctx, termino.ID); !eliminado {
		t.Fatal("debe eliminar el término")
	}

	id, err := repositorio.CrearSolicitudScraping(ctx, usuario.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repositorio.CrearSolicitudScraping(ctx, usuario.ID); !errors.Is(err, modelos.ErrDuplicado) {
		t.Fatalf("no debe haber dos solicitudes pendientes a la vez: %v", err)
	}
	tomada, err := repositorio.TomarSolicitudPendiente(ctx)
	if err != nil || tomada != id {
		t.Fatalf("tomar solicitud: %d %v", tomada, err)
	}
	if _, err := repositorio.TomarSolicitudPendiente(ctx); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("sin solicitudes pendientes debe dar no encontrado: %v", err)
	}
	if err := repositorio.FinalizarSolicitudScraping(ctx, tomada, errors.New("tienda caída")); err != nil {
		t.Fatal(err)
	}

	segunda, _ := repositorio.CrearSolicitudScraping(ctx, usuario.ID)
	_, _ = repositorio.TomarSolicitudPendiente(ctx)
	if cerradas, _ := repositorio.CerrarSolicitudesInterrumpidas(ctx); cerradas != 1 {
		t.Fatalf("debe cerrar la solicitud en curso: %d", cerradas)
	}
	_ = repositorio.FinalizarSolicitudScraping(ctx, segunda, nil)

	solicitudes, err := repositorio.SolicitudesScraping(ctx, 10)
	if err != nil || len(solicitudes) != 2 || solicitudes[1].Estado != "fallida" {
		t.Fatalf("solicitudes: %+v %v", solicitudes, err)
	}
}

func TestScrapingGuardarLoteEjecucionesYLimpieza(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioScraping(base.Pool)
	admin := NuevoRepositorioAdmin(base.Pool)

	tiendas, err := repositorio.TiendasActivas(ctx)
	if err != nil || len(tiendas) == 0 {
		t.Fatalf("tiendas activas: %v", err)
	}
	jumbo := tiendas[0]
	for _, tienda := range tiendas {
		if tienda.Codigo == "jumbo" {
			jumbo = tienda
		}
	}

	_, _ = admin.CrearTermino(ctx, "leche")
	if terminos, err := repositorio.TerminosActivos(ctx); err != nil || len(terminos) != 1 {
		t.Fatalf("términos activos: %v %v", terminos, err)
	}

	ejecucion, err := repositorio.IniciarEjecucion(ctx, jumbo.ID)
	if err != nil {
		t.Fatal(err)
	}
	productos := []scraping.ProductoExtraido{
		{SkuExterno: "A1", EAN: "770100", Nombre: strings.Repeat("Leche entera ", 40), URL: "https://jumbo/a1", Precio: 4200, PrecioLista: 4800, Disponible: true, Cantidad: 1, Unidad: "l"},
		{SkuExterno: "A2", Nombre: "Pan tajado", URL: "https://jumbo/a2", Precio: 6500, Disponible: true},
	}
	hace90 := time.Now().AddDate(0, 0, -90)
	if err := repositorio.GuardarLote(ctx, jumbo.ID, hace90, productos); err != nil {
		t.Fatal(err)
	}
	productos[1].Precio = 6000
	if err := repositorio.GuardarLote(ctx, jumbo.ID, time.Now(), productos[1:]); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.GuardarLote(ctx, jumbo.ID, time.Now(), nil); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.FinalizarEjecucion(ctx, ejecucion, 2, nil); err != nil {
		t.Fatal(err)
	}
	fallida, _ := repositorio.IniciarEjecucion(ctx, jumbo.ID)
	if err := repositorio.FinalizarEjecucion(ctx, fallida, 0, errors.New(strings.Repeat("x", 3000))); err != nil {
		t.Fatal(err)
	}

	var nombre string
	_ = base.Pool.QueryRow(ctx, `SELECT nombre FROM productos WHERE sku_externo = 'A1'`).Scan(&nombre)
	if len([]rune(nombre)) != 300 {
		t.Fatalf("el nombre debe recortarse a 300 caracteres: %d", len([]rune(nombre)))
	}

	ejecuciones, total, err := admin.Ejecuciones(ctx, "jumbo", 10, 0)
	if err != nil || total != 2 || ejecuciones[1].DuracionSegundos == nil {
		t.Fatalf("ejecuciones: %d %+v %v", total, ejecuciones, err)
	}
	if tienda, _ := admin.ActualizarTienda(ctx, "jumbo", modelos.CambiosTienda{}); tienda.UltimaEjecucion == nil || tienda.UltimaEjecucion.Estado != "fallida" {
		t.Fatalf("la tienda debe mostrar su última ejecución: %+v", tienda.UltimaEjecucion)
	}

	nombres, err := admin.NombresProductos(ctx)
	if err != nil || len(nombres) != 2 {
		t.Fatalf("nombres de productos: %v %v", nombres, err)
	}
	if err := admin.GuardarMedidas(ctx, []int64{nombres[1].ID}, []float64{0.5}, []string{"kg"}); err != nil {
		t.Fatal(err)
	}
	if err := admin.GuardarMedidas(ctx, nil, nil, nil); err != nil {
		t.Fatal(err)
	}

	resultado, err := repositorio.LimpiarAntiguos(ctx, time.Now().AddDate(0, 0, -60))
	if err != nil || resultado.Precios != 2 || resultado.Productos != 1 {
		t.Fatalf("debe borrar los 2 precios de hace 90 días y la leche que quedó sin precios: %+v %v", resultado, err)
	}
}
