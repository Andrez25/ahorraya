package servicios

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/seguridad"
)

var (
	ErrCredencialesInvalidas = errors.New("correo o contraseña incorrectos")
	ErrCuentaBloqueada       = errors.New("cuenta bloqueada temporalmente por intentos fallidos, intenta de nuevo más tarde")
	ErrCorreoRegistrado      = errors.New("ya existe una cuenta con ese correo")
	ErrSesionInvalida        = errors.New("sesión inválida o vencida, inicia sesión de nuevo")
	ErrContrasenaActual      = fmt.Errorf("%w: la contraseña actual no es correcta", ErrParametroInvalido)
	errUnicoAdministrador    = fmt.Errorf("%w: eres el único administrador, entrega ese rol a otra cuenta antes de eliminar la tuya", ErrConflicto)
	errContrasenaRepetida    = fmt.Errorf("%w: la contraseña nueva debe ser distinta a la actual", ErrParametroInvalido)
)

const (
	maximoIntentosFallidos = 5
	duracionBloqueo        = 15 * time.Minute
	longitudMaximaAgente   = 255
	longitudMaximaIP       = 45
	tipoToken              = "Bearer"
	contrasenaFicticia     = "contrasena-ficticia-para-tiempo-constante"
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
	hashFicticio, err := seguridad.GenerarHash(contrasenaFicticia)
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

func (s *ServicioAutenticacion) Registrar(ctx context.Context, datos DatosRegistro, cliente DatosCliente) (modelos.RespuestaSesion, error) {
	datos, err := validarRegistro(datos)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}

	hash, err := seguridad.GenerarHash(datos.Contrasena)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}

	usuario, err := s.almacen.Crear(ctx, datos.Nombre, datos.Correo, hash, datos.VersionPolitica)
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
	correo = normalizarCorreo(correo)
	if !sonCredencialesPlausibles(correo, contrasena) {
		return modelos.RespuestaSesion{}, ErrCredencialesInvalidas
	}

	usuario, err := s.almacen.BuscarPorCorreo(ctx, correo)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		s.igualarTiempoDeRespuesta(contrasena)
		return modelos.RespuestaSesion{}, ErrCredencialesInvalidas
	}
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}

	if err := s.verificarIntento(ctx, usuario, contrasena, cliente); err != nil {
		return modelos.RespuestaSesion{}, err
	}
	if err := s.almacen.RegistrarAccesoExitoso(ctx, usuario.ID); err != nil {
		return modelos.RespuestaSesion{}, err
	}
	return s.crearSesion(ctx, usuario, cliente)
}

func (s *ServicioAutenticacion) Renovar(ctx context.Context, tokenRenovacion string, cliente DatosCliente) (modelos.RespuestaSesion, error) {
	sesion, err := s.buscarSesionVigente(ctx, tokenRenovacion, cliente)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}

	usuario, err := s.buscarUsuarioDeSesion(ctx, sesion.UsuarioID)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}

	nueva, token, err := s.prepararSesion(usuario.ID, cliente)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}
	err = s.almacen.RotarSesion(ctx, sesion.ID, nueva)
	if errors.Is(err, modelos.ErrSesionYaRevocada) {
		return modelos.RespuestaSesion{}, ErrSesionInvalida
	}
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}

	return s.respuesta(usuario, token)
}

func (s *ServicioAutenticacion) CerrarSesion(ctx context.Context, tokenRenovacion string) error {
	if !esTokenPlausible(tokenRenovacion) {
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
	usuario, err := s.buscarUsuarioDeSesion(ctx, usuarioID)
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
		return modelos.RespuestaSesion{}, errContrasenaRepetida
	}

	usuario, err := s.buscarUsuarioDeSesion(ctx, usuarioID)
	if err != nil {
		return modelos.RespuestaSesion{}, err
	}
	if err := verificarContrasenaActual(usuario, actual); err != nil {
		return modelos.RespuestaSesion{}, err
	}
	if err := s.reemplazarContrasena(ctx, usuario.ID, nueva); err != nil {
		return modelos.RespuestaSesion{}, err
	}

	s.registro.Info("contraseña cambiada, sesiones anteriores cerradas", "usuario_id", usuario.ID)
	return s.crearSesion(ctx, usuario, cliente)
}

func (s *ServicioAutenticacion) EliminarCuenta(ctx context.Context, usuarioID int64, contrasena string) error {
	usuario, err := s.buscarUsuarioDeSesion(ctx, usuarioID)
	if err != nil {
		return err
	}
	if err := verificarContrasenaActual(usuario, contrasena); err != nil {
		return err
	}
	if err := s.verificarQueNoEsUnicoAdministrador(ctx, usuario); err != nil {
		return err
	}
	if err := s.almacen.Eliminar(ctx, usuario.ID); err != nil {
		return err
	}

	s.registro.Info("cuenta eliminada por su titular", "usuario_id", usuario.ID)
	return nil
}

func (s *ServicioAutenticacion) igualarTiempoDeRespuesta(contrasena string) {
	_, _ = seguridad.VerificarContrasena(contrasena, s.hashFicticio)
}

func (s *ServicioAutenticacion) verificarIntento(ctx context.Context, usuario modelos.Usuario, contrasena string, cliente DatosCliente) error {
	if estaBloqueado(usuario) {
		return ErrCuentaBloqueada
	}

	valida, err := seguridad.VerificarContrasena(contrasena, usuario.ContrasenaHash)
	if err != nil {
		return err
	}
	if valida {
		return nil
	}

	if err := s.almacen.RegistrarIntentoFallido(ctx, usuario.ID, maximoIntentosFallidos, duracionBloqueo); err != nil {
		return err
	}
	s.registro.Warn("intento de inicio de sesión fallido", "usuario_id", usuario.ID, "ip", cliente.IP)
	return ErrCredencialesInvalidas
}

func (s *ServicioAutenticacion) buscarSesionVigente(ctx context.Context, tokenRenovacion string, cliente DatosCliente) (modelos.Sesion, error) {
	if !esTokenPlausible(tokenRenovacion) {
		return modelos.Sesion{}, ErrSesionInvalida
	}

	sesion, err := s.almacen.BuscarSesionPorHash(ctx, seguridad.HashToken(tokenRenovacion))
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.Sesion{}, ErrSesionInvalida
	}
	if err != nil {
		return modelos.Sesion{}, err
	}

	if sesion.RevocadoEn != nil {
		return modelos.Sesion{}, s.rechazarSesionRevocada(ctx, sesion, cliente)
	}
	if time.Now().After(sesion.ExpiraEn) {
		return modelos.Sesion{}, ErrSesionInvalida
	}
	return sesion, nil
}

func (s *ServicioAutenticacion) rechazarSesionRevocada(ctx context.Context, sesion modelos.Sesion, cliente DatosCliente) error {
	if !fueRotada(sesion) {
		return ErrSesionInvalida
	}

	s.registro.Warn("reutilización de un token ya rotado, posible robo: se cierran todas las sesiones del usuario",
		"usuario_id", sesion.UsuarioID, "ip", cliente.IP)
	if err := s.almacen.RevocarSesionesUsuario(ctx, sesion.UsuarioID, modelos.MotivoReutilizacion); err != nil {
		return err
	}
	return ErrSesionInvalida
}

func (s *ServicioAutenticacion) buscarUsuarioDeSesion(ctx context.Context, usuarioID int64) (modelos.Usuario, error) {
	usuario, err := s.almacen.BuscarPorID(ctx, usuarioID)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.Usuario{}, ErrSesionInvalida
	}
	return usuario, err
}

func (s *ServicioAutenticacion) reemplazarContrasena(ctx context.Context, usuarioID int64, nueva string) error {
	hash, err := seguridad.GenerarHash(nueva)
	if err != nil {
		return err
	}
	if err := s.almacen.ActualizarContrasena(ctx, usuarioID, hash); err != nil {
		return err
	}
	return s.almacen.RevocarSesionesUsuario(ctx, usuarioID, modelos.MotivoCambioContrasena)
}

func (s *ServicioAutenticacion) verificarQueNoEsUnicoAdministrador(ctx context.Context, usuario modelos.Usuario) error {
	if usuario.Rol != modelos.RolAdministrador {
		return nil
	}

	total, err := s.almacen.ContarAdministradores(ctx)
	if err != nil {
		return err
	}
	if total <= 1 {
		return errUnicoAdministrador
	}
	return nil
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
		Agente:    truncarTexto(cliente.Agente, longitudMaximaAgente),
		IP:        truncarTexto(cliente.IP, longitudMaximaIP),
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

func verificarContrasenaActual(usuario modelos.Usuario, contrasena string) error {
	valida, err := seguridad.VerificarContrasena(contrasena, usuario.ContrasenaHash)
	if err != nil {
		return err
	}
	if !valida {
		return ErrContrasenaActual
	}
	return nil
}

func estaBloqueado(usuario modelos.Usuario) bool {
	return usuario.BloqueadoHasta != nil && usuario.BloqueadoHasta.After(time.Now())
}

func fueRotada(sesion modelos.Sesion) bool {
	return sesion.Motivo != nil && *sesion.Motivo == modelos.MotivoRotada
}
