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
	pausaMaximaMs               = 60000
	limiteBusquedaMaximo        = 2500
	longitudMinimaTermino       = 2
	longitudMaximaTermino       = 100
	solicitudesRecientes        = 10
	longitudMaximaCategoriaRaiz = 100
	longitudMaximaExcluidas     = 255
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
	cambios, err := validarCambiosTienda(cambios)
	if err != nil {
		return modelos.TiendaAdmin{}, err
	}

	tienda, err := s.almacen.ActualizarTienda(ctx, normalizarCodigo(codigo), cambios)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return modelos.TiendaAdmin{}, fmt.Errorf("%w: la tienda %q no existe", ErrNoEncontrado, codigo)
	}
	return tienda, err
}

func (s *ServicioAdmin) Ejecuciones(ctx context.Context, tienda string, pagina, tamano int) ([]modelos.Ejecucion, modelos.Paginacion, error) {
	pagina, tamano = normalizarPaginacion(pagina, tamano)
	ejecuciones, total, err := s.almacen.Ejecuciones(ctx, normalizarCodigo(tienda), tamano, (pagina-1)*tamano)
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

func validarCambiosTienda(cambios modelos.CambiosTienda) (modelos.CambiosTienda, error) {
	if !tieneCambios(cambios) {
		return cambios, fmt.Errorf("%w: no se envió ningún cambio", ErrParametroInvalido)
	}
	if cambios.PausaMs != nil && (*cambios.PausaMs < 0 || *cambios.PausaMs > pausaMaximaMs) {
		return cambios, fmt.Errorf("%w: pausa_ms debe estar entre 0 y %d", ErrParametroInvalido, pausaMaximaMs)
	}
	if cambios.LimiteBusqueda != nil && (*cambios.LimiteBusqueda < 0 || *cambios.LimiteBusqueda > limiteBusquedaMaximo) {
		return cambios, fmt.Errorf("%w: limite_busqueda debe estar entre 0 y %d", ErrParametroInvalido, limiteBusquedaMaximo)
	}

	categoriaRaiz, err := limpiarTextoOpcional(cambios.CategoriaRaiz, "/", longitudMaximaCategoriaRaiz, "categoria_raiz")
	if err != nil {
		return cambios, err
	}
	excluidas, err := limpiarTextoOpcional(cambios.Excluidas, "", longitudMaximaExcluidas, "categorias_excluidas")
	if err != nil {
		return cambios, err
	}

	cambios.CategoriaRaiz = categoriaRaiz
	cambios.Excluidas = excluidas
	return cambios, nil
}

func tieneCambios(cambios modelos.CambiosTienda) bool {
	return cambios.Activa != nil ||
		cambios.PausaMs != nil ||
		cambios.LimiteBusqueda != nil ||
		cambios.CategoriaRaiz != nil ||
		cambios.Excluidas != nil
}

func limpiarTextoOpcional(texto *string, bordes string, longitudMaxima int, campo string) (*string, error) {
	if texto == nil {
		return nil, nil
	}

	limpio := strings.Trim(strings.TrimSpace(*texto), bordes)
	if utf8.RuneCountInString(limpio) > longitudMaxima {
		return nil, fmt.Errorf("%w: %s es demasiado larga", ErrParametroInvalido, campo)
	}
	return &limpio, nil
}
