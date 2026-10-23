package main

import (
	"context"
	"fmt"

	"github.com/Andrez25/ahorraya/internal/medidas"
	"github.com/Andrez25/ahorraya/internal/repositorios"
)

const tamanoLoteMedidas = 1000

type loteMedidas struct {
	repositorio *repositorios.RepositorioAdmin
	ids         []int64
	cantidades  []float64
	unidades    []string
	porUnidad   map[string]int
}

func recalcularMedidas(ctx context.Context, repositorio *repositorios.RepositorioAdmin) error {
	productos, err := repositorio.NombresProductos(ctx)
	if err != nil {
		return err
	}

	lote := &loteMedidas{repositorio: repositorio, porUnidad: map[string]int{}}
	for _, producto := range productos {
		medida, encontrada := medidas.Extraer(producto.Nombre)
		if !encontrada {
			continue
		}
		if err := lote.agregar(ctx, producto.ID, medida); err != nil {
			return err
		}
	}
	if err := lote.guardar(ctx); err != nil {
		return err
	}

	imprimirResumen(len(productos), lote.porUnidad)
	return nil
}

func (l *loteMedidas) agregar(ctx context.Context, productoID int64, medida medidas.Medida) error {
	l.ids = append(l.ids, productoID)
	l.cantidades = append(l.cantidades, medida.Cantidad)
	l.unidades = append(l.unidades, medida.Unidad)
	l.porUnidad[medida.Unidad]++

	if len(l.ids) < tamanoLoteMedidas {
		return nil
	}
	return l.guardar(ctx)
}

func (l *loteMedidas) guardar(ctx context.Context) error {
	if err := l.repositorio.GuardarMedidas(ctx, l.ids, l.cantidades, l.unidades); err != nil {
		return err
	}
	l.ids, l.cantidades, l.unidades = l.ids[:0], l.cantidades[:0], l.unidades[:0]
	return nil
}

func imprimirResumen(totalProductos int, porUnidad map[string]int) {
	conMedida := porUnidad[medidas.Kilo] + porUnidad[medidas.Litro] + porUnidad[medidas.Unidad]
	porcentaje := 0.0
	if totalProductos > 0 {
		porcentaje = float64(conMedida) * 100 / float64(totalProductos)
	}

	fmt.Printf("productos revisados: %d\n", totalProductos)
	fmt.Printf("con medida: %d (%.1f%%) -> kilos: %d, litros: %d, unidades: %d\n",
		conMedida, porcentaje, porUnidad[medidas.Kilo], porUnidad[medidas.Litro], porUnidad[medidas.Unidad])
	fmt.Printf("sin medida en el nombre: %d\n", totalProductos-conMedida)
}
