package repositorios

import (
	"context"
	"fmt"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/jackc/pgx/v5"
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

const sqlColumnasProducto = `
SELECT p.id, p.nombre, p.marca, p.ean, p.url, p.imagen_url, t.codigo, t.nombre,
       pr.precio, pr.precio_lista, pr.disponible, pr.fecha_captura,
       p.cantidad, p.unidad_medida,
       CASE WHEN p.cantidad > 0 THEN ROUND(pr.precio / p.cantidad)::bigint END
FROM productos p
JOIN tiendas t ON t.id = p.tienda_id` + sqlUltimoPrecio

const sqlConteoProductosConPrecio = `
SELECT COUNT(*)
FROM productos p
JOIN tiendas t ON t.id = p.tienda_id`

const sqlExistePrecio = `
  AND EXISTS (SELECT 1 FROM precios pr WHERE pr.producto_id = p.id)`

const sqlColumnasGrupo = `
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
GROUP BY ean`

const ordenPorDefecto = "precio_asc"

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
	argumentos := &argumentosSQL{}
	condiciones := condicionesBusqueda(filtro, argumentos)

	total, err := r.contar(ctx, sqlConteoProductosConPrecio+condiciones+sqlExistePrecio, argumentos.valores)
	if err != nil {
		return nil, 0, fmt.Errorf("contar productos: %w", err)
	}
	if total == 0 {
		return []modelos.ProductoPrecio{}, 0, nil
	}

	consulta := sqlColumnasProducto + condiciones +
		"\nORDER BY " + ordenBusqueda(filtro.Orden) +
		paginacionSQL(filtro.Limite, filtro.Desplazamiento, argumentos)

	productos, err := r.consultarProductos(ctx, consulta, argumentos.valores, filtro.Limite)
	if err != nil {
		return nil, 0, err
	}
	return productos, total, nil
}

func (r *RepositorioCatalogo) CompararProductos(ctx context.Context, filtro modelos.FiltroComparacion) ([]modelos.GrupoComparacion, int64, error) {
	argumentos := &argumentosSQL{}
	conUltimos := fmt.Sprintf(sqlUltimosComparar, clausulaNombrePorPalabra(filtro.Patrones, argumentos))
	condicionTiendas := "\nHAVING COUNT(DISTINCT tienda_codigo) >= " + argumentos.agregar(filtro.MinimoTiendas)

	conteo := conUltimos + "\nSELECT COUNT(*) FROM (SELECT ean FROM ultimos GROUP BY ean" + condicionTiendas + "\n) grupos"
	total, err := r.contar(ctx, conteo, argumentos.valores)
	if err != nil {
		return nil, 0, fmt.Errorf("contar comparación: %w", err)
	}
	if total == 0 {
		return []modelos.GrupoComparacion{}, 0, nil
	}

	consulta := conUltimos + sqlColumnasGrupo + condicionTiendas +
		"\nORDER BY MAX(precio) - MIN(precio) DESC, ean" +
		paginacionSQL(filtro.Limite, filtro.Desplazamiento, argumentos)

	grupos, err := r.consultarGrupos(ctx, consulta, argumentos.valores, filtro.Limite)
	if err != nil {
		return nil, 0, err
	}
	return grupos, total, nil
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

func (r *RepositorioCatalogo) contar(ctx context.Context, consulta string, argumentos []any) (int64, error) {
	var total int64
	err := r.pool.QueryRow(ctx, consulta, argumentos...).Scan(&total)
	return total, err
}

func (r *RepositorioCatalogo) consultarProductos(ctx context.Context, consulta string, argumentos []any, capacidad int) ([]modelos.ProductoPrecio, error) {
	filas, err := r.pool.Query(ctx, consulta, argumentos...)
	if err != nil {
		return nil, fmt.Errorf("buscar productos: %w", err)
	}
	defer filas.Close()

	productos := make([]modelos.ProductoPrecio, 0, capacidad)
	for filas.Next() {
		producto, err := escanearProducto(filas)
		if err != nil {
			return nil, fmt.Errorf("leer producto: %w", err)
		}
		productos = append(productos, producto)
	}
	return productos, filas.Err()
}

func (r *RepositorioCatalogo) consultarGrupos(ctx context.Context, consulta string, argumentos []any, capacidad int) ([]modelos.GrupoComparacion, error) {
	filas, err := r.pool.Query(ctx, consulta, argumentos...)
	if err != nil {
		return nil, fmt.Errorf("comparar productos: %w", err)
	}
	defer filas.Close()

	grupos := make([]modelos.GrupoComparacion, 0, capacidad)
	for filas.Next() {
		var grupo modelos.GrupoComparacion
		if err := filas.Scan(
			&grupo.EAN, &grupo.Nombre, &grupo.ImagenURL, &grupo.PrecioMinimo, &grupo.PrecioMaximo,
			&grupo.Tiendas, &grupo.Ofertas,
		); err != nil {
			return nil, fmt.Errorf("leer grupo de comparación: %w", err)
		}
		grupos = append(grupos, grupo)
	}
	return grupos, filas.Err()
}

func escanearProducto(filas pgx.Rows) (modelos.ProductoPrecio, error) {
	var producto modelos.ProductoPrecio
	var fecha time.Time
	err := filas.Scan(
		&producto.ID, &producto.Nombre, &producto.Marca, &producto.EAN, &producto.URL, &producto.ImagenURL,
		&producto.TiendaCodigo, &producto.TiendaNombre,
		&producto.Precio, &producto.PrecioLista, &producto.Disponible, &fecha,
		&producto.Cantidad, &producto.UnidadMedida, &producto.PrecioPorUnidad,
	)
	producto.Fecha = fecha.Format(time.DateOnly)
	return producto, err
}

func condicionesBusqueda(filtro modelos.FiltroBusqueda, argumentos *argumentosSQL) string {
	clausulaNombre := clausulaNombrePorPalabra(filtro.Patrones, argumentos)
	tienda := argumentos.agregar(filtro.Tienda)
	unidad := argumentos.agregar(filtro.Unidad)

	return fmt.Sprintf(`
WHERE p.activo
  AND t.activa
  AND %s
  AND (%s::text = '' OR t.codigo = %s::text)
  AND (%s::text = '' OR p.unidad_medida = %s::text)`,
		clausulaNombre, tienda, tienda, unidad, unidad)
}

func paginacionSQL(limite, desplazamiento int, argumentos *argumentosSQL) string {
	return "\nLIMIT " + argumentos.agregar(limite) + " OFFSET " + argumentos.agregar(desplazamiento)
}

func ordenBusqueda(orden string) string {
	if clausula, existe := ordenesBusqueda[orden]; existe {
		return clausula
	}
	return ordenesBusqueda[ordenPorDefecto]
}
