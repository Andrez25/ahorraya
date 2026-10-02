package repositorios

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const sqlPrecioActual = `
    JOIN LATERAL (
        SELECT precio, disponible FROM precios WHERE producto_id = p.id ORDER BY fecha_captura DESC LIMIT 1
    ) actual ON TRUE`

type RepositorioAlertas struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioAlertas(pool *pgxpool.Pool) *RepositorioAlertas {
	return &RepositorioAlertas{pool: pool}
}

func (r *RepositorioAlertas) Listar(ctx context.Context, usuarioID int64) ([]modelos.Alerta, error) {
	filas, err := r.pool.Query(ctx, `
SELECT p.id, p.nombre, p.marca, p.ean, p.url, p.imagen_url, t.codigo, t.nombre,
       pr.precio, pr.precio_lista, pr.disponible, pr.fecha_captura,
       a.precio_objetivo, a.precio_referencia, a.ultima_notificacion, a.creado_en
FROM alertas_precio a
JOIN productos p ON p.id = a.producto_id
JOIN tiendas t ON t.id = p.tienda_id`+sqlUltimoPrecio+`
WHERE a.usuario_id = $1 AND a.activa
ORDER BY a.creado_en DESC, p.id`, usuarioID)
	if err != nil {
		return nil, fmt.Errorf("listar alertas: %w", err)
	}
	defer filas.Close()

	alertas := make([]modelos.Alerta, 0)
	for filas.Next() {
		var alerta modelos.Alerta
		var fecha time.Time
		if err := filas.Scan(
			&alerta.ID, &alerta.Nombre, &alerta.Marca, &alerta.EAN, &alerta.URL, &alerta.ImagenURL,
			&alerta.TiendaCodigo, &alerta.TiendaNombre,
			&alerta.Precio, &alerta.PrecioLista, &alerta.Disponible, &fecha,
			&alerta.PrecioObjetivo, &alerta.PrecioReferencia, &alerta.UltimaNotificacion, &alerta.CreadoEn,
		); err != nil {
			return nil, fmt.Errorf("leer alerta: %w", err)
		}
		alerta.Fecha = fecha.Format(time.DateOnly)
		alertas = append(alertas, alerta)
	}
	return alertas, filas.Err()
}

func (r *RepositorioAlertas) Contar(ctx context.Context, usuarioID int64) (int, error) {
	var total int
	if err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM alertas_precio WHERE usuario_id = $1 AND activa`, usuarioID,
	).Scan(&total); err != nil {
		return 0, fmt.Errorf("contar alertas: %w", err)
	}
	return total, nil
}

func (r *RepositorioAlertas) PrecioActual(ctx context.Context, productoID int64) (int64, error) {
	var precio int64
	err := r.pool.QueryRow(ctx, `
SELECT actual.precio FROM productos p`+sqlPrecioActual+`
WHERE p.id = $1 AND p.activo`, productoID).Scan(&precio)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, modelos.ErrRegistroNoEncontrado
	}
	if err != nil {
		return 0, fmt.Errorf("consultar precio actual: %w", err)
	}
	return precio, nil
}

func (r *RepositorioAlertas) Guardar(ctx context.Context, usuarioID, productoID int64, precioObjetivo *int64, precioReferencia int64) (bool, error) {
	var creada bool
	err := r.pool.QueryRow(ctx, `
INSERT INTO alertas_precio (usuario_id, producto_id, precio_objetivo, precio_referencia)
VALUES ($1, $2, $3, $4)
ON CONFLICT (usuario_id, producto_id) DO UPDATE SET
    precio_objetivo   = EXCLUDED.precio_objetivo,
    precio_referencia = EXCLUDED.precio_referencia,
    activa            = TRUE
RETURNING (xmax = 0)`, usuarioID, productoID, precioObjetivo, precioReferencia).Scan(&creada)
	if err != nil {
		return false, fmt.Errorf("guardar alerta: %w", err)
	}
	return creada, nil
}

func (r *RepositorioAlertas) Quitar(ctx context.Context, usuarioID, productoID int64) (bool, error) {
	resultado, err := r.pool.Exec(ctx,
		`DELETE FROM alertas_precio WHERE usuario_id = $1 AND producto_id = $2`, usuarioID, productoID)
	if err != nil {
		return false, fmt.Errorf("quitar alerta: %w", err)
	}
	return resultado.RowsAffected() > 0, nil
}

func (r *RepositorioAlertas) Disparadas(ctx context.Context) ([]modelos.AlertaDisparada, error) {
	filas, err := r.pool.Query(ctx, `
SELECT a.id, u.id, u.correo, u.nombre, p.nombre, t.nombre, p.url, a.precio_referencia, actual.precio
FROM alertas_precio a
JOIN usuarios u ON u.id = a.usuario_id
JOIN productos p ON p.id = a.producto_id
JOIN tiendas t ON t.id = p.tienda_id`+sqlPrecioActual+`
WHERE a.activa
  AND p.activo
  AND actual.disponible
  AND actual.precio < a.precio_referencia
  AND (a.precio_objetivo IS NULL OR actual.precio <= a.precio_objetivo)
ORDER BY u.id, p.nombre`)
	if err != nil {
		return nil, fmt.Errorf("buscar alertas disparadas: %w", err)
	}
	defer filas.Close()

	disparadas := make([]modelos.AlertaDisparada, 0)
	for filas.Next() {
		var alerta modelos.AlertaDisparada
		if err := filas.Scan(
			&alerta.AlertaID, &alerta.UsuarioID, &alerta.Correo, &alerta.NombreUsuario,
			&alerta.ProductoNombre, &alerta.TiendaNombre, &alerta.URL,
			&alerta.PrecioReferencia, &alerta.PrecioActual,
		); err != nil {
			return nil, fmt.Errorf("leer alerta disparada: %w", err)
		}
		disparadas = append(disparadas, alerta)
	}
	return disparadas, filas.Err()
}

func (r *RepositorioAlertas) MarcarNotificadas(ctx context.Context, ids, precios []int64) error {
	if len(ids) == 0 {
		return nil
	}
	_, err := r.pool.Exec(ctx, `
UPDATE alertas_precio a
SET precio_referencia = v.precio, ultima_notificacion = NOW()
FROM (SELECT UNNEST($1::bigint[]) AS id, UNNEST($2::bigint[]) AS precio) v
WHERE a.id = v.id`, ids, precios)
	if err != nil {
		return fmt.Errorf("marcar alertas notificadas: %w", err)
	}
	return nil
}

func (r *RepositorioAlertas) ActualizarReferenciasAlza(ctx context.Context) (int64, error) {
	resultado, err := r.pool.Exec(ctx, `
UPDATE alertas_precio a
SET precio_referencia = actual.precio
FROM productos p`+sqlPrecioActual+`
WHERE p.id = a.producto_id
  AND a.activa
  AND actual.precio > a.precio_referencia`)
	if err != nil {
		return 0, fmt.Errorf("actualizar referencias de alertas: %w", err)
	}
	return resultado.RowsAffected(), nil
}
