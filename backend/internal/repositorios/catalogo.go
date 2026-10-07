package repositorios

import (
	"context"
	"fmt"
	"strings"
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

const sqlUltimosComparar = `
WITH ultimos AS (
    SELECT p.id, p.ean, p.nombre, p.url, p.imagen_url, p.cantidad, p.unidad_medida,
           t.codigo AS tienda_codigo, t.nombre AS tienda_nombre,
           pr.precio, pr.precio_lista, pr.disponible, pr.fecha_captura
    FROM productos p
    JOIN tiendas t ON t.id = p.tienda_id` + sqlUltimoPrecio + `
    WHERE p.activo
      AND t.activa
      AND p.ean IS NOT NULL
      AND %s
)`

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

// clausulaNombre arma "unaccent_inmutable(p.nombre) ILIKE $n AND ... " con un
// parámetro por palabra en vez de "ILIKE ALL($1::text[])": Postgres no usa
// índices GIN de trigramas para el operador ALL sobre un arreglo (comportamiento
// documentado, no implementado por el planner), pero sí para condiciones ILIKE
// individuales combinadas con AND, que puede resolver con un BitmapAnd sobre el
// mismo índice.
func clausulaNombre(patrones []string, desde int) (string, []any) {
	condiciones := make([]string, len(patrones))
	args := make([]any, len(patrones))
	for i, patron := range patrones {
		condiciones[i] = fmt.Sprintf("unaccent_inmutable(p.nombre) ILIKE $%d", desde+i)
		args[i] = patron
	}
	return strings.Join(condiciones, " AND "), args
}

func (r *RepositorioCatalogo) BuscarProductos(ctx context.Context, filtro modelos.FiltroBusqueda) ([]modelos.ProductoPrecio, int64, error) {
	orden, existe := ordenesBusqueda[filtro.Orden]
	if !existe {
		orden = ordenesBusqueda["precio_asc"]
	}

	clausula, argsPatrones := clausulaNombre(filtro.Patrones, 1)
	nTienda := len(argsPatrones) + 1
	nUnidad := len(argsPatrones) + 2
	nLimite := len(argsPatrones) + 3
	nDesplazamiento := len(argsPatrones) + 4

	condiciones := fmt.Sprintf(`
WHERE p.activo
  AND t.activa
  AND %s
  AND ($%d::text = '' OR t.codigo = $%d::text)
  AND ($%d::text = '' OR p.unidad_medida = $%d::text)`,
		clausula, nTienda, nTienda, nUnidad, nUnidad)

	argsFiltro := []any{filtro.Tienda, filtro.Unidad}
	argsConteo := append(append([]any{}, argsPatrones...), argsFiltro...)

	// El conteo total no necesita el último precio de cada producto, solo que
	// exista alguno: una verificación EXISTS reutiliza el índice único
	// (producto_id, fecha_captura) de "precios" sin tener que resolver el
	// "ORDER BY fecha_captura DESC LIMIT 1" fila por fila. Se evita además el
	// antipatrón COUNT(*) OVER(), que obliga a Postgres a materializar y
	// ordenar TODO el resultado filtrado antes de aplicar LIMIT/OFFSET en la
	// consulta principal.
	conteo := `
SELECT COUNT(*)
FROM productos p
JOIN tiendas t ON t.id = p.tienda_id` + condiciones + `
  AND EXISTS (SELECT 1 FROM precios pr WHERE pr.producto_id = p.id)`

	var total int64
	if err := r.pool.QueryRow(ctx, conteo, argsConteo...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("contar productos: %w", err)
	}
	if total == 0 {
		return []modelos.ProductoPrecio{}, 0, nil
	}

	consulta := `
SELECT p.id, p.nombre, p.marca, p.ean, p.url, p.imagen_url, t.codigo, t.nombre,
       pr.precio, pr.precio_lista, pr.disponible, pr.fecha_captura,
       p.cantidad, p.unidad_medida,
       CASE WHEN p.cantidad > 0 THEN ROUND(pr.precio / p.cantidad)::bigint END
FROM productos p
JOIN tiendas t ON t.id = p.tienda_id` + sqlUltimoPrecio + condiciones + `
ORDER BY ` + orden + fmt.Sprintf(`
LIMIT $%d OFFSET $%d`, nLimite, nDesplazamiento)

	args := append(append([]any{}, argsPatrones...), filtro.Tienda, filtro.Unidad, filtro.Limite, filtro.Desplazamiento)

	filas, err := r.pool.Query(ctx, consulta, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("buscar productos: %w", err)
	}
	defer filas.Close()

	productos := make([]modelos.ProductoPrecio, 0, filtro.Limite)
	for filas.Next() {
		var producto modelos.ProductoPrecio
		var fecha time.Time
		if err := filas.Scan(
			&producto.ID, &producto.Nombre, &producto.Marca, &producto.EAN, &producto.URL, &producto.ImagenURL,
			&producto.TiendaCodigo, &producto.TiendaNombre,
			&producto.Precio, &producto.PrecioLista, &producto.Disponible, &fecha,
			&producto.Cantidad, &producto.UnidadMedida, &producto.PrecioPorUnidad,
		); err != nil {
			return nil, 0, fmt.Errorf("leer producto: %w", err)
		}
		producto.Fecha = fecha.Format(time.DateOnly)
		productos = append(productos, producto)
	}

	return productos, total, filas.Err()
}

func (r *RepositorioCatalogo) CompararProductos(ctx context.Context, filtro modelos.FiltroComparacion) ([]modelos.GrupoComparacion, int64, error) {
	clausula, argsPatrones := clausulaNombre(filtro.Patrones, 1)
	nMinimoTiendas := len(argsPatrones) + 1
	nLimite := len(argsPatrones) + 2
	nDesplazamiento := len(argsPatrones) + 3

	conCTE := fmt.Sprintf(sqlUltimosComparar, clausula)

	conteo := conCTE + fmt.Sprintf(`
SELECT COUNT(*) FROM (
    SELECT ean FROM ultimos GROUP BY ean HAVING COUNT(DISTINCT tienda_codigo) >= $%d
) grupos`, nMinimoTiendas)

	argsConteo := append(append([]any{}, argsPatrones...), filtro.MinimoTiendas)

	var total int64
	if err := r.pool.QueryRow(ctx, conteo, argsConteo...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("contar comparación: %w", err)
	}
	if total == 0 {
		return []modelos.GrupoComparacion{}, 0, nil
	}

	consulta := conCTE + fmt.Sprintf(`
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
       ) ORDER BY precio)
FROM ultimos
GROUP BY ean
HAVING COUNT(DISTINCT tienda_codigo) >= $%d
ORDER BY MAX(precio) - MIN(precio) DESC, ean
LIMIT $%d OFFSET $%d`, nMinimoTiendas, nLimite, nDesplazamiento)

	args := append(append([]any{}, argsPatrones...), filtro.MinimoTiendas, filtro.Limite, filtro.Desplazamiento)

	filas, err := r.pool.Query(ctx, consulta, args...)
	if err != nil {
		return nil, 0, fmt.Errorf("comparar productos: %w", err)
	}
	defer filas.Close()

	grupos := make([]modelos.GrupoComparacion, 0, filtro.Limite)
	for filas.Next() {
		var grupo modelos.GrupoComparacion
		if err := filas.Scan(
			&grupo.EAN, &grupo.Nombre, &grupo.ImagenURL, &grupo.PrecioMinimo, &grupo.PrecioMaximo,
			&grupo.Tiendas, &grupo.Ofertas,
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
