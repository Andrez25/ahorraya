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
	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/repositorios"
	"github.com/Andrez25/ahorraya/internal/scraping"
	"github.com/Andrez25/ahorraya/internal/scraping/vtex"
	"github.com/Andrez25/ahorraya/internal/servicios"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	modoUnico      = "unico"
	modoProgramado = "programado"
	plataformaVTEX = "vtex"
)

func main() {
	modo := flag.String("modo", modoUnico, modoUnico+" | "+modoProgramado)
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

	ciclo, err := nuevoCiclo(cfg, pool, registro, zona)
	if err != nil {
		return err
	}

	switch modo {
	case modoUnico:
		return ciclo.ejecutar(ctx)
	case modoProgramado:
		planificador := &planificadorScraper{
			ciclo:       ciclo,
			solicitudes: repositorios.NuevoRepositorioAdmin(pool),
			registro:    registro,
		}
		return planificador.iniciar(ctx, cfg.Scraping.Horario, zona)
	default:
		return fmt.Errorf("modo inválido %q: use %s o %s", modo, modoUnico, modoProgramado)
	}
}

type cicloScraping struct {
	cfg      *config.Config
	pool     *pgxpool.Pool
	registro *slog.Logger
	zona     *time.Location
	alertas  *servicios.ServicioAlertas
}

func nuevoCiclo(cfg *config.Config, pool *pgxpool.Pool, registro *slog.Logger, zona *time.Location) (*cicloScraping, error) {
	enviador, err := correo.NuevoEnviador(correo.ConfigSMTP(cfg.SMTP), registro)
	if err != nil {
		return nil, err
	}
	return &cicloScraping{
		cfg:      cfg,
		pool:     pool,
		registro: registro,
		zona:     zona,
		alertas:  servicios.NuevoServicioAlertas(repositorios.NuevoRepositorioAlertas(pool), enviador, registro),
	}, nil
}

func (c *cicloScraping) ejecutar(ctx context.Context) error {
	servicio, err := c.construirServicio(ctx)
	if err != nil {
		return err
	}

	errScraping := servicio.EjecutarTodo(ctx)
	if err := c.alertas.NotificarBajadas(ctx); err != nil {
		c.registro.Error("falló la revisión de alertas de precio", "error", err)
	}
	return errScraping
}

func (c *cicloScraping) construirServicio(ctx context.Context) (*servicios.ServicioScraping, error) {
	repositorio := repositorios.NuevoRepositorioScraping(c.pool)

	tiendas, err := repositorio.TiendasActivas(ctx)
	if err != nil {
		return nil, err
	}

	opciones := servicios.OpcionesScraping{
		Zona:             c.zona,
		TiempoMaximo:     c.cfg.Scraping.TiempoMaximo,
		LimitePorTermino: c.cfg.Scraping.LimitePorTermino,
		TamanoLote:       c.cfg.Scraping.TamanoLote,
		UmbralCorte:      c.cfg.Scraping.UmbralCorte,
		DiasRetencion:    c.cfg.Scraping.DiasRetencion,
	}
	return servicios.NuevoServicioScraping(repositorio, c.registro, opciones, c.construirProveedores(tiendas)...), nil
}

func (c *cicloScraping) construirProveedores(tiendas []modelos.Tienda) []scraping.Proveedor {
	proveedores := make([]scraping.Proveedor, 0, len(tiendas))
	for _, tienda := range tiendas {
		if tienda.Plataforma != plataformaVTEX {
			c.registro.Warn("tienda sin plataforma compatible, se omite", "tienda", tienda.Codigo, "plataforma", tienda.Plataforma)
			continue
		}
		cliente := scraping.NuevoClienteHTTP(c.cfg.Scraping.Agente, c.pausaDe(tienda))
		proveedores = append(proveedores, vtex.Nuevo(tienda.Codigo, tienda.URLBase, tienda.CategoriaRaiz, tienda.Excluidas, cliente))
	}
	return proveedores
}

func (c *cicloScraping) pausaDe(tienda modelos.Tienda) time.Duration {
	if tienda.PausaMs > 0 {
		return time.Duration(tienda.PausaMs) * time.Millisecond
	}
	return c.cfg.Scraping.Pausa
}
