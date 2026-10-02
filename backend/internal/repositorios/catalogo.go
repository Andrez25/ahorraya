package repositorios

import (
	"context"
	"fmt"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/jackc/pgx/v5/pgxpool"
)

const sqlUltimoPrecio = `
    JOIN LATERAL (
        SELECT precio, precio_lista, disponible, fecha_captura
        FROM precios
        WHERE producto_id = p.id
        ORDER BY fecha_captura DESC
        LIMIT 1
    ) pr ON TRUE`

const sqlComparar = `
WITH ultimos AS (
    SELECT p.id, p.ean, p.nombre, p.url, p.imagen_url, p.cantidad, p.unidad_medida,
           t.codigo AS tienda_codigo, t.nombre AS tienda_nombre,
           pr.precio, pr.precio_lista, pr.disponible, pr.fecha_captura
    FROM productos p
    JOIN tiendas t ON t.id = p.tienda_id` + sqlUltimoPrecio + `
    WHERE p.activo
      AND t.activa
      AND p.ean IS NOT NULL
      AND unaccent(p.nombre) ILIKE ALL ($1::text[])
)
SELECT ean,
       MIN(nombre),
       MIN(imagen_url),
       MIN(precio),
       MAX(precio),
       COUNT(DISTINCT tienda_codigo),
       json_agg(json_build_object(
           'producto_id', id,
           'tienda_codigo', tienda_codigo,
           'tienda_nombre', tienda_nombre,
           'nombre', nombre,
           'precio', precio,
           'precio_lista', precio_lista,
           'disponible', disponible,
           'url', url,
           'fecha', fecha_captura,
           'cantidad', cantidad,
           'unidad_medida', unidad_medida,
           'precio_por_unidad', CASE WHEN cantidad > 0 THEN ROUND(precio / cantidad)::bigint END
       ) ORDER BY precio),
       COUNT(*) OVER ()
FROM ultimos
GROUP BY ean
HAVING COUNT(DISTINCT tienda_codigo) >= $2
ORDER BY MAX(precio) - MIN(precio) DESC, ean
LIMIT $3 OFFSET $4`

var ordenesBusqueda = map[string]string{
	"precio_asc":    "pr.precio ASC, p.id",
	"precio_desc":   "pr.precio DESC, p.id",
	"nombre":        "p.nombre ASC, p.id",
	"precio_unidad": "(pr.precio / NULLIF(p.cantidad, 0)) ASC NULLS LAST, p.id",
}

type RepositorioCatalogo struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioCatalogo(pool *pgxpool.Pool) *RepositorioCatalogo {
	return &RepositorioCatalogo{pool: pool}
}

func (r *RepositorioCatalogo) BuscarProductos(ctx context.Context, filtro modelos.FiltroBusqueda) ([]modelos.ProductoPrecio, int64, error) {
	orden, existe := ordenesBusqueda[filtro.Orden]
	if !existe {
		orden = ordenesBusqueda["precio_asc"]
	}

	consulta := `
SELECT p.id, p.nombre, p.marca, p.ean, p.url, p.imagen_url, t.codigo, t.nombre,
       pr.precio, pr.precio_lista, pr.disponible, pr.fecha_captura,
       p.cantidad, p.unidad_medida,
       CASE WHEN p.cantidad > 0 THEN ROUND(pr.precio / p.cantidad)::bigint END,
       COUNT(*) OVER ()
FROM productos p
JOIN tiendas t ON t.id = p.tienda_id` + sqlUltimoPrecio + `
WHERE p.activo
  AND t.activa
  AND unaccent(p.nombre) ILIKE ALL ($1::text[])
  AND ($2::text = '' OR t.codigo = $2::text)
  AND ($5::text = '' OR p.unidad_medida = $5::text)
ORDER BY ` + orden + `
LIMIT $3 OFFSET $4`

	filas, err := r.pool.Query(ctx, consulta, filtro.Patrones, filtro.Tienda, filtro.Limite, filtro.Desplazamiento, filtro.Unidad)
	if err != nil {
		return nil, 0, fmt.Errorf("buscar productos: %w", err)
	}
	defer filas.Close()

	productos := make([]modelos.ProductoPrecio, 0, filtro.Limite)
	var total int64
	for filas.Next() {
		var producto modelos.ProductoPrecio
		var fecha time.Time
		if err := filas.Scan(
			&producto.ID, &producto.Nombre, &producto.Marca, &producto.EAN, &producto.URL, &producto.ImagenURL,
			&producto.TiendaCodigo, &producto.TiendaNombre,
			&producto.Precio, &producto.PrecioLista, &producto.Disponible, &fecha,
			&producto.Cantidad, &producto.UnidadMedida, &producto.PrecioPorUnidad, &total,
		); err != nil {
			return nil, 0, fmt.Errorf("leer producto: %w", err)
		}
		producto.Fecha = fecha.Format(time.DateOnly)
		productos = append(productos, producto)
	}

	return productos, total, filas.Err()
}

func (r *RepositorioCatalogo) CompararProductos(ctx context.Context, filtro modelos.FiltroComparacion) ([]modelos.GrupoComparacion, int64, error) {
	filas, err := r.pool.Query(ctx, sqlComparar, filtro.Patrones, filtro.MinimoTiendas, filtro.Limite, filtro.Desplazamiento)
	if err != nil {
		return nil, 0, fmt.Errorf("comparar productos: %w", err)
	}
	defer filas.Close()

	grupos := make([]modelos.GrupoComparacion, 0, filtro.Limite)
	var total int64
	for filas.Next() {
		var grupo modelos.GrupoComparacion
		if err := filas.Scan(
			&grupo.EAN, &grupo.Nombre, &grupo.ImagenURL, &grupo.PrecioMinimo, &grupo.PrecioMaximo,
			&grupo.Tiendas, &grupo.Ofertas, &total,
		); err != nil {
			return nil, 0, fmt.Errorf("leer grupo de comparación: %w", err)
		}
		grupos = append(grupos, grupo)
	}

	return grupos, total, filas.Err()
}

func (r *RepositorioCatalogo) ExisteProducto(ctx context.Context, id int64) (bool, error) {
	var existe bool
	if err := r.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM productos WHERE id = $1)`, id).Scan(&existe); err != nil {
		return false, fmt.Errorf("verificar producto: %w", err)
	}
	return existe, nil
}

func (r *RepositorioCatalogo) Historial(ctx context.Context, id int64, dias int) ([]modelos.PuntoHistorial, error) {
	filas, err := r.pool.Query(ctx, `
SELECT fecha_captura, precio, precio_lista, disponible
FROM precios
WHERE producto_id = $1
  AND fecha_captura >= CURRENT_DATE - $2::int
ORDER BY fecha_captura`, id, dias)
	if err != nil {
		return nil, fmt.Errorf("consultar historial: %w", err)
	}
	defer filas.Close()

	puntos := make([]modelos.PuntoHistorial, 0, dias)
	for filas.Next() {
		var punto modelos.PuntoHistorial
		var fecha time.Time
		if err := filas.Scan(&fecha, &punto.Precio, &punto.PrecioLista, &punto.Disponible); err != nil {
			return nil, fmt.Errorf("leer historial: %w", err)
		}
		punto.Fecha = fecha.Format(time.DateOnly)
		puntos = append(puntos, punto)
	}

	return puntos, filas.Err()
}

func (r *RepositorioCatalogo) ResumenTiendas(ctx context.Context) ([]modelos.ResumenTienda, error) {
	filas, err := r.pool.Query(ctx, `
SELECT t.codigo, t.nombre, t.url_base,
       (SELECT COUNT(*) FROM productos p WHERE p.tienda_id = t.id AND p.activo),
       (SELECT MAX(e.finalizado_en) FROM ejecuciones_scraping e WHERE e.tienda_id = t.id AND e.estado = 'exitosa')
FROM tiendas t
WHERE t.activa
ORDER BY t.nombre`)
	if err != nil {
		return nil, fmt.Errorf("consultar tiendas: %w", err)
	}
	defer filas.Close()

	tiendas := make([]modelos.ResumenTienda, 0)
	for filas.Next() {
		var tienda modelos.ResumenTienda
		if err := filas.Scan(&tienda.Codigo, &tienda.Nombre, &tienda.URLBase, &tienda.Productos, &tienda.UltimaActualizacion); err != nil {
			return nil, fmt.Errorf("leer tienda: %w", err)
		}
		tiendas = append(tiendas, tienda)
	}

	return tiendas, filas.Err()
}
