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

const columnasLista = `l.id, l.nombre,
       (SELECT COUNT(*) FROM items_lista i WHERE i.lista_id = l.id),
       l.creado_en, l.actualizado_en`

const sqlOfertasLista = `
WITH items AS (
    SELECT i.producto_id, p.ean
    FROM items_lista i
    JOIN productos p ON p.id = i.producto_id
    WHERE i.lista_id = $1
)
SELECT it.producto_id, t.codigo, t.nombre, MIN(pr.precio)
FROM items it
JOIN productos p2 ON p2.id = it.producto_id OR (it.ean IS NOT NULL AND p2.ean = it.ean)
JOIN tiendas t ON t.id = p2.tienda_id
JOIN LATERAL (
    SELECT precio, disponible FROM precios WHERE producto_id = p2.id ORDER BY fecha_captura DESC LIMIT 1
) pr ON TRUE
WHERE p2.activo
  AND t.activa
  AND pr.disponible
GROUP BY it.producto_id, t.codigo, t.nombre
ORDER BY t.nombre, it.producto_id`

type RepositorioListas struct {
	pool *pgxpool.Pool
}

func NuevoRepositorioListas(pool *pgxpool.Pool) *RepositorioListas {
	return &RepositorioListas{pool: pool}
}

func (r *RepositorioListas) Contar(ctx context.Context, usuarioID int64) (int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM listas WHERE usuario_id = $1`, usuarioID).Scan(&total); err != nil {
		return 0, fmt.Errorf("contar listas: %w", err)
	}
	return total, nil
}

func (r *RepositorioListas) Crear(ctx context.Context, usuarioID int64, nombre string) (modelos.Lista, error) {
	var id int64
	if err := r.pool.QueryRow(ctx,
		`INSERT INTO listas (usuario_id, nombre) VALUES ($1, $2) RETURNING id`, usuarioID, nombre,
	).Scan(&id); err != nil {
		return modelos.Lista{}, fmt.Errorf("crear lista: %w", err)
	}
	return r.Obtener(ctx, id, usuarioID)
}

func (r *RepositorioListas) Listar(ctx context.Context, usuarioID int64) ([]modelos.Lista, error) {
	filas, err := r.pool.Query(ctx,
		`SELECT `+columnasLista+` FROM listas l WHERE l.usuario_id = $1 ORDER BY l.actualizado_en DESC, l.id DESC`,
		usuarioID)
	if err != nil {
		return nil, fmt.Errorf("listar listas: %w", err)
	}
	defer filas.Close()

	listas := make([]modelos.Lista, 0)
	for filas.Next() {
		lista, err := escanearLista(filas)
		if err != nil {
			return nil, err
		}
		listas = append(listas, lista)
	}
	return listas, filas.Err()
}

func (r *RepositorioListas) Obtener(ctx context.Context, listaID, usuarioID int64) (modelos.Lista, error) {
	return escanearLista(r.pool.QueryRow(ctx,
		`SELECT `+columnasLista+` FROM listas l WHERE l.id = $1 AND l.usuario_id = $2`, listaID, usuarioID))
}

func (r *RepositorioListas) Renombrar(ctx context.Context, listaID, usuarioID int64, nombre string) (modelos.Lista, error) {
	resultado, err := r.pool.Exec(ctx,
		`UPDATE listas SET nombre = $3, actualizado_en = NOW() WHERE id = $1 AND usuario_id = $2`,
		listaID, usuarioID, nombre)
	if err != nil {
		return modelos.Lista{}, fmt.Errorf("renombrar lista: %w", err)
	}
	if resultado.RowsAffected() == 0 {
		return modelos.Lista{}, modelos.ErrRegistroNoEncontrado
	}
	return r.Obtener(ctx, listaID, usuarioID)
}

func (r *RepositorioListas) Eliminar(ctx context.Context, listaID, usuarioID int64) (bool, error) {
	resultado, err := r.pool.Exec(ctx, `DELETE FROM listas WHERE id = $1 AND usuario_id = $2`, listaID, usuarioID)
	if err != nil {
		return false, fmt.Errorf("eliminar lista: %w", err)
	}
	return resultado.RowsAffected() > 0, nil
}

func (r *RepositorioListas) Items(ctx context.Context, listaID int64) ([]modelos.ItemLista, error) {
	filas, err := r.pool.Query(ctx, `
SELECT p.id, p.nombre, p.marca, p.ean, p.url, p.imagen_url, t.codigo, t.nombre,
       pr.precio, pr.precio_lista, pr.disponible, pr.fecha_captura,
       i.cantidad
FROM items_lista i
JOIN productos p ON p.id = i.producto_id
JOIN tiendas t ON t.id = p.tienda_id`+sqlUltimoPrecio+`
WHERE i.lista_id = $1
ORDER BY i.creado_en, p.id`, listaID)
	if err != nil {
		return nil, fmt.Errorf("consultar items: %w", err)
	}
	defer filas.Close()

	items := make([]modelos.ItemLista, 0)
	for filas.Next() {
		var item modelos.ItemLista
		var fecha time.Time
		if err := filas.Scan(
			&item.ID, &item.Nombre, &item.Marca, &item.EAN, &item.URL, &item.ImagenURL,
			&item.TiendaCodigo, &item.TiendaNombre,
			&item.Precio, &item.PrecioLista, &item.Disponible, &fecha,
			&item.Cantidad,
		); err != nil {
			return nil, fmt.Errorf("leer item: %w", err)
		}
		item.Fecha = fecha.Format(time.DateOnly)
		item.Subtotal = item.Precio * int64(item.Cantidad)
		items = append(items, item)
	}
	return items, filas.Err()
}

func (r *RepositorioListas) ContarItems(ctx context.Context, listaID int64) (int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT COUNT(*) FROM items_lista WHERE lista_id = $1`, listaID).Scan(&total); err != nil {
		return 0, fmt.Errorf("contar items: %w", err)
	}
	return total, nil
}

func (r *RepositorioListas) ExisteItem(ctx context.Context, listaID, productoID int64) (bool, error) {
	var existe bool
	err := r.pool.QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM items_lista WHERE lista_id = $1 AND producto_id = $2)`,
		listaID, productoID,
	).Scan(&existe)
	if err != nil {
		return false, fmt.Errorf("verificar item: %w", err)
	}
	return existe, nil
}

func (r *RepositorioListas) GuardarItem(ctx context.Context, listaID, productoID int64, cantidad int) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `
INSERT INTO items_lista (lista_id, producto_id, cantidad) VALUES ($1, $2, $3)
ON CONFLICT (lista_id, producto_id) DO UPDATE SET cantidad = EXCLUDED.cantidad`,
			listaID, productoID, cantidad)

		var errPG *pgconn.PgError
		if errors.As(err, &errPG) && errPG.Code == codigoLlaveForaneaPG {
			return modelos.ErrRegistroNoEncontrado
		}
		if err != nil {
			return fmt.Errorf("guardar item: %w", err)
		}
		return tocarLista(ctx, tx, listaID)
	})
}

func (r *RepositorioListas) QuitarItem(ctx context.Context, listaID, productoID int64) (bool, error) {
	var eliminado bool
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		resultado, err := tx.Exec(ctx,
			`DELETE FROM items_lista WHERE lista_id = $1 AND producto_id = $2`, listaID, productoID)
		if err != nil {
			return fmt.Errorf("quitar item: %w", err)
		}
		eliminado = resultado.RowsAffected() > 0
		if !eliminado {
			return nil
		}
		return tocarLista(ctx, tx, listaID)
	})
	return eliminado, err
}

func (r *RepositorioListas) Ofertas(ctx context.Context, listaID int64) ([]modelos.OfertaItem, error) {
	filas, err := r.pool.Query(ctx, sqlOfertasLista, listaID)
	if err != nil {
		return nil, fmt.Errorf("consultar ofertas de la lista: %w", err)
	}
	defer filas.Close()

	ofertas := make([]modelos.OfertaItem, 0)
	for filas.Next() {
		var oferta modelos.OfertaItem
		if err := filas.Scan(&oferta.ProductoID, &oferta.TiendaCodigo, &oferta.TiendaNombre, &oferta.Precio); err != nil {
			return nil, fmt.Errorf("leer oferta: %w", err)
		}
		ofertas = append(ofertas, oferta)
	}
	return ofertas, filas.Err()
}

func tocarLista(ctx context.Context, tx pgx.Tx, listaID int64) error {
	if _, err := tx.Exec(ctx, `UPDATE listas SET actualizado_en = NOW() WHERE id = $1`, listaID); err != nil {
		return fmt.Errorf("actualizar fecha de la lista: %w", err)
	}
	return nil
}

func escanearLista(fila pgx.Row) (modelos.Lista, error) {
	var lista modelos.Lista
	err := fila.Scan(&lista.ID, &lista.Nombre, &lista.CantidadItems, &lista.CreadoEn, &lista.ActualizadoEn)
	if errors.Is(err, pgx.ErrNoRows) {
		return lista, modelos.ErrRegistroNoEncontrado
	}
	if err != nil {
		return lista, fmt.Errorf("leer lista: %w", err)
	}
	return lista, nil
}
