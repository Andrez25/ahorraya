package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/repositorios"
	"github.com/robfig/cron/v3"
)

const (
	intervaloSolicitudesManuales = "@every 1m"
	tiempoCierreSolicitud        = 10 * time.Second
)

type planificadorScraper struct {
	ciclo       *cicloScraping
	solicitudes *repositorios.RepositorioAdmin
	registro    *slog.Logger
	enCurso     sync.Mutex
}

func (p *planificadorScraper) iniciar(ctx context.Context, horario string, zona *time.Location) error {
	if err := p.cerrarSolicitudesInterrumpidas(ctx); err != nil {
		return err
	}

	planificador := cron.New(
		cron.WithLocation(zona),
		cron.WithChain(cron.SkipIfStillRunning(cron.DiscardLogger)),
	)
	if _, err := planificador.AddFunc(horario, func() { p.ejecutarProgramado(ctx) }); err != nil {
		return fmt.Errorf("horario inválido %q: %w", horario, err)
	}
	if _, err := planificador.AddFunc(intervaloSolicitudesManuales, func() { p.atenderSolicitudManual(ctx) }); err != nil {
		return err
	}

	planificador.Start()
	p.registro.Info("scraper en modo programado", "horario", horario, "zona", zona.String())

	<-ctx.Done()
	p.registro.Info("deteniendo planificador")
	<-planificador.Stop().Done()
	return nil
}

func (p *planificadorScraper) cerrarSolicitudesInterrumpidas(ctx context.Context) error {
	cerradas, err := p.solicitudes.CerrarSolicitudesInterrumpidas(ctx)
	if err != nil {
		return err
	}
	if cerradas > 0 {
		p.registro.Warn("se cerraron solicitudes manuales que quedaron interrumpidas", "cantidad", cerradas)
	}
	return nil
}

func (p *planificadorScraper) ejecutarProgramado(ctx context.Context) {
	if !p.enCurso.TryLock() {
		p.registro.Warn("ya hay una actualización de precios en curso, se omite la programada")
		return
	}
	defer p.enCurso.Unlock()

	if err := p.ciclo.ejecutar(ctx); err != nil {
		p.registro.Error("scraping programado con errores", "error", err)
	}
}

func (p *planificadorScraper) atenderSolicitudManual(ctx context.Context) {
	if !p.enCurso.TryLock() {
		return
	}
	defer p.enCurso.Unlock()

	id, err := p.solicitudes.TomarSolicitudPendiente(ctx)
	if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
		return
	}
	if err != nil {
		p.registro.Error("no se pudo revisar las solicitudes manuales", "error", err)
		return
	}

	p.registro.Info("iniciando actualización manual solicitada por un administrador", "solicitud_id", id)
	p.finalizarSolicitud(ctx, id, p.ciclo.ejecutar(ctx))
}

func (p *planificadorScraper) finalizarSolicitud(ctx context.Context, id int64, errCiclo error) {
	ctxCierre, cancelar := context.WithTimeout(context.WithoutCancel(ctx), tiempoCierreSolicitud)
	defer cancelar()

	if err := p.solicitudes.FinalizarSolicitudScraping(ctxCierre, id, errCiclo); err != nil {
		p.registro.Error("no se pudo cerrar la solicitud manual", "solicitud_id", id, "error", err)
	}
}
