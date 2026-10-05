package servicios

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/seguridad"
)

func TestValidarCorreo(t *testing.T) {
	validos := map[string]string{
		"andrez@correo.com":       "andrez@correo.com",
		"  Andrez@Correo.COM  ":   "andrez@correo.com",
		"nombre.apellido@sena.co": "nombre.apellido@sena.co",
	}
	for entrada, esperado := range validos {
		obtenido, err := validarCorreo(entrada)
		if err != nil || obtenido != esperado {
			t.Errorf("%q: se esperaba %q, se obtuvo %q (%v)", entrada, esperado, obtenido, err)
		}
	}

	invalidos := []string{"", "sinarroba", "a@b", "@correo.com", "Nombre <a@b.com>", "a b@correo.com"}
	for _, entrada := range invalidos {
		if _, err := validarCorreo(entrada); !errors.Is(err, ErrParametroInvalido) {
			t.Errorf("%q debería ser inválido", entrada)
		}
	}
}

func TestValidarContrasena(t *testing.T) {
	casos := map[string]bool{
		"Clave123":        true,
		"contraseña1":     true,
		"corta1":          false,
		"solamenteletras": false,
		"1234567890":      false,
	}
	for contrasena, valida := range casos {
		err := validarContrasena(contrasena)
		if valida && err != nil {
			t.Errorf("%q debería ser válida: %v", contrasena, err)
		}
		if !valida && !errors.Is(err, ErrParametroInvalido) {
			t.Errorf("%q debería ser inválida", contrasena)
		}
	}
}

func TestValidarNombre(t *testing.T) {
	nombre, err := validarNombre("  Sergio   Andrez  ")
	if err != nil || nombre != "Sergio Andrez" {
		t.Fatalf("se esperaba 'Sergio Andrez', se obtuvo %q (%v)", nombre, err)
	}
	if _, err := validarNombre("a"); !errors.Is(err, ErrParametroInvalido) {
		t.Fatal("un nombre de una letra debería ser inválido")
	}
}

func TestErrorContrasenaActualEsParametroInvalido(t *testing.T) {
	if !errors.Is(ErrContrasenaActual, ErrParametroInvalido) {
		t.Fatal("ErrContrasenaActual debe responder 400, no 401")
	}
}

func TestValidarPolitica(t *testing.T) {
	if err := validarPolitica(true, modelos.VersionPolitica); err != nil {
		t.Fatalf("aceptar la versión vigente debe ser válido: %v", err)
	}
	if err := validarPolitica(false, modelos.VersionPolitica); !errors.Is(err, ErrParametroInvalido) {
		t.Fatalf("no aceptar debe ser un parámetro inválido: %v", err)
	}
	for _, version := range []string{"", "2020-01", "2026-9"} {
		if err := validarPolitica(true, version); !errors.Is(err, ErrConflicto) {
			t.Fatalf("la versión %q no es la vigente y debe dar conflicto: %v", version, err)
		}
	}
}

type almacenEliminacion struct {
	AlmacenUsuarios
	usuario         modelos.Usuario
	administradores int
	eliminados      []int64
}

func (a *almacenEliminacion) BuscarPorID(_ context.Context, _ int64) (modelos.Usuario, error) {
	return a.usuario, nil
}

func (a *almacenEliminacion) ContarAdministradores(_ context.Context) (int, error) {
	return a.administradores, nil
}

func (a *almacenEliminacion) Eliminar(_ context.Context, id int64) error {
	a.eliminados = append(a.eliminados, id)
	return nil
}

func servicioEliminacion(t *testing.T, rol string, administradores int) (*ServicioAutenticacion, *almacenEliminacion) {
	t.Helper()
	hash, err := seguridad.GenerarHash("Clave1234")
	if err != nil {
		t.Fatal(err)
	}
	almacen := &almacenEliminacion{
		usuario:         modelos.Usuario{ID: 7, Correo: "a@correo.com", ContrasenaHash: hash, Rol: rol},
		administradores: administradores,
	}
	servicio, err := NuevoServicioAutenticacion(almacen, nil, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return servicio, almacen
}

func TestEliminarCuentaExigeLaContrasenaCorrecta(t *testing.T) {
	servicio, almacen := servicioEliminacion(t, modelos.RolUsuario, 1)

	if err := servicio.EliminarCuenta(context.Background(), 7, "ClaveIncorrecta9"); !errors.Is(err, ErrContrasenaActual) {
		t.Fatalf("una contraseña incorrecta debe rechazarse: %v", err)
	}
	if len(almacen.eliminados) != 0 {
		t.Fatal("no se debe eliminar nada con una contraseña incorrecta")
	}

	if err := servicio.EliminarCuenta(context.Background(), 7, "Clave1234"); err != nil {
		t.Fatalf("con la contraseña correcta se elimina: %v", err)
	}
	if len(almacen.eliminados) != 1 || almacen.eliminados[0] != 7 {
		t.Fatalf("se esperaba eliminar al usuario 7: %v", almacen.eliminados)
	}
}

func TestEliminarCuentaProtegeAlUnicoAdministrador(t *testing.T) {
	unico, almacenUnico := servicioEliminacion(t, modelos.RolAdministrador, 1)
	if err := unico.EliminarCuenta(context.Background(), 7, "Clave1234"); !errors.Is(err, ErrConflicto) {
		t.Fatalf("el único administrador no puede eliminarse: %v", err)
	}
	if len(almacenUnico.eliminados) != 0 {
		t.Fatal("no se debe eliminar al único administrador")
	}

	varios, almacenVarios := servicioEliminacion(t, modelos.RolAdministrador, 2)
	if err := varios.EliminarCuenta(context.Background(), 7, "Clave1234"); err != nil {
		t.Fatalf("un administrador puede eliminarse si hay otro: %v", err)
	}
	if len(almacenVarios.eliminados) != 1 {
		t.Fatal("se esperaba eliminar al administrador")
	}
}
