package servicios

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"strings"
	"time"

	"github.com/Andrez25/ahorraya/internal/correo"
	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/seguridad"
)

const (
	vigenciaEnlaceRecuperacion = 30 * time.Minute
	esperaEntreSolicitudes     = 2 * time.Minute
	tiempoEnvioSegundoPlano    = 45 * time.Second
	rutaRestablecerContrasena  = "/restablecer-contrasena"
)

var ErrEnlaceRecuperacion = fmt.Errorf("%w: el enlace de recuperación no es válido o ya venció, solicita uno nuevo", ErrParametroInvalido)

type AlmacenRecuperacion interface {
	BuscarPorCorreo(ctx context.Context, correo string) (modelos.Usuario, error)
	UltimaSolicitudRecuperacion(ctx context.Context, usuarioID int64) (*time.Time, error)
	CrearTokenRecuperacion(ctx context.Context, usuarioID int64, tokenHash string, expiraEn time.Time) error
	RestablecerContrasena(ctx context.Context, tokenHash, contrasenaHash string) (int64, error)
}

type ServicioRecuperacion struct {
	almacen     AlmacenRecuperacion
	enviador    correo.Enviador
	urlFrontend string
	registro    *slog.Logger
}

func NuevoServicioRecuperacion(almacen AlmacenRecuperacion, enviador correo.Enviador, urlFrontend string, registro *slog.Logger) *ServicioRecuperacion {
	return &ServicioRecuperacion{
		almacen:     almacen,
		enviador:    enviador,
		urlFrontend: strings.TrimRight(urlFrontend, "/"),
		registro:    registro,
	}
}

func (s *ServicioRecuperacion) Solicitar(ctx context.Context, direccion string) error {
	direccion, err := validarCorreo(direccion)
	if err != nil {
		return nil
	}

	usuario, err := s.almacen.BuscarPorCorreo(ctx, direccion)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return nil
	}
	if err != nil {
		return err
	}

	esMuySeguida, err := s.esSolicitudMuySeguida(ctx, usuario.ID)
	if err != nil {
		return err
	}
	if esMuySeguida {
		s.registro.Info("solicitud de recuperación ignorada por ser muy seguida", "usuario_id", usuario.ID)
		return nil
	}

	token, err := s.crearTokenRecuperacion(ctx, usuario.ID)
	if err != nil {
		return err
	}

	mensaje, err := correo.RecuperacionContrasena(usuario.Nombre, s.enlaceRecuperacion(token), int(vigenciaEnlaceRecuperacion.Minutes()))
	if err != nil {
		return err
	}
	mensaje.Para = usuario.Correo

	go s.enviarEnSegundoPlano(usuario.ID, mensaje)
	return nil
}

func (s *ServicioRecuperacion) esSolicitudMuySeguida(ctx context.Context, usuarioID int64) (bool, error) {
	ultima, err := s.almacen.UltimaSolicitudRecuperacion(ctx, usuarioID)
	if err != nil {
		return false, err
	}
	return ultima != nil && time.Since(*ultima) < esperaEntreSolicitudes, nil
}

func (s *ServicioRecuperacion) crearTokenRecuperacion(ctx context.Context, usuarioID int64) (string, error) {
	token, err := seguridad.GenerarTokenAleatorio()
	if err != nil {
		return "", err
	}
	expiraEn := time.Now().Add(vigenciaEnlaceRecuperacion)
	if err := s.almacen.CrearTokenRecuperacion(ctx, usuarioID, seguridad.HashToken(token), expiraEn); err != nil {
		return "", err
	}
	return token, nil
}

func (s *ServicioRecuperacion) enlaceRecuperacion(token string) string {
	return s.urlFrontend + rutaRestablecerContrasena + "?token=" + url.QueryEscape(token)
}

func (s *ServicioRecuperacion) Restablecer(ctx context.Context, token, contrasenaNueva string) error {
	if !esTokenPlausible(token) {
		return ErrEnlaceRecuperacion
	}
	if err := validarContrasena(contrasenaNueva); err != nil {
		return err
	}

	hash, err := seguridad.GenerarHash(contrasenaNueva)
	if err != nil {
		return err
	}

	usuarioID, err := s.almacen.RestablecerContrasena(ctx, seguridad.HashToken(token), hash)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return ErrEnlaceRecuperacion
	}
	if err != nil {
		return err
	}

	s.registro.Info("contraseña restablecida con enlace de recuperación", "usuario_id", usuarioID)
	return nil
}

func (s *ServicioRecuperacion) enviarEnSegundoPlano(usuarioID int64, mensaje correo.Mensaje) {
	ctx, cancelar := context.WithTimeout(context.Background(), tiempoEnvioSegundoPlano)
	defer cancelar()

	if err := s.enviador.Enviar(ctx, mensaje); err != nil {
		s.registro.Error("no se pudo enviar el correo de recuperación", "usuario_id", usuarioID, "error", err)
		return
	}
	s.registro.Info("correo de recuperación enviado", "usuario_id", usuarioID)
}
