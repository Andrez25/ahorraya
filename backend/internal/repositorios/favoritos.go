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

const codigoLlaveForaneaPG = "23503"

const sqlListarFavoritos = `
SELECT p.id, p.nombre, p.marca, p.ean, p.url, p.imagen_url, t.codigo, t.nombre,
       pr.precio, pr.precio_lista, pr.disponible, pr.fecha_captura,
       f.creado_en,
       mejor.producto_id, mejor.tienda_codigo, mejor.tienda_nombre, mejor.precio,
       COUNT(*) OVER ()
FROM favoritos f
JOIN productos p ON p.id = f.producto_id
JOIN tiendas t ON t.id = p.tienda_id` + sqlUltimoPrecio + `
LEFT JOIN LATERAL (
    SELECT p2.id AS producto_id, t2.codigo AS tienda_codigo, t2.nombre AS tienda_nombre, pr2.precio
    FROM productos p2
    JOIN tiendas t2 ON t2.id = p2.tienda_id
    JOIN LATERAL (
        SELECT precio FROM precios WHERE producto_id = p2.id ORDER BY fecha_captura DESC LIMIT 1
    ) pr2 ON TRUE
    WHERE p.ean IS NOT NULL
      AND p2.ean = p.ean
      AND p2.activo
      AND t2.activa
    ORDER BY pr2.precio ASC, p2.id
    LIMIT 1
) mejor ON TRUE
WHERE f.usuario_id = $1
ORDER BY f.creado_en DESC, p.id
LIMIT $2 OFFSET $3`

type RepositorioFavoritos struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioFavoritos(pool *pgxpool.Pool) *RepositorioFavoritos {
	return &RepositorioFavoritos{pool: pool}
}

func (r *RepositorioFavoritos) Listar(ctx context.Context, usuarioID int64, limite, desplazamiento int) ([]modelos.Favorito, int64, error) {
	filas, err := r.pool.Query(ctx, sqlListarFavoritos, usuarioID, limite, desplazamiento)
	if err != nil {
		return nil, 0, fmt.Errorf("listar favoritos: %w", err)
	}
	defer filas.Close()

	favoritos := make([]modelos.Favorito, 0, limite)
	var total int64
	for filas.Next() {
		favorito, totalFila, err := escanearFavorito(filas)
		if err != nil {
			return nil, 0, fmt.Errorf("leer favorito: %w", err)
		}
		total = totalFila
		favoritos = append(favoritos, favorito)
	}

	return favoritos, total, filas.Err()
}

type mejorOfertaNula struct {
	productoID   *int64
	tiendaCodigo *string
	tiendaNombre *string
	precio       *int64
}

func (m mejorOfertaNula) aModelo() *modelos.MejorOferta {
	if m.productoID == nil || m.tiendaCodigo == nil || m.tiendaNombre == nil || m.precio == nil {
		return nil
	}
	return &modelos.MejorOferta{
		ProductoID:   *m.productoID,
		TiendaCodigo: *m.tiendaCodigo,
		TiendaNombre: *m.tiendaNombre,
		Precio:       *m.precio,
	}
}

func escanearFavorito(filas pgx.Rows) (modelos.Favorito, int64, error) {
	var (
		favorito modelos.Favorito
		fecha    time.Time
		mejor    mejorOfertaNula
		total    int64
	)
	err := filas.Scan(
		&favorito.ID, &favorito.Nombre, &favorito.Marca, &favorito.EAN, &favorito.URL, &favorito.ImagenURL,
		&favorito.TiendaCodigo, &favorito.TiendaNombre,
		&favorito.Precio, &favorito.PrecioLista, &favorito.Disponible, &fecha,
		&favorito.AgregadoEn,
		&mejor.productoID, &mejor.tiendaCodigo, &mejor.tiendaNombre, &mejor.precio,
		&total,
	)
	favorito.Fecha = fecha.Format(time.DateOnly)
	favorito.MejorOferta = mejor.aModelo()
	return favorito, total, err
}

func (r *RepositorioFavoritos) Existe(ctx context.Context, usuarioID, productoID int64) (bool, error) {
	var existe bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM favoritos WHERE usuario_id = $1 AND producto_id = $2)`,
		usuarioID, productoID,
	).Scan(&existe)
	if err != nil {
		return false, fmt.Errorf("verificar favorito: %w", err)
	}
	return existe, nil
}

func (r *RepositorioFavoritos) Contar(ctx context.Context, usuarioID int64) (int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM favoritos WHERE usuario_id = $1`, usuarioID).Scan(&total); err != nil {
		return 0, fmt.Errorf("contar favoritos: %w", err)
	}
	return total, nil
}

func (r *RepositorioFavoritos) Agregar(ctx context.Context, usuarioID, productoID int64) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO favoritos (usuario_id, producto_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		usuarioID, productoID)

	var errPG *pgconn.PgError
	if errors.As(err, &errPG) && errPG.Code == codigoLlaveForaneaPG {
		return modelos.ErrRegistroNoEncontrado
	}
	if err != nil {
		return fmt.Errorf("agregar favorito: %w", err)
	}
	return nil
}

func (r *RepositorioFavoritos) Quitar(ctx context.Context, usuarioID, productoID int64) (bool, error) {
	resultado, err := r.pool.Exec(ctx,
		`DELETE FROM favoritos WHERE usuario_id = $1 AND producto_id = $2`, usuarioID, productoID)
	if err != nil {
		return false, fmt.Errorf("quitar favorito: %w", err)
	}
	return resultado.RowsAffected() > 0, nil
}
