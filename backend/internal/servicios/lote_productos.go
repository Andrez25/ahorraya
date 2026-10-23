package servicios

import (
	"context"
	"time"

	"github.com/Andrez25/ahorraya/internal/scraping"
)

type loteProductos struct {
	almacen    AlmacenScraping
	tiendaID   int16
	fecha      time.Time
	tamano     int
	vistos     map[string]struct{}
	pendientes []scraping.ProductoExtraido
	procesados int
}

func nuevoLoteProductos(almacen AlmacenScraping, tiendaID int16, fecha time.Time, tamano int) *loteProductos {
	return &loteProductos{
		almacen:    almacen,
		tiendaID:   tiendaID,
		fecha:      fecha,
		tamano:     tamano,
		vistos:     make(map[string]struct{}),
		pendientes: make([]scraping.ProductoExtraido, 0, tamano),
	}
}

func (l *loteProductos) agregar(ctx context.Context, productos []scraping.ProductoExtraido) error {
	for _, producto := range productos {
		if _, repetido := l.vistos[producto.SkuExterno]; repetido {
			continue
		}
		l.vistos[producto.SkuExterno] = struct{}{}
		l.pendientes = append(l.pendientes, producto)

		if len(l.pendientes) < l.tamano {
			continue
		}
		if err := l.guardar(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (l *loteProductos) guardar(ctx context.Context) error {
	if len(l.pendientes) == 0 {
		return nil
	}
	if err := l.almacen.GuardarLote(ctx, l.tiendaID, l.fecha, l.pendientes); err != nil {
		return err
	}
	l.procesados += len(l.pendientes)
	l.pendientes = l.pendientes[:0]
	return nil
}
