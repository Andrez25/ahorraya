package repositorios

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const sqlTiendasAdmin = `
SELECT t.id, t.codigo, t.nombre, t.url_base, t.activa, COALESCE(t.categoria_raiz, ''),
       COALESCE(t.categorias_excluidas, ''), COALESCE(t.plataforma, ''), t.pausa_ms, t.limite_busqueda,
       (SELECT COUNT(*) FROM productos p WHERE p.tienda_id = t.id AND p.activo),
       e.estado, e.productos_procesados, e.mensaje_error, e.iniciado_en, e.finalizado_en
FROM tiendas t
LEFT JOIN LATERAL (
    SELECT estado, productos_procesados, mensaje_error, iniciado_en, finalizado_en
    FROM ejecuciones_scraping
    WHERE tienda_id = t.id
    ORDER BY iniciado_en DESC
    LIMIT 1
) e ON TRUE`

type RepositorioAdmin struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioAdmin(pool *pgxpool.Pool) *RepositorioAdmin {
	return &RepositorioAdmin{pool: pool}
}

func (r *RepositorioAdmin) RolDe(ctx context.Context, usuarioID int64) (string, error) {
	var rol string
	err := r.pool.QueryRow(ctx, `SELECT rol FROM usuarios WHERE id = $1`, usuarioID).Scan(&rol)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", modelos.ErrRegistroNoEncontrado
	}
	if err != nil {
		return "", fmt.Errorf("consultar rol: %w", err)
	}
	return rol, nil
}

func (r *RepositorioAdmin) Estadisticas(ctx context.Context) (modelos.Estadisticas, error) {
	var estadisticas modelos.Estadisticas
	err := r.pool.QueryRow(ctx, `
SELECT (SELECT COUNT(*) FROM usuarios),
       (SELECT COUNT(*) FROM usuarios WHERE creado_en >= NOW() - INTERVAL '7 days'),
       (SELECT COUNT(*) FROM productos WHERE activo),
       (SELECT COUNT(*) FROM precios),
       (SELECT COUNT(*) FROM listas),
       (SELECT COUNT(*) FROM favoritos),
       (SELECT COUNT(*) FROM alertas_precio WHERE activa),
       (SELECT COUNT(*) FROM terminos_busqueda WHERE activo)`).Scan(
		&estadisticas.Usuarios, &estadisticas.UsuariosNuevos7d, &estadisticas.ProductosActivos,
		&estadisticas.PreciosGuardados, &estadisticas.Listas, &estadisticas.Favoritos,
		&estadisticas.AlertasActivas, &estadisticas.TerminosActivos,
	)
	if err != nil {
		return estadisticas, fmt.Errorf("consultar estadísticas: %w", err)
	}

	estadisticas.Tiendas, err = r.Tiendas(ctx)
	return estadisticas, err
}

func (r *RepositorioAdmin) Tiendas(ctx context.Context) ([]modelos.TiendaAdmin, error) {
	filas, err := r.pool.Query(ctx, sqlTiendasAdmin+` ORDER BY t.nombre`)
	if err != nil {
		return nil, fmt.Errorf("consultar tiendas: %w", err)
	}
	defer filas.Close()

	tiendas := make([]modelos.TiendaAdmin, 0)
	for filas.Next() {
		tienda, err := escanearTiendaAdmin(filas)
		if err != nil {
			return nil, err
		}
		tiendas = append(tiendas, tienda)
	}
	return tiendas, filas.Err()
}

func (r *RepositorioAdmin) ActualizarTienda(ctx context.Context, codigo string, cambios modelos.CambiosTienda) (modelos.TiendaAdmin, error) {
	cambiarCategoria := cambios.CategoriaRaiz != nil
	categoria := ""
	if cambiarCategoria {
		categoria = *cambios.CategoriaRaiz
	}
	cambiarExcluidas := cambios.Excluidas != nil
	excluidas := ""
	if cambiarExcluidas {
		excluidas = *cambios.Excluidas
	}

	resultado, err := r.pool.Exec(ctx, `
UPDATE tiendas SET
    activa          = COALESCE($2, activa),
    pausa_ms        = COALESCE($3, pausa_ms),
    limite_busqueda = COALESCE($4, limite_busqueda),
    categoria_raiz  = CASE WHEN $5::boolean THEN NULLIF($6::text, '') ELSE categoria_raiz END,
    categorias_excluidas = CASE WHEN $7::boolean THEN NULLIF($8::text, '') ELSE categorias_excluidas END
WHERE codigo = $1`, codigo, cambios.Activa, cambios.PausaMs, cambios.LimiteBusqueda,
		cambiarCategoria, categoria, cambiarExcluidas, excluidas)
	if err != nil {
		return modelos.TiendaAdmin{}, fmt.Errorf("actualizar tienda: %w", err)
	}
	if resultado.RowsAffected() == 0 {
		return modelos.TiendaAdmin{}, modelos.ErrRegistroNoEncontrado
	}

	return escanearTiendaAdmin(r.pool.QueryRow(ctx, sqlTiendasAdmin+` WHERE t.codigo = $1`, codigo))
}

func (r *RepositorioAdmin) Ejecuciones(ctx context.Context, tienda string, limite, desplazamiento int) ([]modelos.Ejecucion, int64, error) {
	filas, err := r.pool.Query(ctx, `
SELECT e.id, t.codigo, t.nombre, e.estado, e.productos_procesados, e.mensaje_error, e.iniciado_en, e.finalizado_en,
       COUNT(*) OVER ()
FROM ejecuciones_scraping e
JOIN tiendas t ON t.id = e.tienda_id
WHERE ($1::text = '' OR t.codigo = $1::text)
ORDER BY e.iniciado_en DESC, e.id DESC
LIMIT $2 OFFSET $3`, tienda, limite, desplazamiento)
	if err != nil {
		return nil, 0, fmt.Errorf("consultar ejecuciones: %w", err)
	}
	defer filas.Close()

	ejecuciones := make([]modelos.Ejecucion, 0, limite)
	var total int64
	for filas.Next() {
		var ejecucion modelos.Ejecucion
		if err := filas.Scan(
			&ejecucion.ID, &ejecucion.TiendaCodigo, &ejecucion.TiendaNombre, &ejecucion.Estado,
			&ejecucion.ProductosProcesados, &ejecucion.MensajeError, &ejecucion.IniciadoEn, &ejecucion.FinalizadoEn,
			&total,
		); err != nil {
			return nil, 0, fmt.Errorf("leer ejecución: %w", err)
		}
		if ejecucion.FinalizadoEn != nil {
			segundos := int64(ejecucion.FinalizadoEn.Sub(ejecucion.IniciadoEn).Seconds())
			ejecucion.DuracionSegundos = &segundos
		}
		ejecuciones = append(ejecuciones, ejecucion)
	}
	return ejecuciones, total, filas.Err()
}

func (r *RepositorioAdmin) Terminos(ctx context.Context) ([]modelos.TerminoBusqueda, error) {
	filas, err := r.pool.Query(ctx, `SELECT id, termino, activo, creado_en FROM terminos_busqueda ORDER BY termino`)
	if err != nil {
		return nil, fmt.Errorf("consultar términos: %w", err)
	}
	defer filas.Close()

	terminos := make([]modelos.TerminoBusqueda, 0)
	for filas.Next() {
		var termino modelos.TerminoBusqueda
		if err := filas.Scan(&termino.ID, &termino.Termino, &termino.Activo, &termino.CreadoEn); err != nil {
			return nil, fmt.Errorf("leer término: %w", err)
		}
		terminos = append(terminos, termino)
	}
	return terminos, filas.Err()
}

func (r *RepositorioAdmin) CrearTermino(ctx context.Context, texto string) (modelos.TerminoBusqueda, error) {
	var termino modelos.TerminoBusqueda
	err := r.pool.QueryRow(ctx,
		`INSERT INTO terminos_busqueda (termino) VALUES ($1) RETURNING id, termino, activo, creado_en`, texto,
	).Scan(&termino.ID, &termino.Termino, &termino.Activo, &termino.CreadoEn)

	var errPG *pgconn.PgError
	if errors.As(err, &errPG) && errPG.Code == codigoDuplicadoPG {
		return termino, modelos.ErrDuplicado
	}
	if err != nil {
		return termino, fmt.Errorf("crear término: %w", err)
	}
	return termino, nil
}

func (r *RepositorioAdmin) CambiarEstadoTermino(ctx context.Context, id int32, activo bool) (modelos.TerminoBusqueda, error) {
	var termino modelos.TerminoBusqueda
	err := r.pool.QueryRow(ctx,
		`UPDATE terminos_busqueda SET activo = $2 WHERE id = $1 RETURNING id, termino, activo, creado_en`, id, activo,
	).Scan(&termino.ID, &termino.Termino, &termino.Activo, &termino.CreadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return termino, modelos.ErrRegistroNoEncontrado
	}
	if err != nil {
		return termino, fmt.Errorf("cambiar estado del término: %w", err)
	}
	return termino, nil
}

func (r *RepositorioAdmin) EliminarTermino(ctx context.Context, id int32) (bool, error) {
	resultado, err := r.pool.Exec(ctx, `DELETE FROM terminos_busqueda WHERE id = $1`, id)
	if err != nil {
		return false, fmt.Errorf("eliminar término: %w", err)
	}
	return resultado.RowsAffected() > 0, nil
}

func (r *RepositorioAdmin) CrearSolicitudScraping(ctx context.Context, usuarioID int64) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		`INSERT INTO solicitudes_scraping (solicitado_por) VALUES ($1) RETURNING id`, usuarioID,
	).Scan(&id)

	var errPG *pgconn.PgError
	if errors.As(err, &errPG) && errPG.Code == codigoDuplicadoPG {
		return 0, modelos.ErrDuplicado
	}
	if err != nil {
		return 0, fmt.Errorf("crear solicitud de scraping: %w", err)
	}
	return id, nil
}

func (r *RepositorioAdmin) SolicitudesScraping(ctx context.Context, limite int) ([]modelos.SolicitudScraping, error) {
	filas, err := r.pool.Query(ctx, `
SELECT s.id, u.nombre, s.estado, s.mensaje, s.creado_en, s.iniciado_en, s.finalizado_en
FROM solicitudes_scraping s
LEFT JOIN usuarios u ON u.id = s.solicitado_por
ORDER BY s.creado_en DESC, s.id DESC
LIMIT $1`, limite)
	if err != nil {
		return nil, fmt.Errorf("consultar solicitudes de scraping: %w", err)
	}
	defer filas.Close()

	solicitudes := make([]modelos.SolicitudScraping, 0, limite)
	for filas.Next() {
		var solicitud modelos.SolicitudScraping
		if err := filas.Scan(
			&solicitud.ID, &solicitud.SolicitadoPor, &solicitud.Estado, &solicitud.Mensaje,
			&solicitud.CreadoEn, &solicitud.IniciadoEn, &solicitud.FinalizadoEn,
		); err != nil {
			return nil, fmt.Errorf("leer solicitud: %w", err)
		}
		solicitudes = append(solicitudes, solicitud)
	}
	return solicitudes, filas.Err()
}

func (r *RepositorioAdmin) TomarSolicitudPendiente(ctx context.Context) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx, `
UPDATE solicitudes_scraping SET estado = 'en_curso', iniciado_en = NOW()
WHERE id = (
    SELECT id FROM solicitudes_scraping
    WHERE estado = 'pendiente'
    ORDER BY id
    LIMIT 1
    FOR UPDATE SKIP LOCKED
)
RETURNING id`).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, modelos.ErrRegistroNoEncontrado
	}
	if err != nil {
		return 0, fmt.Errorf("tomar solicitud de scraping: %w", err)
	}
	return id, nil
}

func (r *RepositorioAdmin) FinalizarSolicitudScraping(ctx context.Context, id int64, errEjecucion error) error {
	estado := "completada"
	var mensaje *string
	if errEjecucion != nil {
		estado = "fallida"
		texto := truncar(errEjecucion.Error(), 2000)
		mensaje = &texto
	}

	_, err := r.pool.Exec(ctx,
		`UPDATE solicitudes_scraping SET estado = $2, mensaje = $3, finalizado_en = NOW() WHERE id = $1`,
		id, estado, mensaje)
	if err != nil {
		return fmt.Errorf("finalizar solicitud de scraping: %w", err)
	}
	return nil
}

func (r *RepositorioAdmin) CerrarSolicitudesInterrumpidas(ctx context.Context) (int64, error) {
	resultado, err := r.pool.Exec(ctx, `
UPDATE solicitudes_scraping
SET estado = 'fallida', mensaje = 'interrumpida por un reinicio del scraper', finalizado_en = NOW()
WHERE estado = 'en_curso'`)
	if err != nil {
		return 0, fmt.Errorf("cerrar solicitudes interrumpidas: %w", err)
	}
	return resultado.RowsAffected(), nil
}

func (r *RepositorioAdmin) Usuarios(ctx context.Context, patron string, limite, desplazamiento int) ([]modelos.UsuarioAdmin, int64, error) {
	filas, err := r.pool.Query(ctx, `
SELECT id, nombre, correo, rol, creado_en, ultimo_acceso, bloqueado_hasta, COUNT(*) OVER ()
FROM usuarios
WHERE ($1::text = '' OR nombre ILIKE $1::text OR correo ILIKE $1::text)
ORDER BY creado_en DESC, id DESC
LIMIT $2 OFFSET $3`, patron, limite, desplazamiento)
	if err != nil {
		return nil, 0, fmt.Errorf("consultar usuarios: %w", err)
	}
	defer filas.Close()

	usuarios := make([]modelos.UsuarioAdmin, 0, limite)
	var total int64
	for filas.Next() {
		var usuario modelos.UsuarioAdmin
		if err := filas.Scan(
			&usuario.ID, &usuario.Nombre, &usuario.Correo, &usuario.Rol,
			&usuario.CreadoEn, &usuario.UltimoAcceso, &usuario.BloqueadoHasta, &total,
		); err != nil {
			return nil, 0, fmt.Errorf("leer usuario: %w", err)
		}
		usuarios = append(usuarios, usuario)
	}
	return usuarios, total, filas.Err()
}

func (r *RepositorioAdmin) CambiarRol(ctx context.Context, usuarioID int64, rol string) (modelos.UsuarioAdmin, error) {
	return escanearUsuarioAdmin(r.pool.QueryRow(ctx, `
UPDATE usuarios SET rol = $2, actualizado_en = NOW() WHERE id = $1
RETURNING id, nombre, correo, rol, creado_en, ultimo_acceso, bloqueado_hasta`, usuarioID, rol))
}

func (r *RepositorioAdmin) CambiarRolPorCorreo(ctx context.Context, correo, rol string) (modelos.UsuarioAdmin, error) {
	return escanearUsuarioAdmin(r.pool.QueryRow(ctx, `
UPDATE usuarios SET rol = $2, actualizado_en = NOW() WHERE LOWER(correo) = LOWER($1)
RETURNING id, nombre, correo, rol, creado_en, ultimo_acceso, bloqueado_hasta`, correo, rol))
}

func (r *RepositorioAdmin) Desbloquear(ctx context.Context, usuarioID int64) (modelos.UsuarioAdmin, error) {
	return escanearUsuarioAdmin(r.pool.QueryRow(ctx, `
UPDATE usuarios SET intentos_fallidos = 0, bloqueado_hasta = NULL, actualizado_en = NOW() WHERE id = $1
RETURNING id, nombre, correo, rol, creado_en, ultimo_acceso, bloqueado_hasta`, usuarioID))
}

type ProductoNombre struct {
	ID     int64
	Nombre string
}

func (r *RepositorioAdmin) NombresProductos(ctx context.Context) ([]ProductoNombre, error) {
	filas, err := r.pool.Query(ctx, `SELECT id, nombre FROM productos ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("consultar productos: %w", err)
	}
	return pgx.CollectRows(filas, pgx.RowToStructByPos[ProductoNombre])
}

func (r *RepositorioAdmin) GuardarMedidas(ctx context.Context, ids []int64, cantidades []float64, unidades []string) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
UPDATE productos p
SET cantidad = v.cantidad, unidad_medida = v.unidad
FROM (SELECT UNNEST($1::bigint[]) AS id, UNNEST($2::float8[]) AS cantidad, UNNEST($3::text[]) AS unidad) v
WHERE p.id = v.id`, ids, cantidades, unidades)
	if err != nil {
		return fmt.Errorf("guardar medidas: %w", err)
	}
	return nil
}

func escanearTiendaAdmin(fila pgx.Row) (modelos.TiendaAdmin, error) {
	var (
		tienda       modelos.TiendaAdmin
		estado       *string
		procesados   *int64
		mensajeError *string
		iniciadoEn   *time.Time
		finalizadoEn *time.Time
	)

	err := fila.Scan(
		&tienda.ID, &tienda.Codigo, &tienda.Nombre, &tienda.URLBase, &tienda.Activa, &tienda.CategoriaRaiz,
		&tienda.Excluidas, &tienda.Plataforma, &tienda.PausaMs, &tienda.LimiteBusqueda, &tienda.Productos,
		&estado, &procesados, &mensajeError, &iniciadoEn, &finalizadoEn,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return tienda, modelos.ErrRegistroNoEncontrado
	}
	if err != nil {
		return tienda, fmt.Errorf("leer tienda: %w", err)
	}

	if estado != nil && procesados != nil && iniciadoEn != nil {
		tienda.UltimaEjecucion = &modelos.EjecucionResumen{
			Estado:              *estado,
			ProductosProcesados: *procesados,
			MensajeError:        mensajeError,
			IniciadoEn:          *iniciadoEn,
			FinalizadoEn:        finalizadoEn,
		}
	}
	return tienda, nil
}

func escanearUsuarioAdmin(fila pgx.Row) (modelos.UsuarioAdmin, error) {
	var usuario modelos.UsuarioAdmin
	err := fila.Scan(&usuario.ID, &usuario.Nombre, &usuario.Correo, &usuario.Rol,
		&usuario.CreadoEn, &usuario.UltimoAcceso, &usuario.BloqueadoHasta)
	if errors.Is(err, pgx.ErrNoRows) {
		return usuario, modelos.ErrRegistroNoEncontrado
	}
	if err != nil {
		return usuario, fmt.Errorf("leer usuario: %w", err)
	}
	return usuario, nil
}
