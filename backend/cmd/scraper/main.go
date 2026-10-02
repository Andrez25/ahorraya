package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/Andrez25/ahorraya/internal/basedatos"
	"github.com/Andrez25/ahorraya/internal/bitacora"
	"github.com/Andrez25/ahorraya/internal/config"
	"github.com/Andrez25/ahorraya/internal/correo"
	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/repositorios"
	"github.com/Andrez25/ahorraya/internal/scraping"
	"github.com/Andrez25/ahorraya/internal/scraping/vtex"
	"github.com/Andrez25/ahorraya/internal/servicios"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/robfig/cron/v3"
)

func main() {
	modo := flag.String("modo", "unico", "unico | programado")
	flag.Parse()

	if err := ejecutar(*modo); err != nil {
		slog.Error("el scraper terminó con error", "error", err)
		os.Exit(1)
	}
}

func ejecutar(modo string) error {
	cfg, err := config.Cargar()
	if err != nil {
		return err
	}

	registro := bitacora.Nueva(cfg.EsProduccion())
	slog.SetDefault(registro)

	zona, err := time.LoadLocation(cfg.Scraping.Zona)
	if err != nil {
		return fmt.Errorf("zona horaria inválida %q: %w", cfg.Scraping.Zona, err)
	}

	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer detener()

	pool, err := basedatos.Conectar(ctx, cfg.URLBaseDatos, cfg.MaxConexiones)
	if err != nil {
		return err
	}
	defer pool.Close()

	enviador, err := correo.NuevoEnviador(correo.ConfigSMTP(cfg.SMTP), registro)
	if err != nil {
		return err
	}
	alertas := servicios.NuevoServicioAlertas(repositorios.NuevoRepositorioAlertas(pool), enviador, registro)

	ciclo := func(ctx context.Context) error {
		servicio, err := construirServicio(ctx, cfg, pool, registro, zona)
		if err != nil {
			return err
		}
		errScraping := servicio.EjecutarTodo(ctx)
		if err := alertas.NotificarBajadas(ctx); err != nil {
			registro.Error("falló la revisión de alertas de precio", "error", err)
		}
		return errScraping
	}

	switch modo {
	case "unico":
		return ciclo(ctx)
	case "programado":
		return programar(ctx, cfg.Scraping.Horario, zona, ciclo, repositorios.NuevoRepositorioAdmin(pool), registro)
	default:
		return fmt.Errorf("modo inválido %q: use unico o programado", modo)
	}
}

func construirServicio(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool, registro *slog.Logger, zona *time.Location) (*servicios.ServicioScraping, error) {
	repositorio := repositorios.NuevoRepositorioScraping(pool)

	tiendas, err := repositorio.TiendasActivas(ctx)
	if err != nil {
		return nil, err
	}

	proveedores := make([]scraping.Proveedor, 0, len(tiendas))
	for _, tienda := range tiendas {
		pausa := cfg.Scraping.Pausa
		if tienda.PausaMs > 0 {
			pausa = time.Duration(tienda.PausaMs) * time.Millisecond
		}
		cliente := scraping.NuevoClienteHTTP(cfg.Scraping.Agente, pausa)
		switch tienda.Plataforma {
		case "vtex":
			proveedores = append(proveedores, vtex.Nuevo(tienda.Codigo, tienda.URLBase, tienda.CategoriaRaiz, tienda.Excluidas, cliente))
		default:
			registro.Warn("tienda sin plataforma compatible, se omite", "tienda", tienda.Codigo, "plataforma", tienda.Plataforma)
		}
	}

	opciones := servicios.OpcionesScraping{
		Zona:             zona,
		TiempoMaximo:     cfg.Scraping.TiempoMaximo,
		LimitePorTermino: cfg.Scraping.LimitePorTermino,
		TamanoLote:       cfg.Scraping.TamanoLote,
		UmbralCorte:      cfg.Scraping.UmbralCorte,
		DiasRetencion:    cfg.Scraping.DiasRetencion,
	}

	return servicios.NuevoServicioScraping(repositorio, registro, opciones, proveedores...), nil
}

func programar(ctx context.Context, horario string, zona *time.Location, ciclo func(context.Context) error,
	solicitudes *repositorios.RepositorioAdmin, registro *slog.Logger) error {

	if cerradas, err := solicitudes.CerrarSolicitudesInterrumpidas(ctx); err != nil {
		return err
	} else if cerradas > 0 {
		registro.Warn("se cerraron solicitudes manuales que quedaron interrumpidas", "cantidad", cerradas)
	}

	var enCurso sync.Mutex

	planificador := cron.New(
		cron.WithLocation(zona),
		cron.WithChain(cron.SkipIfStillRunning(cron.DiscardLogger)),
	)

	_, err := planificador.AddFunc(horario, func() {
		if !enCurso.TryLock() {
			registro.Warn("ya hay una actualización de precios en curso, se omite la programada")
			return
		}
		defer enCurso.Unlock()

		if err := ciclo(ctx); err != nil {
			registro.Error("scraping programado con errores", "error", err)
		}
	})
	if err != nil {
		return fmt.Errorf("horario inválido %q: %w", horario, err)
	}

	_, err = planificador.AddFunc("@every 1m", func() {
		if !enCurso.TryLock() {
			return
		}
		defer enCurso.Unlock()

		id, err := solicitudes.TomarSolicitudPendiente(ctx)
		if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
			return
		}
		if err != nil {
			registro.Error("no se pudo revisar las solicitudes manuales", "error", err)
			return
		}

		registro.Info("iniciando actualización manual solicitada por un administrador", "solicitud_id", id)
		errCiclo := ciclo(ctx)

		ctxFinal, cancelar := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
		defer cancelar()
		if err := solicitudes.FinalizarSolicitudScraping(ctxFinal, id, errCiclo); err != nil {
			registro.Error("no se pudo cerrar la solicitud manual", "solicitud_id", id, "error", err)
		}
	})
	if err != nil {
		return err
	}

	planificador.Start()
	registro.Info("scraper en modo programado", "horario", horario, "zona", zona.String())

	<-ctx.Done()
	registro.Info("deteniendo planificador")
	<-planificador.Stop().Done()
	return nil
}
