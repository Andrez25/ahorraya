package repositorios

import (
	"errors"
	"testing"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
)

func TestUsuariosCrearYBuscar(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioUsuarios(base.Pool)

	creado, err := repositorio.Crear(ctx, "Ana", "Ana@Correo.com", "hash", modelos.VersionPolitica)
	if err != nil || creado.ID == 0 || creado.Rol != modelos.RolUsuario {
		t.Fatalf("crear: %+v %v", creado, err)
	}
	if _, err := repositorio.Crear(ctx, "Otra", "ana@correo.com", "hash", modelos.VersionPolitica); !errors.Is(err, modelos.ErrCorreoDuplicado) {
		t.Fatalf("el correo sin distinguir mayúsculas debe ser duplicado: %v", err)
	}

	porCorreo, err := repositorio.BuscarPorCorreo(ctx, "ANA@correo.com")
	if err != nil || porCorreo.ID != creado.ID {
		t.Fatalf("buscar por correo: %+v %v", porCorreo, err)
	}
	if _, err := repositorio.BuscarPorID(ctx, creado.ID+100); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("un id inexistente debe dar no encontrado: %v", err)
	}

	renombrado, err := repositorio.ActualizarNombre(ctx, creado.ID, "Ana María")
	if err != nil || renombrado.Nombre != "Ana María" {
		t.Fatalf("actualizar nombre: %+v %v", renombrado, err)
	}
	if err := repositorio.ActualizarContrasena(ctx, creado.ID, "hash2"); err != nil {
		t.Fatal(err)
	}
	actual, _ := repositorio.BuscarPorID(ctx, creado.ID)
	if actual.ContrasenaHash != "hash2" {
		t.Fatalf("la contraseña no se actualizó: %q", actual.ContrasenaHash)
	}
}

func TestUsuariosBloqueoPorIntentosFallidos(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioUsuarios(base.Pool)
	usuario := crearUsuario(t, "bloqueo@correo.com")

	for range 2 {
		if err := repositorio.RegistrarIntentoFallido(ctx, usuario.ID, 3, time.Minute); err != nil {
			t.Fatal(err)
		}
	}
	actual, _ := repositorio.BuscarPorID(ctx, usuario.ID)
	if actual.IntentosFallidos != 2 || actual.BloqueadoHasta != nil {
		t.Fatalf("tras 2 intentos no debe bloquear: %+v", actual)
	}

	_ = repositorio.RegistrarIntentoFallido(ctx, usuario.ID, 3, time.Minute)
	actual, _ = repositorio.BuscarPorID(ctx, usuario.ID)
	if actual.BloqueadoHasta == nil || !actual.BloqueadoHasta.After(time.Now()) || actual.IntentosFallidos != 0 {
		t.Fatalf("al tercer intento debe bloquear y reiniciar el contador: %+v", actual)
	}

	if err := repositorio.RegistrarAccesoExitoso(ctx, usuario.ID); err != nil {
		t.Fatal(err)
	}
	actual, _ = repositorio.BuscarPorID(ctx, usuario.ID)
	if actual.BloqueadoHasta != nil {
		t.Fatal("un acceso exitoso debe quitar el bloqueo")
	}
}

func TestUsuariosSesionesYRotacion(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioUsuarios(base.Pool)
	usuario := crearUsuario(t, "sesion@correo.com")
	nueva := func(hash string) modelos.NuevaSesion {
		return modelos.NuevaSesion{UsuarioID: usuario.ID, TokenHash: hash, ExpiraEn: time.Now().Add(time.Hour), Agente: "go-test", IP: "127.0.0.1"}
	}

	if err := repositorio.CrearSesion(ctx, nueva("h1")); err != nil {
		t.Fatal(err)
	}
	sesion, err := repositorio.BuscarSesionPorHash(ctx, "h1")
	if err != nil || sesion.UsuarioID != usuario.ID || sesion.RevocadoEn != nil {
		t.Fatalf("buscar sesión: %+v %v", sesion, err)
	}
	if _, err := repositorio.BuscarSesionPorHash(ctx, "no-existe"); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("un hash desconocido debe dar no encontrado: %v", err)
	}

	if err := repositorio.RotarSesion(ctx, sesion.ID, nueva("h2")); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.RotarSesion(ctx, sesion.ID, nueva("h3")); !errors.Is(err, modelos.ErrSesionYaRevocada) {
		t.Fatalf("rotar una sesión ya rotada debe fallar: %v", err)
	}
	anterior, _ := repositorio.BuscarSesionPorHash(ctx, "h1")
	if anterior.RevocadoEn == nil || anterior.Motivo == nil || *anterior.Motivo != modelos.MotivoRotada {
		t.Fatalf("la sesión anterior debe quedar revocada por rotación: %+v", anterior)
	}

	segunda, _ := repositorio.BuscarSesionPorHash(ctx, "h2")
	if err := repositorio.RevocarSesion(ctx, segunda.ID, modelos.MotivoCierre); err != nil {
		t.Fatal(err)
	}
	_ = repositorio.CrearSesion(ctx, nueva("h4"))
	if err := repositorio.RevocarSesionesUsuario(ctx, usuario.ID, modelos.MotivoCambioContrasena); err != nil {
		t.Fatal(err)
	}
	cuarta, _ := repositorio.BuscarSesionPorHash(ctx, "h4")
	if cuarta.RevocadoEn == nil {
		t.Fatal("revocar las sesiones del usuario debe cerrar todas")
	}
}

func TestUsuariosEliminarEnCascada(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioUsuarios(base.Pool)
	usuario := crearUsuario(t, "borrar@correo.com")
	arroz, _, _ := catalogoBasico(t)

	_ = repositorio.CrearSesion(ctx, modelos.NuevaSesion{UsuarioID: usuario.ID, TokenHash: "s", ExpiraEn: time.Now().Add(time.Hour), IP: "127.0.0.1"})
	_ = NuevoRepositorioFavoritos(base.Pool).Agregar(ctx, usuario.ID, arroz)
	lista, _ := NuevoRepositorioListas(base.Pool).Crear(ctx, usuario.ID, "Mercado")
	_ = NuevoRepositorioListas(base.Pool).GuardarItem(ctx, lista.ID, arroz, 2)
	_, _ = NuevoRepositorioAlertas(base.Pool).Guardar(ctx, usuario.ID, arroz, nil, 4500)

	if total, _ := repositorio.ContarAdministradores(ctx); total != 0 {
		t.Fatalf("no debe haber administradores: %d", total)
	}
	if err := repositorio.Eliminar(ctx, usuario.ID); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.Eliminar(ctx, usuario.ID); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("eliminar dos veces debe dar no encontrado: %v", err)
	}

	for _, tabla := range []string{"sesiones", "favoritos", "listas", "items_lista", "alertas_precio"} {
		var total int
		if err := base.Pool.QueryRow(ctx, "SELECT COUNT(*) FROM "+tabla).Scan(&total); err != nil {
			t.Fatal(err)
		}
		if total != 0 {
			t.Fatalf("la tabla %s debe quedar vacía tras eliminar la cuenta, tiene %d filas", tabla, total)
		}
	}
}

func TestUsuariosRecuperacionDeContrasena(t *testing.T) {
	ctx := preparar(t)
	repositorio := NuevoRepositorioUsuarios(base.Pool)
	usuario := crearUsuario(t, "recuperar@correo.com")
	_ = repositorio.CrearSesion(ctx, modelos.NuevaSesion{UsuarioID: usuario.ID, TokenHash: "s", ExpiraEn: time.Now().Add(time.Hour), IP: "127.0.0.1"})

	ultima, err := repositorio.UltimaSolicitudRecuperacion(ctx, usuario.ID)
	if err != nil || ultima != nil {
		t.Fatalf("sin solicitudes previas debe ser nil: %v %v", ultima, err)
	}
	if err := repositorio.CrearTokenRecuperacion(ctx, usuario.ID, "viejo", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if err := repositorio.CrearTokenRecuperacion(ctx, usuario.ID, "nuevo", time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	if ultima, _ = repositorio.UltimaSolicitudRecuperacion(ctx, usuario.ID); ultima == nil {
		t.Fatal("debe registrar la fecha de la última solicitud")
	}

	if _, err := repositorio.RestablecerContrasena(ctx, "viejo", "hash-nuevo"); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("un enlace reemplazado no debe servir: %v", err)
	}
	id, err := repositorio.RestablecerContrasena(ctx, "nuevo", "hash-nuevo")
	if err != nil || id != usuario.ID {
		t.Fatalf("restablecer: %d %v", id, err)
	}
	if _, err := repositorio.RestablecerContrasena(ctx, "nuevo", "otro"); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("un enlace usado no debe servir dos veces: %v", err)
	}

	actual, _ := repositorio.BuscarPorID(ctx, usuario.ID)
	sesion, _ := repositorio.BuscarSesionPorHash(ctx, "s")
	if actual.ContrasenaHash != "hash-nuevo" || sesion.RevocadoEn == nil {
		t.Fatalf("debe cambiar la contraseña y cerrar las sesiones: %q %v", actual.ContrasenaHash, sesion.RevocadoEn)
	}

	_ = repositorio.CrearTokenRecuperacion(ctx, usuario.ID, "vencido", time.Now().Add(-time.Minute))
	if _, err := repositorio.RestablecerContrasena(ctx, "vencido", "x"); !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		t.Fatalf("un enlace vencido no debe servir: %v", err)
	}
}
