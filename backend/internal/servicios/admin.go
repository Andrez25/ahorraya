package servicios

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/Andrez25/ahorraya/internal/modelos"
)

const (
	pausaMaximaMs         = 60000
	limiteBusquedaMaximo  = 2500
	longitudMinimaTermino = 2
	longitudMaximaTermino = 100
	solicitudesRecientes  = 10
)

var ErrConflicto = errors.New("conflicto con el estado actual")

type AlmacenAdmin interface {
	Estadisticas(ctx context.Context) (modelos.Estadisticas, error)
	Tiendas(ctx context.Context) ([]modelos.TiendaAdmin, error)
	ActualizarTienda(ctx context.Context, codigo string, cambios modelos.CambiosTienda) (modelos.TiendaAdmin, error)
	Ejecuciones(ctx context.Context, tienda string, limite, desplazamiento int) ([]modelos.Ejecucion, int64, error)
	Terminos(ctx context.Context) ([]modelos.TerminoBusqueda, error)
	CrearTermino(ctx context.Context, texto string) (modelos.TerminoBusqueda, error)
	CambiarEstadoTermino(ctx context.Context, id int32, activo bool) (modelos.TerminoBusqueda, error)
	EliminarTermino(ctx context.Context, id int32) (bool, error)
	CrearSolicitudScraping(ctx context.Context, usuarioID int64) (int64, error)
	SolicitudesScraping(ctx context.Context, limite int) ([]modelos.SolicitudScraping, error)
	Usuarios(ctx context.Context, patron string, limite, desplazamiento int) ([]modelos.UsuarioAdmin, int64, error)
	CambiarRol(ctx context.Context, usuarioID int64, rol string) (modelos.UsuarioAdmin, error)
	Desbloquear(ctx context.Context, usuarioID int64) (modelos.UsuarioAdmin, error)
}

type ServicioAdmin struct {
	almacen AlmacenAdmin
}

func NuevoServicioAdmin(almacen AlmacenAdmin) *ServicioAdmin {
	return &ServicioAdmin{almacen: almacen}
}

func (s *ServicioAdmin) Estadisticas(ctx context.Context) (modelos.Estadisticas, error) {
	return s.almacen.Estadisticas(ctx)
}

func (s *ServicioAdmin) Tiendas(ctx context.Context) ([]modelos.TiendaAdmin, error) {
	return s.almacen.Tiendas(ctx)
}

func (s *ServicioAdmin) ActualizarTienda(ctx context.Context, codigo string, cambios modelos.CambiosTienda) (modelos.TiendaAdmin, error) {
	if cambios.Activa == nil && cambios.PausaMs == nil && cambios.LimiteBusqueda == nil && cambios.CategoriaRaiz == nil && cambios.Excluidas == nil {
		return modelos.TiendaAdmin{}, fmt.Errorf("%w: no se envió ningún cambio", ErrParametroInvalido)
	}
	if cambios.PausaMs != nil && (*cambios.PausaMs < 0 || *cambios.PausaMs > pausaMaximaMs) {
		return modelos.TiendaAdmin{}, fmt.Errorf("%w: pausa_ms debe estar entre 0 y %d", ErrParametroInvalido, pausaMaximaMs)
	}
	if cambios.LimiteBusqueda != nil && (*cambios.LimiteBusqueda < 0 || *cambios.LimiteBusqueda > limiteBusquedaMaximo) {
		return modelos.TiendaAdmin{}, fmt.Errorf("%w: limite_busqueda debe estar entre 0 y %d", ErrParametroInvalido, limiteBusquedaMaximo)
	}
	if cambios.CategoriaRaiz != nil {
		limpia := strings.Trim(strings.TrimSpace(*cambios.CategoriaRaiz), "/")
		if utf8.RuneCountInString(limpia) > 100 {
			return modelos.TiendaAdmin{}, fmt.Errorf("%w: categoria_raiz es demasiado larga", ErrParametroInvalido)
		}
		cambios.CategoriaRaiz = &limpia
	}
	if cambios.Excluidas != nil {
		limpia := strings.TrimSpace(*cambios.Excluidas)
		if utf8.RuneCountInString(limpia) > 255 {
			return modelos.TiendaAdmin{}, fmt.Errorf("%w: categorias_excluidas es demasiado larga", ErrParametroInvalido)
		}
		cambios.Excluidas = &limpia
	}

	tienda, err := s.almacen.ActualizarTienda(ctx, strings.ToLower(strings.TrimSpace(codigo)), cambios)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.TiendaAdmin{}, fmt.Errorf("%w: la tienda %q no existe", ErrNoEncontrado, codigo)
	}
	return tienda, err
}

func (s *ServicioAdmin) Ejecuciones(ctx context.Context, tienda string, pagina, tamano int) ([]modelos.Ejecucion, modelos.Paginacion, error) {
	pagina, tamano = normalizarPaginacion(pagina, tamano)
	ejecuciones, total, err := s.almacen.Ejecuciones(ctx, strings.ToLower(strings.TrimSpace(tienda)), tamano, (pagina-1)*tamano)
	if err != nil {
		return nil, modelos.Paginacion{}, err
	}
	return ejecuciones, nuevaPaginacion(pagina, tamano, total), nil
}

func (s *ServicioAdmin) Terminos(ctx context.Context) ([]modelos.TerminoBusqueda, error) {
	return s.almacen.Terminos(ctx)
}

func (s *ServicioAdmin) CrearTermino(ctx context.Context, texto string) (modelos.TerminoBusqueda, error) {
	texto, err := normalizarTermino(texto)
	if err != nil {
		return modelos.TerminoBusqueda{}, err
	}

	termino, err := s.almacen.CrearTermino(ctx, texto)
	if errors.Is(err, modelos.ErrDuplicado) {
		return modelos.TerminoBusqueda{}, fmt.Errorf("%w: el término %q ya existe", ErrConflicto, texto)
	}
	return termino, err
}

func (s *ServicioAdmin) CambiarEstadoTermino(ctx context.Context, id int32, activo bool) (modelos.TerminoBusqueda, error) {
	termino, err := s.almacen.CambiarEstadoTermino(ctx, id, activo)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.TerminoBusqueda{}, fmt.Errorf("%w: el término %d no existe", ErrNoEncontrado, id)
	}
	return termino, err
}

func (s *ServicioAdmin) EliminarTermino(ctx context.Context, id int32) error {
	eliminado, err := s.almacen.EliminarTermino(ctx, id)
	if err != nil {
		return err
	}
	if !eliminado {
		return fmt.Errorf("%w: el término %d no existe", ErrNoEncontrado, id)
	}
	return nil
}

func (s *ServicioAdmin) SolicitarScraping(ctx context.Context, usuarioID int64) (int64, error) {
	id, err := s.almacen.CrearSolicitudScraping(ctx, usuarioID)
	if errors.Is(err, modelos.ErrDuplicado) {
		return 0, fmt.Errorf("%w: ya hay una actualización de precios pendiente o en curso", ErrConflicto)
	}
	return id, err
}

func (s *ServicioAdmin) SolicitudesScraping(ctx context.Context) ([]modelos.SolicitudScraping, error) {
	return s.almacen.SolicitudesScraping(ctx, solicitudesRecientes)
}

func (s *ServicioAdmin) Usuarios(ctx context.Context, consulta string, pagina, tamano int) ([]modelos.UsuarioAdmin, modelos.Paginacion, error) {
	consulta = strings.TrimSpace(consulta)
	if utf8.RuneCountInString(consulta) > longitudMaximaBusqueda {
		return nil, modelos.Paginacion{}, fmt.Errorf("%w: la búsqueda es demasiado larga", ErrParametroInvalido)
	}

	patron := ""
	if consulta != "" {
		patron = "%" + reemplazoComodines.Replace(consulta) + "%"
	}

	pagina, tamano = normalizarPaginacion(pagina, tamano)
	usuarios, total, err := s.almacen.Usuarios(ctx, patron, tamano, (pagina-1)*tamano)
	if err != nil {
		return nil, modelos.Paginacion{}, err
	}
	return usuarios, nuevaPaginacion(pagina, tamano, total), nil
}

func (s *ServicioAdmin) CambiarRol(ctx context.Context, administradorID, usuarioID int64, rol string) (modelos.UsuarioAdmin, error) {
	if rol != modelos.RolUsuario && rol != modelos.RolAdministrador {
		return modelos.UsuarioAdmin{}, fmt.Errorf("%w: el rol debe ser %q o %q", ErrParametroInvalido, modelos.RolUsuario, modelos.RolAdministrador)
	}
	if administradorID == usuarioID && rol != modelos.RolAdministrador {
		return modelos.UsuarioAdmin{}, fmt.Errorf("%w: no puedes quitarte tu propio rol de administrador", ErrConflicto)
	}

	usuario, err := s.almacen.CambiarRol(ctx, usuarioID, rol)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.UsuarioAdmin{}, fmt.Errorf("%w: el usuario %d no existe", ErrNoEncontrado, usuarioID)
	}
	return usuario, err
}

func (s *ServicioAdmin) Desbloquear(ctx context.Context, usuarioID int64) (modelos.UsuarioAdmin, error) {
	usuario, err := s.almacen.Desbloquear(ctx, usuarioID)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.UsuarioAdmin{}, fmt.Errorf("%w: el usuario %d no existe", ErrNoEncontrado, usuarioID)
	}
	return usuario, err
}

func normalizarTermino(texto string) (string, error) {
	texto = strings.Join(strings.Fields(strings.ToLower(texto)), " ")
	longitud := utf8.RuneCountInString(texto)
	if longitud < longitudMinimaTermino || longitud > longitudMaximaTermino {
		return "", fmt.Errorf("%w: el término debe tener entre %d y %d caracteres",
			ErrParametroInvalido, longitudMinimaTermino, longitudMaximaTermino)
	}
	return texto, nil
}
