package servicios

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/seguridad"
)

var (
	ErrCredencialesInvalidas = errors.New("correo o contraseña incorrectos")
	ErrCuentaBloqueada       = errors.New("cuenta bloqueada temporalmente por intentos fallidos, intenta de nuevo más tarde")
	ErrCorreoRegistrado      = errors.New("ya existe una cuenta con ese correo")
	ErrSesionInvalida        = errors.New("sesión inválida o vencida, inicia sesión de nuevo")
	ErrContrasenaActual      = fmt.Errorf("%w: la contraseña actual no es correcta", ErrParametroInvalido)
)

const (
	maximoIntentosFallidos   = 5
	duracionBloqueo          = 15 * time.Minute
	longitudMinimaContrasena = 8
	longitudMaximaContrasena = 128
	longitudMinimaNombre     = 2
	longitudMaximaNombre     = 120
	longitudMaximaCorreo     = 255
	longitudMaximaToken      = 100
	tipoToken                = "Bearer"
)

type AlmacenUsuarios interface {
	Crear(ctx context.Context, nombre, correo, contrasenaHash, politicaVersion string) (modelos.Usuario, error)
	ContarAdministradores(ctx context.Context) (int, error)
	Eliminar(ctx context.Context, id int64) error
	BuscarPorCorreo(ctx context.Context, correo string) (modelos.Usuario, error)
	BuscarPorID(ctx context.Context, id int64) (modelos.Usuario, error)
	ActualizarNombre(ctx context.Context, id int64, nombre string) (modelos.Usuario, error)
	ActualizarContrasena(ctx context.Context, id int64, contrasenaHash string) error
	RegistrarIntentoFallido(ctx context.Context, id int64, maximoIntentos int, bloqueo time.Duration) error
	RegistrarAccesoExitoso(ctx context.Context, id int64) error
	CrearSesion(ctx context.Context, sesion modelos.NuevaSesion) error
	BuscarSesionPorHash(ctx context.Context, tokenHash string) (modelos.Sesion, error)
	RotarSesion(ctx context.Context, idAnterior int64, nueva modelos.NuevaSesion) error
	RevocarSesion(ctx context.Context, id int64, motivo string) error
	RevocarSesionesUsuario(ctx context.Context, usuarioID int64, motivo string) error
}

type DatosCliente struct {
	Agente string
	IP     string
}

type ServicioAutenticacion struct {
	almacen      AlmacenUsuarios
	tokens       *seguridad.GestorTokens
	registro     *slog.Logger
	hashFicticio string
}

func NuevoServicioAutenticacion(almacen AlmacenUsuarios, tokens *seguridad.GestorTokens, registro *slog.Logger) (*ServicioAutenticacion, error) {
	hashFicticio, err := seguridad.GenerarHash("contrasena-ficticia-para-tiempo-constante")
	if err != nil {
		return nil, err
	}
	return &ServicioAutenticacion{
		almacen:      almacen,
		tokens:       tokens,
		registro:     registro,
		hashFicticio: hashFicticio,
	}, nil
}

func (s *ServicioAutenticacion) Registrar(ctx context.Context, nombre, correo, contrasena string, aceptaPolitica bool, versionPolitica string, cliente DatosCliente) (modelos.RespuestaSesion, error) {
	if err := validarPolitica(aceptaPolitica, versionPolitica); err != nil {
		return modelos.RespuestaSesion{}, err
	}
	nombre, err := validarNombre(nombre)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}
	correo, err = validarCorreo(correo)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}
	if err := validarContrasena(contrasena); err != nil {
		return modelos.RespuestaSesion{}, err
	}

	hash, err := seguridad.GenerarHash(contrasena)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}

	usuario, err := s.almacen.Crear(ctx, nombre, correo, hash, versionPolitica)
	if errors.Is(err, modelos.ErrCorreoDuplicado) {
		return modelos.RespuestaSesion{}, ErrCorreoRegistrado
	}
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}

	s.registro.Info("usuario registrado", "usuario_id", usuario.ID)
	return s.crearSesion(ctx, usuario, cliente)
}

func (s *ServicioAutenticacion) IniciarSesion(ctx context.Context, correo, contrasena string, cliente DatosCliente) (modelos.RespuestaSesion, error) {
	correo = strings.ToLower(strings.TrimSpace(correo))
	if correo == "" || len(correo) > longitudMaximaCorreo || contrasena == "" || utf8.RuneCountInString(contrasena) > longitudMaximaContrasena {
		return modelos.RespuestaSesion{}, ErrCredencialesInvalidas
	}

	usuario, err := s.almacen.BuscarPorCorreo(ctx, correo)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		_, _ = seguridad.VerificarContrasena(contrasena, s.hashFicticio)
		return modelos.RespuestaSesion{}, ErrCredencialesInvalidas
	}
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}

	if usuario.BloqueadoHasta != nil && usuario.BloqueadoHasta.After(time.Now()) {
		return modelos.RespuestaSesion{}, ErrCuentaBloqueada
	}

	valida, err := seguridad.VerificarContrasena(contrasena, usuario.ContrasenaHash)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}
	if !valida {
		if err := s.almacen.RegistrarIntentoFallido(ctx, usuario.ID, maximoIntentosFallidos, duracionBloqueo); err != nil {
			return modelos.RespuestaSesion{}, err
		}
		s.registro.Warn("intento de inicio de sesión fallido", "usuario_id", usuario.ID, "ip", cliente.IP)
		return modelos.RespuestaSesion{}, ErrCredencialesInvalidas
	}

	if err := s.almacen.RegistrarAccesoExitoso(ctx, usuario.ID); err != nil {
		return modelos.RespuestaSesion{}, err
	}
	return s.crearSesion(ctx, usuario, cliente)
}

func (s *ServicioAutenticacion) Renovar(ctx context.Context, tokenRenovacion string, cliente DatosCliente) (modelos.RespuestaSesion, error) {
	if tokenRenovacion == "" || len(tokenRenovacion) > longitudMaximaToken {
		return modelos.RespuestaSesion{}, ErrSesionInvalida
	}

	sesion, err := s.almacen.BuscarSesionPorHash(ctx, seguridad.HashToken(tokenRenovacion))
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.RespuestaSesion{}, ErrSesionInvalida
	}
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}

	if sesion.RevocadoEn != nil {
		if sesion.Motivo != nil && *sesion.Motivo == modelos.MotivoRotada {
			s.registro.Warn("reutilización de un token ya rotado, posible robo: se cierran todas las sesiones del usuario",
				"usuario_id", sesion.UsuarioID, "ip", cliente.IP)
			if err := s.almacen.RevocarSesionesUsuario(ctx, sesion.UsuarioID, modelos.MotivoReutilizacion); err != nil {
				return modelos.RespuestaSesion{}, err
			}
		}
		return modelos.RespuestaSesion{}, ErrSesionInvalida
	}
	if time.Now().After(sesion.ExpiraEn) {
		return modelos.RespuestaSesion{}, ErrSesionInvalida
	}

	usuario, err := s.almacen.BuscarPorID(ctx, sesion.UsuarioID)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.RespuestaSesion{}, ErrSesionInvalida
	}
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}

	nueva, token, err := s.prepararSesion(usuario.ID, cliente)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}
	if err := s.almacen.RotarSesion(ctx, sesion.ID, nueva); err != nil {
		if errors.Is(err, modelos.ErrSesionYaRevocada) {
			return modelos.RespuestaSesion{}, ErrSesionInvalida
		}
		return modelos.RespuestaSesion{}, err
	}

	return s.respuesta(usuario, token)
}

func (s *ServicioAutenticacion) CerrarSesion(ctx context.Context, tokenRenovacion string) error {
	if tokenRenovacion == "" || len(tokenRenovacion) > longitudMaximaToken {
		return nil
	}

	sesion, err := s.almacen.BuscarSesionPorHash(ctx, seguridad.HashToken(tokenRenovacion))
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return nil
	}
	if err != nil {
		return err
	}
	return s.almacen.RevocarSesion(ctx, sesion.ID, modelos.MotivoCierre)
}

func (s *ServicioAutenticacion) Perfil(ctx context.Context, usuarioID int64) (modelos.PerfilUsuario, error) {
	usuario, err := s.almacen.BuscarPorID(ctx, usuarioID)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.PerfilUsuario{}, ErrSesionInvalida
	}
	if err != nil {
		return modelos.PerfilUsuario{}, err
	}
	return usuario.Perfil(), nil
}

func (s *ServicioAutenticacion) ActualizarPerfil(ctx context.Context, usuarioID int64, nombre string) (modelos.PerfilUsuario, error) {
	nombre, err := validarNombre(nombre)
	if err != nil {
		return modelos.PerfilUsuario{}, err
	}

	usuario, err := s.almacen.ActualizarNombre(ctx, usuarioID, nombre)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.PerfilUsuario{}, ErrSesionInvalida
	}
	if err != nil {
		return modelos.PerfilUsuario{}, err
	}
	return usuario.Perfil(), nil
}

func (s *ServicioAutenticacion) CambiarContrasena(ctx context.Context, usuarioID int64, actual, nueva string, cliente DatosCliente) (modelos.RespuestaSesion, error) {
	if err := validarContrasena(nueva); err != nil {
		return modelos.RespuestaSesion{}, err
	}
	if actual == nueva {
		return modelos.RespuestaSesion{}, fmt.Errorf("%w: la contraseña nueva debe ser distinta a la actual", ErrParametroInvalido)
	}

	usuario, err := s.almacen.BuscarPorID(ctx, usuarioID)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.RespuestaSesion{}, ErrSesionInvalida
	}
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}

	valida, err := seguridad.VerificarContrasena(actual, usuario.ContrasenaHash)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}
	if !valida {
		return modelos.RespuestaSesion{}, ErrContrasenaActual
	}

	hash, err := seguridad.GenerarHash(nueva)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}
	if err := s.almacen.ActualizarContrasena(ctx, usuario.ID, hash); err != nil {
		return modelos.RespuestaSesion{}, err
	}
	if err := s.almacen.RevocarSesionesUsuario(ctx, usuario.ID, modelos.MotivoCambioContrasena); err != nil {
		return modelos.RespuestaSesion{}, err
	}

	s.registro.Info("contraseña cambiada, sesiones anteriores cerradas", "usuario_id", usuario.ID)
	return s.crearSesion(ctx, usuario, cliente)
}

func (s *ServicioAutenticacion) crearSesion(ctx context.Context, usuario modelos.Usuario, cliente DatosCliente) (modelos.RespuestaSesion, error) {
	nueva, token, err := s.prepararSesion(usuario.ID, cliente)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}
	if err := s.almacen.CrearSesion(ctx, nueva); err != nil {
		return modelos.RespuestaSesion{}, err
	}
	return s.respuesta(usuario, token)
}

func (s *ServicioAutenticacion) prepararSesion(usuarioID int64, cliente DatosCliente) (modelos.NuevaSesion, string, error) {
	token, err := seguridad.GenerarTokenAleatorio()
	if err != nil {
		return modelos.NuevaSesion{}, "", err
	}
	return modelos.NuevaSesion{
		UsuarioID: usuarioID,
		TokenHash: seguridad.HashToken(token),
		ExpiraEn:  time.Now().Add(s.tokens.DuracionRenovacion()),
		Agente:    truncarTexto(cliente.Agente, 255),
		IP:        truncarTexto(cliente.IP, 45),
	}, token, nil
}

func (s *ServicioAutenticacion) respuesta(usuario modelos.Usuario, tokenRenovacion string) (modelos.RespuestaSesion, error) {
	acceso, expira, err := s.tokens.GenerarAcceso(usuario.ID, usuario.Rol)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}
	return modelos.RespuestaSesion{
		TokenAcceso:     acceso,
		TipoToken:       tipoToken,
		ExpiraEn:        expira,
		TokenRenovacion: tokenRenovacion,
		Usuario:         usuario.Perfil(),
	}, nil
}

func validarNombre(nombre string) (string, error) {
	nombre = strings.Join(strings.Fields(nombre), " ")
	longitud := utf8.RuneCountInString(nombre)
	if longitud < longitudMinimaNombre || longitud > longitudMaximaNombre {
		return "", fmt.Errorf("%w: el nombre debe tener entre %d y %d caracteres",
			ErrParametroInvalido, longitudMinimaNombre, longitudMaximaNombre)
	}
	return nombre, nil
}

func validarCorreo(correo string) (string, error) {
	correo = strings.ToLower(strings.TrimSpace(correo))
	errCorreo := fmt.Errorf("%w: el correo no es válido", ErrParametroInvalido)

	if correo == "" || len(correo) > longitudMaximaCorreo {
		return "", errCorreo
	}
	direccion, err := mail.ParseAddress(correo)
	if err != nil || direccion.Address != correo {
		return "", errCorreo
	}
	arroba := strings.LastIndex(correo, "@")
	if arroba < 1 || !strings.Contains(correo[arroba:], ".") {
		return "", errCorreo
	}
	return correo, nil
}

func validarContrasena(contrasena string) error {
	longitud := utf8.RuneCountInString(contrasena)
	if longitud < longitudMinimaContrasena || longitud > longitudMaximaContrasena {
		return fmt.Errorf("%w: la contraseña debe tener entre %d y %d caracteres",
			ErrParametroInvalido, longitudMinimaContrasena, longitudMaximaContrasena)
	}

	tieneLetra, tieneNumero := false, false
	for _, caracter := range contrasena {
		switch {
		case unicode.IsLetter(caracter):
			tieneLetra = true
		case unicode.IsDigit(caracter):
			tieneNumero = true
		}
	}
	if !tieneLetra || !tieneNumero {
		return fmt.Errorf("%w: la contraseña debe tener al menos una letra y un número", ErrParametroInvalido)
	}
	return nil
}

func truncarTexto(texto string, maximo int) string {
	runas := []rune(texto)
	if len(runas) <= maximo {
		return texto
	}
	return string(runas[:maximo])
}

func validarPolitica(acepta bool, version string) error {
	if !acepta {
		return fmt.Errorf("%w: debes aceptar la política de tratamiento de datos personales para crear tu cuenta", ErrParametroInvalido)
	}
	if version != modelos.VersionPolitica {
		return fmt.Errorf("%w: la política de privacidad cambió, recarga la página para leerla y aceptarla", ErrConflicto)
	}
	return nil
}

func (s *ServicioAutenticacion) EliminarCuenta(ctx context.Context, usuarioID int64, contrasena string) error {
	usuario, err := s.almacen.BuscarPorID(ctx, usuarioID)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return ErrSesionInvalida
	}
	if err != nil {
		return err
	}

	valida, err := seguridad.VerificarContrasena(contrasena, usuario.ContrasenaHash)
	if err != nil {
		return err
	}
	if !valida {
		return ErrContrasenaActual
	}

	if usuario.Rol == modelos.RolAdministrador {
		total, err := s.almacen.ContarAdministradores(ctx)
		if err != nil {
			return err
		}
		if total <= 1 {
			return fmt.Errorf("%w: eres el único administrador, entrega ese rol a otra cuenta antes de eliminar la tuya", ErrConflicto)
		}
	}

	if err := s.almacen.Eliminar(ctx, usuario.ID); err != nil {
		return err
	}

	s.registro.Info("cuenta eliminada por su titular", "usuario_id", usuario.ID)
	return nil
}
