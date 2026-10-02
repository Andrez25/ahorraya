package repositorios

import (
	"context"
	"fmt"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/scraping"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

const sqlGuardarProducto = `
WITH producto AS (
    INSERT INTO productos (tienda_id, sku_externo, ean, nombre, marca, categoria, url, imagen_url, cantidad, unidad_medida)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $13, $14)
    ON CONFLICT (tienda_id, sku_externo) DO UPDATE SET
        ean            = COALESCE(EXCLUDED.ean, productos.ean),
        nombre         = EXCLUDED.nombre,
        marca          = EXCLUDED.marca,
        categoria      = EXCLUDED.categoria,
        url            = EXCLUDED.url,
        imagen_url     = EXCLUDED.imagen_url,
        cantidad       = EXCLUDED.cantidad,
        unidad_medida  = EXCLUDED.unidad_medida,
        activo         = TRUE,
        actualizado_en = NOW()
    RETURNING id
)
INSERT INTO precios (producto_id, precio, precio_lista, disponible, fecha_captura)
SELECT id, $9, $10, $11, $12 FROM producto
ON CONFLICT (producto_id, fecha_captura) DO UPDATE SET
    precio       = EXCLUDED.precio,
    precio_lista = EXCLUDED.precio_lista,
    disponible   = EXCLUDED.disponible,
    capturado_en = NOW()`

type RepositorioScraping struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioScraping(pool *pgxpool.Pool) *RepositorioScraping {
	return &RepositorioScraping{pool: pool}
}

func (r *RepositorioScraping) TiendasActivas(ctx context.Context) ([]modelos.Tienda, error) {
	filas, err := r.pool.Query(ctx, `SELECT id, codigo, nombre, url_base, COALESCE(categoria_raiz, ''), pausa_ms, limite_busqueda, COALESCE(categorias_excluidas, ''), COALESCE(plataforma, '') FROM tiendas WHERE activa ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("consultar tiendas activas: %w", err)
	}
	return pgx.CollectRows(filas, pgx.RowToStructByPos[modelos.Tienda])
}

func (r *RepositorioScraping) TerminosActivos(ctx context.Context) ([]string, error) {
	filas, err := r.pool.Query(ctx, `SELECT termino FROM terminos_busqueda WHERE activo ORDER BY termino`)
	if err != nil {
		return nil, fmt.Errorf("consultar términos de búsqueda: %w", err)
	}
	return pgx.CollectRows(filas, pgx.RowTo[string])
}

func (r *RepositorioScraping) IniciarEjecucion(ctx context.Context, tiendaID int16) (int64, error) {
	var id int64
	err := r.pool.QueryRow(ctx,
		`INSERT INTO ejecuciones_scraping (tienda_id, estado) VALUES ($1, 'en_curso') RETURNING id`,
		tiendaID,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("registrar inicio de ejecución: %w", err)
	}
	return id, nil
}

func (r *RepositorioScraping) FinalizarEjecucion(ctx context.Context, id int64, procesados int, errEjecucion error) error {
	estado := "exitosa"
	var mensaje *string
	if errEjecucion != nil {
		estado = "fallida"
		texto := truncar(errEjecucion.Error(), 2000)
		mensaje = &texto
	}

	_, err := r.pool.Exec(ctx,
		`UPDATE ejecuciones_scraping
		 SET estado = $2, productos_procesados = $3, mensaje_error = $4, finalizado_en = NOW()
		 WHERE id = $1`,
		id, estado, procesados, mensaje,
	)
	if err != nil {
		return fmt.Errorf("registrar fin de ejecución: %w", err)
	}
	return nil
}

func (r *RepositorioScraping) GuardarLote(ctx context.Context, tiendaID int16, fecha time.Time, productos []scraping.ProductoExtraido) error {
	if len(productos) == 0 {
		return nil
	}

	fechaCaptura := pgtype.Date{Time: fecha, Valid: true}
	lote := &pgx.Batch{}

	for _, p := range productos {
		lote.Queue(sqlGuardarProducto,
			tiendaID,
			truncar(p.SkuExterno, 100),
			textoNulo(truncar(p.EAN, 20)),
			truncar(p.Nombre, 300),
			textoNulo(truncar(p.Marca, 120)),
			textoNulo(truncar(p.Categoria, 200)),
			truncar(p.URL, 500),
			textoNulo(truncar(p.ImagenURL, 500)),
			p.Precio,
			enteroNulo(p.PrecioLista),
			p.Disponible,
			fechaCaptura,
			decimalNulo(p.Cantidad),
			textoNulo(p.Unidad),
		)
	}

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		return tx.SendBatch(ctx, lote).Close()
	})
	if err != nil {
		return fmt.Errorf("guardar lote de %d productos: %w", len(productos), err)
	}
	return nil
}

func (r *RepositorioScraping) LimpiarAntiguos(ctx context.Context, fechaLimite time.Time) (modelos.ResultadoLimpieza, error) {
	limite := pgtype.Date{Time: fechaLimite, Valid: true}
	var resultado modelos.ResultadoLimpieza

	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		etiqueta, err := tx.Exec(ctx, `DELETE FROM precios WHERE fecha_captura < $1`, limite)
		if err != nil {
			return err
		}
		resultado.Precios = etiqueta.RowsAffected()

		etiqueta, err = tx.Exec(ctx, `
DELETE FROM productos p
WHERE NOT EXISTS (SELECT 1 FROM precios pr WHERE pr.producto_id = p.id)`)
		if err != nil {
			return err
		}
		resultado.Productos = etiqueta.RowsAffected()

		etiqueta, err = tx.Exec(ctx, `DELETE FROM ejecuciones_scraping WHERE iniciado_en < $1`, fechaLimite)
		if err != nil {
			return err
		}
		resultado.Ejecuciones = etiqueta.RowsAffected()
		return nil
	})
	if err != nil {
		return modelos.ResultadoLimpieza{}, fmt.Errorf("limpiar datos antiguos: %w", err)
	}

	return resultado, nil
}

func truncar(texto string, maximo int) string {
	runas := []rune(texto)
	if len(runas) <= maximo {
		return texto
	}
	return string(runas[:maximo])
}

func textoNulo(texto string) *string {
	if texto == "" {
		return nil
	}
	return &texto
}

func decimalNulo(valor float64) *float64 {
	if valor <= 0 {
		return nil
	}
	return &valor
}

func enteroNulo(valor int64) *int64 {
	if valor <= 0 {
		return nil
	}
	return &valor
}
