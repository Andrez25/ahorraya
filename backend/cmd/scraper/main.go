package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"
	_ "time/tzdata"

	"github.com/Andrez25/ahorraya/internal/basedatos"
	"github.com/Andrez25/ahorraya/internal/bitacora"
	"github.com/Andrez25/ahorraya/internal/config"
	"github.com/Andrez25/ahorraya/internal/correo"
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

	servicio, err := construirServicio(ctx, cfg, pool, registro, zona)
	if err != nil {
		return err
	}

	enviador, err := correo.NuevoEnviador(correo.ConfigSMTP(cfg.SMTP), registro)
	if err != nil {
		return err
	}
	alertas := servicios.NuevoServicioAlertas(repositorios.NuevoRepositorioAlertas(pool), enviador, registro)

	ciclo := func(ctx context.Context) error {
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
		return programar(ctx, cfg.Scraping.Horario, zona, ciclo, registro)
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
		switch tienda.Codigo {
		case "exito", "jumbo":
			proveedores = append(proveedores, vtex.Nuevo(tienda.Codigo, tienda.URLBase, tienda.CategoriaRaiz, cliente))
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

func programar(ctx context.Context, horario string, zona *time.Location, ciclo func(context.Context) error, registro *slog.Logger) error {
	planificador := cron.New(
		cron.WithLocation(zona),
		cron.WithChain(cron.SkipIfStillRunning(cron.DiscardLogger)),
	)

	_, err := planificador.AddFunc(horario, func() {
		if err := ciclo(ctx); err != nil {
			registro.Error("scraping programado con errores", "error", err)
		}
	})
	if err != nil {
		return fmt.Errorf("horario inválido %q: %w", horario, err)
	}

	planificador.Start()
	registro.Info("scraper en modo programado", "horario", horario, "zona", zona.String())

	<-ctx.Done()
	registro.Info("deteniendo planificador")
	<-planificador.Stop().Done()
	return nil
}
