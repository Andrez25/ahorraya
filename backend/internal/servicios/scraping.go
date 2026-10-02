package servicios

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/scraping"
)

type AlmacenScraping interface {
	TiendasActivas(ctx context.Context) ([]modelos.Tienda, error)
	TerminosActivos(ctx context.Context) ([]string, error)
	IniciarEjecucion(ctx context.Context, tiendaID int16) (int64, error)
	FinalizarEjecucion(ctx context.Context, id int64, procesados int, errEjecucion error) error
	GuardarLote(ctx context.Context, tiendaID int16, fecha time.Time, productos []scraping.ProductoExtraido) error
	LimpiarAntiguos(ctx context.Context, fechaLimite time.Time) (modelos.ResultadoLimpieza, error)
}

type OpcionesScraping struct {
	Zona             *time.Location
	TiempoMaximo     time.Duration
	LimitePorTermino int
	TamanoLote       int
	UmbralCorte      int
	DiasRetencion    int
}

type ServicioScraping struct {
	almacen     AlmacenScraping
	registro    *slog.Logger
	opciones    OpcionesScraping
	proveedores map[string]scraping.Proveedor
}

func NuevoServicioScraping(almacen AlmacenScraping, registro *slog.Logger, opciones OpcionesScraping, proveedores ...scraping.Proveedor) *ServicioScraping {
	mapa := make(map[string]scraping.Proveedor, len(proveedores))
	for _, proveedor := range proveedores {
		mapa[proveedor.Codigo()] = proveedor
	}
	return &ServicioScraping{
		almacen:     almacen,
		registro:    registro,
		opciones:    opciones,
		proveedores: mapa,
	}
}

func (s *ServicioScraping) EjecutarTodo(ctx context.Context) error {
	ctx, cancelar := context.WithTimeout(ctx, s.opciones.TiempoMaximo)
	defer cancelar()

	tiendas, err := s.almacen.TiendasActivas(ctx)
	if err != nil {
		return err
	}

	terminos, err := s.almacen.TerminosActivos(ctx)
	if err != nil {
		return err
	}
	if len(terminos) == 0 {
		return errors.New("no hay términos de búsqueda activos")
	}

	fecha := s.fechaHoy()
	s.registro.Info("scraping iniciado", "tiendas", len(tiendas), "terminos", len(terminos), "fecha", fecha.Format(time.DateOnly))

	var (
		grupo    sync.WaitGroup
		mutex    sync.Mutex
		fallidas []string
	)

	for _, tienda := range tiendas {
		proveedor, existe := s.proveedores[tienda.Codigo]
		if !existe {
			s.registro.Warn("tienda sin proveedor configurado", "tienda", tienda.Codigo)
			continue
		}

		grupo.Add(1)
		go func(tienda modelos.Tienda, proveedor scraping.Proveedor) {
			defer grupo.Done()
			if err := s.ejecutarTienda(ctx, tienda, proveedor, terminos, fecha); err != nil {
				mutex.Lock()
				fallidas = append(fallidas, tienda.Codigo)
				mutex.Unlock()
			}
		}(tienda, proveedor)
	}

	grupo.Wait()

	s.limpiarAntiguos(ctx, fecha)

	if len(fallidas) > 0 {
		return fmt.Errorf("fallaron las tiendas: %s", strings.Join(fallidas, ", "))
	}
	s.registro.Info("scraping finalizado")
	return nil
}

func (s *ServicioScraping) ejecutarTienda(ctx context.Context, tienda modelos.Tienda, proveedor scraping.Proveedor, terminos []string, fecha time.Time) error {
	inicio := time.Now()

	idEjecucion, err := s.almacen.IniciarEjecucion(ctx, tienda.ID)
	if err != nil {
		s.registro.Error("no se pudo iniciar la ejecución", "tienda", tienda.Codigo, "error", err)
		return err
	}

	procesados, fallidos, errEjecucion := s.extraerYGuardar(ctx, tienda, proveedor, terminos, fecha)

	ctxFinal, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancelar()
	if err := s.almacen.FinalizarEjecucion(ctxFinal, idEjecucion, procesados, errEjecucion); err != nil {
		s.registro.Error("no se pudo cerrar la ejecución", "tienda", tienda.Codigo, "error", err)
	}

	atributos := []any{
		"tienda", tienda.Codigo,
		"productos", procesados,
		"busquedas_fallidas", fmt.Sprintf("%d/%d", fallidos, len(terminos)),
		"duracion", time.Since(inicio).Round(time.Second).String(),
	}
	switch {
	case errEjecucion != nil:
		s.registro.Error("tienda con errores", append(atributos, "error", errEjecucion)...)
	case fallidos > 0:
		s.registro.Warn("tienda completada parcialmente", atributos...)
	default:
		s.registro.Info("tienda completada", atributos...)
	}

	return errEjecucion
}

func (s *ServicioScraping) extraerYGuardar(ctx context.Context, tienda modelos.Tienda, proveedor scraping.Proveedor, terminos []string, fecha time.Time) (int, int, error) {
	vistos := make(map[string]struct{})
	pendientes := make([]scraping.ProductoExtraido, 0, s.opciones.TamanoLote)
	procesados := 0
	terminosFallidos := 0
	limitesSeguidos := 0

	limite := s.opciones.LimitePorTermino
	if tienda.LimiteBusqueda > 0 {
		limite = int(tienda.LimiteBusqueda)
	}

	guardar := func() error {
		if len(pendientes) == 0 {
			return nil
		}
		if err := s.almacen.GuardarLote(ctx, tienda.ID, fecha, pendientes); err != nil {
			return err
		}
		procesados += len(pendientes)
		pendientes = pendientes[:0]
		return nil
	}

	for _, termino := range terminos {
		productos, err := proveedor.Buscar(ctx, termino, limite)
		if err != nil {
			if ctx.Err() != nil {
				return procesados, terminosFallidos, ctx.Err()
			}
			terminosFallidos++
			s.registro.Warn("búsqueda fallida", "tienda", tienda.Codigo, "termino", termino, "error", err)
		}

		if errors.Is(err, scraping.ErrLimiteExcedido) {
			limitesSeguidos++
		} else {
			limitesSeguidos = 0
		}

		for _, producto := range productos {
			if _, repetido := vistos[producto.SkuExterno]; repetido {
				continue
			}
			vistos[producto.SkuExterno] = struct{}{}
			pendientes = append(pendientes, producto)

			if len(pendientes) >= s.opciones.TamanoLote {
				if err := guardar(); err != nil {
					return procesados, terminosFallidos, err
				}
			}
		}

		if limitesSeguidos >= s.opciones.UmbralCorte {
			s.registro.Warn("cortacircuitos activado: se detiene la tienda hasta la próxima ejecución",
				"tienda", tienda.Codigo, "limites_seguidos", limitesSeguidos)
			if err := guardar(); err != nil {
				return procesados, terminosFallidos, err
			}
			return procesados, terminosFallidos, fmt.Errorf("cortacircuitos: %d búsquedas seguidas limitadas por la tienda", limitesSeguidos)
		}
	}

	if err := guardar(); err != nil {
		return procesados, terminosFallidos, err
	}
	if terminosFallidos == len(terminos) {
		return procesados, terminosFallidos, errors.New("todas las búsquedas fallaron")
	}
	return procesados, terminosFallidos, nil
}

func (s *ServicioScraping) limpiarAntiguos(ctx context.Context, fecha time.Time) {
	fechaLimite := fecha.AddDate(0, 0, -s.opciones.DiasRetencion)

	resultado, err := s.almacen.LimpiarAntiguos(ctx, fechaLimite)
	if err != nil {
		s.registro.Error("falló la limpieza de datos antiguos", "error", err)
		return
	}

	s.registro.Info("limpieza de datos antiguos completada",
		"anteriores_a", fechaLimite.Format(time.DateOnly),
		"precios_borrados", resultado.Precios,
		"productos_borrados", resultado.Productos,
		"ejecuciones_borradas", resultado.Ejecuciones,
	)
}

func (s *ServicioScraping) fechaHoy() time.Time {
	ahora := time.Now().In(s.opciones.Zona)
	return time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, time.UTC)
}
