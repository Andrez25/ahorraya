package servicios

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/Andrez25/ahorraya/internal/correo"
	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/pruebasbd"
	"github.com/Andrez25/ahorraya/internal/repositorios"
	"github.com/Andrez25/ahorraya/internal/scraping"
	"github.com/Andrez25/ahorraya/internal/seguridad"
)

var base *pruebasbd.BaseDePrueba

func TestMain(m *testing.M) {
	os.Exit(pruebasbd.Ejecutar(m, "servicios", &base))
}

func registroMudo() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

type proveedorFalso struct {
	codigo    string
	productos map[string][]scraping.ProductoExtraido
	err       error
}

func (p proveedorFalso) Codigo() string { return p.codigo }

func (p proveedorFalso) Buscar(_ context.Context, termino string, _ int) ([]scraping.ProductoExtraido, error) {
	return p.productos[termino], p.err
}

type enviadorFalso struct {
	enviados []correo.Mensaje
	err      error
}

func (e *enviadorFalso) Enviar(_ context.Context, mensaje correo.Mensaje) error {
	if e.err != nil {
		return e.err
	}
	e.enviados = append(e.enviados, mensaje)
	return nil
}

func TestScrapingGuardaPreciosYActivaElCortacircuitos(t *testing.T) {
	pruebasbd.Requerir(t, base)
	base.Vaciar(t)
	ctx := context.Background()
	repositorio := repositorios.NuevoRepositorioScraping(base.Pool)
	opciones := OpcionesScraping{Zona: time.UTC, TiempoMaximo: time.Minute, LimitePorTermino: 50, TamanoLote: 2, UmbralCorte: 2, DiasRetencion: 60}

	sinTerminos := NuevoServicioScraping(repositorio, registroMudo(), opciones)
	if err := sinTerminos.EjecutarTodo(ctx); err == nil {
		t.Fatal("sin términos de búsqueda debe fallar")
	}

	admin := repositorios.NuevoRepositorioAdmin(base.Pool)
	for _, termino := range []string{"arroz", "leche", "panela"} {
		if _, err := admin.CrearTermino(ctx, termino); err != nil {
			t.Fatal(err)
		}
	}

	producto := func(sku, nombre string, precio int64) scraping.ProductoExtraido {
		return scraping.ProductoExtraido{SkuExterno: sku, EAN: "77" + sku, Nombre: nombre, URL: "https://tienda/" + sku, Precio: precio, Disponible: true}
	}
	jumbo := proveedorFalso{codigo: "jumbo", productos: map[string][]scraping.ProductoExtraido{
		"arroz": {producto("1", "Arroz Diana", 4500), producto("2", "Arroz Roa", 4300), producto("3", "Arroz Florhuila", 4100)},
		"leche": {producto("4", "Leche Alquería", 4200), producto("1", "Arroz Diana", 4500)},
	}}
	d1 := proveedorFalso{codigo: "d1", err: scraping.ErrLimiteExcedido}

	servicio := NuevoServicioScraping(repositorio, registroMudo(), opciones, jumbo, d1)
	err := servicio.EjecutarTodo(ctx)
	if err == nil || !strings.Contains(err.Error(), "d1") || strings.Contains(err.Error(), "jumbo") {
		t.Fatalf("solo D1 debe fallar (cortacircuitos): %v", err)
	}

	var productos, precios int
	_ = base.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM productos`).Scan(&productos)
	_ = base.Pool.QueryRow(ctx, `SELECT COUNT(*) FROM precios`).Scan(&precios)
	if productos != 4 || precios != 4 {
		t.Fatalf("Jumbo debe guardar 4 productos únicos con su precio: %d productos, %d precios", productos, precios)
	}

	ejecuciones, total, _ := admin.Ejecuciones(ctx, "", 10, 0)
	estados := map[string]string{}
	for _, ejecucion := range ejecuciones {
		estados[ejecucion.TiendaCodigo] = ejecucion.Estado
	}
	if total != 2 || estados["jumbo"] != "exitosa" || estados["d1"] != "fallida" {
		t.Fatalf("ejecuciones registradas: %v", estados)
	}

	todoFalla := NuevoServicioScraping(repositorio, registroMudo(), opciones, proveedorFalso{codigo: "jumbo", err: errors.New("tienda caída")})
	if err := todoFalla.EjecutarTodo(ctx); err == nil {
		t.Fatal("si todas las búsquedas fallan la tienda debe reportarse como fallida")
	}
}

func TestNotificarBajadasDePrecio(t *testing.T) {
	pruebasbd.Requerir(t, base)
	base.Vaciar(t)
	ctx := context.Background()
	almacen := repositorios.NuevoRepositorioAlertas(base.Pool)
	usuario, _ := repositorios.NuevoRepositorioUsuarios(base.Pool).Crear(ctx, "Ana", "ana@correo.com", "hash", modelos.VersionPolitica)
	arroz := base.CrearProducto(t, pruebasbd.Producto{Tienda: "jumbo", Sku: "A", EAN: "1", Nombre: "Arroz", Precio: 4000})

	enviador := &enviadorFalso{}
	servicio := NuevoServicioAlertas(almacen, enviador, registroMudo())
	if _, err := servicio.Guardar(ctx, usuario.ID, arroz, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := base.Pool.Exec(ctx, `UPDATE alertas_precio SET precio_referencia = 5000`); err != nil {
		t.Fatal(err)
	}

	fallido := NuevoServicioAlertas(almacen, &enviadorFalso{err: errors.New("smtp caído")}, registroMudo())
	if err := fallido.NotificarBajadas(ctx); err != nil {
		t.Fatal(err)
	}
	if err := servicio.NotificarBajadas(ctx); err != nil {
		t.Fatal(err)
	}
	if len(enviador.enviados) != 1 || enviador.enviados[0].Para != "ana@correo.com" {
		t.Fatalf("si el primer envío falla, la alerta debe reintentarse en la siguiente revisión: %+v", enviador.enviados)
	}
	if err := servicio.NotificarBajadas(ctx); err != nil || len(enviador.enviados) != 1 {
		t.Fatalf("no debe repetir el aviso al mismo precio: %d %v", len(enviador.enviados), err)
	}

	objetivo := int64(100)
	if _, err := servicio.Guardar(ctx, usuario.ID, arroz, &objetivo); err != nil {
		t.Fatal(err)
	}
	if _, err := servicio.Guardar(ctx, usuario.ID, 999999, nil); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("un producto inexistente debe dar no encontrado: %v", err)
	}
	if err := servicio.Quitar(ctx, usuario.ID, arroz); err != nil {
		t.Fatal(err)
	}
	if err := servicio.Quitar(ctx, usuario.ID, arroz); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("quitar una alerta inexistente debe dar no encontrado: %v", err)
	}
}

func TestAutenticacionContraPostgres(t *testing.T) {
	pruebasbd.Requerir(t, base)
	base.Vaciar(t)
	ctx := context.Background()
	tokens, _ := seguridad.NuevoGestorTokens("secreto-de-pruebas-con-mas-de-32-caracteres", time.Minute, time.Hour)
	servicio, err := NuevoServicioAutenticacion(repositorios.NuevoRepositorioUsuarios(base.Pool), tokens, registroMudo())
	if err != nil {
		t.Fatal(err)
	}
	cliente := DatosCliente{Agente: "go-test", IP: "127.0.0.1"}

	sesion, err := servicio.Registrar(ctx, datosRegistroAna("ana@correo.com"), cliente)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := servicio.Registrar(ctx, datosRegistroAna("ANA@correo.com"), cliente); !errors.Is(err, ErrCorreoRegistrado) {
		t.Fatalf("correo repetido: %v", err)
	}

	renovada, err := servicio.Renovar(ctx, sesion.TokenRenovacion, cliente)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := servicio.Renovar(ctx, sesion.TokenRenovacion, cliente); !errors.Is(err, ErrSesionInvalida) {
		t.Fatalf("reusar un token rotado debe ser sesión inválida: %v", err)
	}
	if _, err := servicio.Renovar(ctx, renovada.TokenRenovacion, cliente); !errors.Is(err, ErrSesionInvalida) {
		t.Fatalf("detectar la reutilización debe cerrar también la sesión nueva: %v", err)
	}
	if _, err := servicio.Renovar(ctx, "desconocido", cliente); !errors.Is(err, ErrSesionInvalida) {
		t.Fatalf("un token desconocido debe ser sesión inválida: %v", err)
	}

	for range maximoIntentosFallidos {
		if _, err := servicio.IniciarSesion(ctx, "ana@correo.com", "Incorrecta1", cliente); !errors.Is(err, ErrCredencialesInvalidas) {
			t.Fatalf("contraseña incorrecta: %v", err)
		}
	}
	if _, err := servicio.IniciarSesion(ctx, "ana@correo.com", "ClavePrueba123", cliente); !errors.Is(err, ErrCuentaBloqueada) {
		t.Fatalf("tras %d intentos fallidos la cuenta debe bloquearse: %v", maximoIntentosFallidos, err)
	}
	if _, err := servicio.IniciarSesion(ctx, "nadie@correo.com", "ClavePrueba123", cliente); !errors.Is(err, ErrCredencialesInvalidas) {
		t.Fatalf("un correo inexistente no debe revelarse: %v", err)
	}

	perfil, err := servicio.Perfil(ctx, sesion.Usuario.ID)
	if err != nil || perfil.Correo != "ana@correo.com" {
		t.Fatalf("perfil: %+v %v", perfil, err)
	}
	if _, err := servicio.Perfil(ctx, 999999); err == nil {
		t.Fatal("el perfil de un usuario inexistente debe fallar")
	}

	nueva, err := servicio.CambiarContrasena(ctx, sesion.Usuario.ID, "ClavePrueba123", "NuevaClave456", cliente)
	if err != nil {
		t.Fatal(err)
	}
	if err := servicio.CerrarSesion(ctx, nueva.TokenRenovacion); err != nil {
		t.Fatal(err)
	}
	if err := servicio.CerrarSesion(ctx, "desconocido"); err != nil {
		t.Fatalf("cerrar una sesión desconocida no debe fallar: %v", err)
	}
	if err := servicio.EliminarCuenta(ctx, sesion.Usuario.ID, "NuevaClave456"); err != nil {
		t.Fatal(err)
	}
}

func TestCatalogoFavoritosYListasContraPostgres(t *testing.T) {
	pruebasbd.Requerir(t, base)
	base.Vaciar(t)
	ctx := context.Background()
	usuario, _ := repositorios.NuevoRepositorioUsuarios(base.Pool).Crear(ctx, "Ana", "ana@correo.com", "hash", modelos.VersionPolitica)
	arroz := base.CrearProducto(t, pruebasbd.Producto{Tienda: "jumbo", Sku: "A", EAN: "1", Nombre: "Arroz Diana", Precio: 4500})
	base.CrearProducto(t, pruebasbd.Producto{Tienda: "d1", Sku: "B", EAN: "1", Nombre: "Arroz Diana", Precio: 3900})

	catalogo := NuevoServicioCatalogo(repositorios.NuevoRepositorioCatalogo(base.Pool))
	if productos, paginacion, err := catalogo.Buscar(ctx, ParametrosBusqueda{Consulta: "arroz"}); err != nil || len(productos) != 2 || paginacion.Total != 2 {
		t.Fatalf("buscar: %d %+v %v", len(productos), paginacion, err)
	}
	if _, _, err := catalogo.Buscar(ctx, ParametrosBusqueda{Consulta: "arroz", Tienda: "Jumbo", Unidad: "litros"}); !errors.Is(err, ErrParametroInvalido) {
		t.Fatalf("una unidad desconocida debe ser inválida: %v", err)
	}
	if grupos, _, err := catalogo.Comparar(ctx, ParametrosComparacion{Consulta: "arroz"}); err != nil || len(grupos) != 1 {
		t.Fatalf("comparar: %d %v", len(grupos), err)
	}
	if _, err := catalogo.Historial(ctx, arroz, 1000); !errors.Is(err, ErrParametroInvalido) {
		t.Fatalf("demasiados días de historial: %v", err)
	}
	if tiendas, err := catalogo.Tiendas(ctx); err != nil || len(tiendas) == 0 {
		t.Fatalf("tiendas: %v", err)
	}

	favoritos := NuevoServicioFavoritos(repositorios.NuevoRepositorioFavoritos(base.Pool))
	if creado, err := favoritos.Agregar(ctx, usuario.ID, arroz); err != nil || !creado {
		t.Fatalf("agregar favorito: %v %v", creado, err)
	}
	if lista, _, err := favoritos.Listar(ctx, usuario.ID, 1, 10); err != nil || len(lista) != 1 || lista[0].MejorOferta == nil {
		t.Fatalf("listar favoritos con mejor oferta: %+v %v", lista, err)
	}
	if err := favoritos.Quitar(ctx, usuario.ID, arroz); err != nil {
		t.Fatal(err)
	}
	if err := favoritos.Quitar(ctx, usuario.ID, arroz); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("quitar un favorito inexistente: %v", err)
	}

	listas := NuevoServicioListas(repositorios.NuevoRepositorioListas(base.Pool))
	lista, err := listas.Crear(ctx, usuario.ID, "  Mercado  ")
	if err != nil || lista.Nombre != "Mercado" {
		t.Fatalf("crear lista: %+v %v", lista, err)
	}
	if _, err := listas.GuardarItem(ctx, usuario.ID, lista.ID, arroz, 2); err != nil {
		t.Fatal(err)
	}
	comparacion, err := listas.Comparar(ctx, usuario.ID, lista.ID)
	if err != nil || comparacion.MejorTienda == nil {
		t.Fatalf("comparar lista: %+v %v", comparacion, err)
	}
	if _, err := listas.Detalle(ctx, usuario.ID+1, lista.ID); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("otro usuario no debe ver la lista: %v", err)
	}
	if err := listas.QuitarItem(ctx, usuario.ID, lista.ID, arroz); err != nil {
		t.Fatal(err)
	}
	if err := listas.QuitarItem(ctx, usuario.ID, lista.ID, arroz); !errors.Is(err, ErrNoEncontrado) {
		t.Fatalf("quitar un ítem inexistente: %v", err)
	}
	if err := listas.Eliminar(ctx, usuario.ID, lista.ID); err != nil {
		t.Fatal(err)
	}
}

func datosRegistroAna(correo string) DatosRegistro {
	return DatosRegistro{
		Nombre:          "Ana",
		Correo:          correo,
		Contrasena:      "ClavePrueba123",
		AceptaPolitica:  true,
		VersionPolitica: modelos.VersionPolitica,
	}
}
