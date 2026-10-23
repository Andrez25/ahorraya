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

const tiempoCierreEjecucion = 10 * time.Second

var (
	errSinTerminosActivos = errors.New("no hay términos de búsqueda activos")
	errTodasLasBusquedas  = errors.New("todas las búsquedas fallaron")
)

type tareaTienda struct {
	tienda    modelos.Tienda
	proveedor scraping.Proveedor
	terminos  []string
	fecha     time.Time
}

type resumenExtraccion struct {
	procesados       int
	terminosFallidos int
}

func (s *ServicioScraping) EjecutarTodo(ctx context.Context) error {
	ctx, cancelar := context.WithTimeout(ctx, s.opciones.TiempoMaximo)
	defer cancelar()

	fecha := s.fechaHoy()
	tareas, err := s.prepararTareas(ctx, fecha)
	if err != nil {
		return err
	}

	fallidas := s.ejecutarTareas(ctx, tareas)
	s.limpiarAntiguos(ctx, fecha)

	if len(fallidas) > 0 {
		return fmt.Errorf("fallaron las tiendas: %s", strings.Join(fallidas, ", "))
	}
	s.registro.Info("scraping finalizado")
	return nil
}

func (s *ServicioScraping) prepararTareas(ctx context.Context, fecha time.Time) ([]tareaTienda, error) {
	tiendas, err := s.almacen.TiendasActivas(ctx)
	if err != nil {
		return nil, err
	}

	terminos, err := s.almacen.TerminosActivos(ctx)
	if err != nil {
		return nil, err
	}
	if len(terminos) == 0 {
		return nil, errSinTerminosActivos
	}

	s.registro.Info("scraping iniciado", "tiendas", len(tiendas), "terminos", len(terminos), "fecha", fecha.Format(time.DateOnly))

	tareas := make([]tareaTienda, 0, len(tiendas))
	for _, tienda := range tiendas {
		proveedor, existe := s.proveedores[tienda.Codigo]
		if !existe {
			s.registro.Warn("tienda sin proveedor configurado", "tienda", tienda.Codigo)
			continue
		}
		tareas = append(tareas, tareaTienda{tienda: tienda, proveedor: proveedor, terminos: terminos, fecha: fecha})
	}
	return tareas, nil
}

func (s *ServicioScraping) ejecutarTareas(ctx context.Context, tareas []tareaTienda) []string {
	var (
		grupo    sync.WaitGroup
		mutex    sync.Mutex
		fallidas []string
	)

	for _, tarea := range tareas {
		grupo.Go(func() {
			if err := s.ejecutarTienda(ctx, tarea); err == nil {
				return
			}
			mutex.Lock()
			defer mutex.Unlock()
			fallidas = append(fallidas, tarea.tienda.Codigo)
		})
	}

	grupo.Wait()
	return fallidas
}

func (s *ServicioScraping) ejecutarTienda(ctx context.Context, tarea tareaTienda) error {
	inicio := time.Now()

	idEjecucion, err := s.almacen.IniciarEjecucion(ctx, tarea.tienda.ID)
	if err != nil {
		s.registro.Error("no se pudo iniciar la ejecución", "tienda", tarea.tienda.Codigo, "error", err)
		return err
	}

	resumen, errEjecucion := s.extraerYGuardar(ctx, tarea)
	s.cerrarEjecucion(ctx, tarea.tienda, idEjecucion, resumen.procesados, errEjecucion)
	s.registrarResultado(tarea, resumen, time.Since(inicio), errEjecucion)
	return errEjecucion
}

func (s *ServicioScraping) cerrarEjecucion(ctx context.Context, tienda modelos.Tienda, idEjecucion int64, procesados int, errEjecucion error) {
	ctxCierre, cancelar := context.WithTimeout(context.WithoutCancel(ctx), tiempoCierreEjecucion)
	defer cancelar()

	if err := s.almacen.FinalizarEjecucion(ctxCierre, idEjecucion, procesados, errEjecucion); err != nil {
		s.registro.Error("no se pudo cerrar la ejecución", "tienda", tienda.Codigo, "error", err)
	}
}

func (s *ServicioScraping) registrarResultado(tarea tareaTienda, resumen resumenExtraccion, duracion time.Duration, errEjecucion error) {
	atributos := []any{
		"tienda", tarea.tienda.Codigo,
		"productos", resumen.procesados,
		"busquedas_fallidas", fmt.Sprintf("%d/%d", resumen.terminosFallidos, len(tarea.terminos)),
		"duracion", duracion.Round(time.Second).String(),
	}

	switch {
	case errEjecucion != nil:
		s.registro.Error("tienda con errores", append(atributos, "error", errEjecucion)...)
	case resumen.terminosFallidos > 0:
		s.registro.Warn("tienda completada parcialmente", atributos...)
	default:
		s.registro.Info("tienda completada", atributos...)
	}
}

func (s *ServicioScraping) extraerYGuardar(ctx context.Context, tarea tareaTienda) (resumenExtraccion, error) {
	lote := nuevoLoteProductos(s.almacen, tarea.tienda.ID, tarea.fecha, s.opciones.TamanoLote)

	terminosFallidos, err := s.buscarTerminos(ctx, tarea, lote)
	if err == nil {
		err = lote.guardar(ctx)
	}
	if err == nil && terminosFallidos == len(tarea.terminos) {
		err = errTodasLasBusquedas
	}
	return resumenExtraccion{procesados: lote.procesados, terminosFallidos: terminosFallidos}, err
}

func (s *ServicioScraping) buscarTerminos(ctx context.Context, tarea tareaTienda, lote *loteProductos) (int, error) {
	limite := s.limiteBusqueda(tarea.tienda)
	terminosFallidos := 0
	limitesSeguidos := 0

	for _, termino := range tarea.terminos {
		productos, err := tarea.proveedor.Buscar(ctx, termino, limite)
		if err != nil && ctx.Err() != nil {
			return terminosFallidos, ctx.Err()
		}
		if err != nil {
			terminosFallidos++
			s.registro.Warn("búsqueda fallida", "tienda", tarea.tienda.Codigo, "termino", termino, "error", err)
		}

		limitesSeguidos = contarLimitesSeguidos(limitesSeguidos, err)
		if err := lote.agregar(ctx, productos); err != nil {
			return terminosFallidos, err
		}
		if limitesSeguidos >= s.opciones.UmbralCorte {
			return terminosFallidos, s.activarCortacircuitos(ctx, tarea.tienda, lote, limitesSeguidos)
		}
	}
	return terminosFallidos, nil
}

func (s *ServicioScraping) activarCortacircuitos(ctx context.Context, tienda modelos.Tienda, lote *loteProductos, limitesSeguidos int) error {
	s.registro.Warn("cortacircuitos activado: se detiene la tienda hasta la próxima ejecución",
		"tienda", tienda.Codigo, "limites_seguidos", limitesSeguidos)

	if err := lote.guardar(ctx); err != nil {
		return err
	}
	return fmt.Errorf("cortacircuitos: %d búsquedas seguidas limitadas por la tienda", limitesSeguidos)
}

func (s *ServicioScraping) limiteBusqueda(tienda modelos.Tienda) int {
	if tienda.LimiteBusqueda > 0 {
		return int(tienda.LimiteBusqueda)
	}
	return s.opciones.LimitePorTermino
}

func contarLimitesSeguidos(actuales int, errBusqueda error) int {
	if errors.Is(errBusqueda, scraping.ErrLimiteExcedido) {
		return actuales + 1
	}
	return 0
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
