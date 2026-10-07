package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Andrez25/ahorraya/internal/basedatos"
	"github.com/Andrez25/ahorraya/internal/bitacora"
	"github.com/Andrez25/ahorraya/internal/config"
	"github.com/Andrez25/ahorraya/internal/controladores"
	"github.com/Andrez25/ahorraya/internal/correo"
	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/Andrez25/ahorraya/internal/repositorios"
	"github.com/Andrez25/ahorraya/internal/rutas"
	"github.com/Andrez25/ahorraya/internal/seguridad"
	"github.com/Andrez25/ahorraya/internal/servicios"
)

func main() {
	if err := ejecutar(); err != nil {
		slog.Error("la API terminó con error", "error", err)
		os.Exit(1)
	}
}

func ejecutar() error {
	cfg, err := config.Cargar()
	if err != nil {
		return err
	}

	registro := bitacora.Nueva(cfg.EsProduccion())
	slog.SetDefault(registro)

	ctx, detener := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer detener()

	pool, err := basedatos.Conectar(ctx, cfg.URLBaseDatos, cfg.MaxConexiones)
	if err != nil {
		return err
	}
	defer pool.Close()

	gestorTokens, err := seguridad.NuevoGestorTokens(cfg.JWTSecreto, cfg.DuracionAcceso, cfg.DuracionSesion)
	if err != nil {
		return err
	}

	enviador, err := correo.NuevoEnviador(correo.ConfigSMTP(cfg.SMTP), registro)
	if err != nil {
		return err
	}
	repositorioUsuarios := repositorios.NuevoRepositorioUsuarios(pool)
	repositorioAdmin := repositorios.NuevoRepositorioAdmin(pool)

	servicioCatalogo := servicios.NuevoServicioCatalogo(repositorios.NuevoRepositorioCatalogo(pool))
	servicioAutenticacion, err := servicios.NuevoServicioAutenticacion(
		repositorioUsuarios, gestorTokens, registro)
	if err != nil {
		return err
	}

	enrutador := rutas.Configurar(rutas.Dependencias{
		Registro:      registro,
		EsProduccion:  cfg.EsProduccion(),
		OrigenesCORS:  cfg.OrigenesCORS,
		Proxies:       cfg.Proxies,
		Limitador:     middleware.NuevoLimitadorPeticiones(ctx, pool, registro, "general", cfg.LimitePorMinuto, cfg.LimiteRafaga),
		LimitadorAuth: middleware.NuevoLimitadorPeticiones(ctx, pool, registro, "auth", cfg.LimiteAuth, cfg.RafagaAuth),
		Tokens:        gestorTokens,
		Salud:         controladores.NuevoControladorSalud(pool),
		Catalogo:      controladores.NuevoControladorCatalogo(servicioCatalogo, registro),
		Autenticacion: controladores.NuevoControladorAutenticacion(servicioAutenticacion, registro),
		Favoritos: controladores.NuevoControladorFavoritos(
			servicios.NuevoServicioFavoritos(repositorios.NuevoRepositorioFavoritos(pool)), registro),
		Listas: controladores.NuevoControladorListas(
			servicios.NuevoServicioListas(repositorios.NuevoRepositorioListas(pool)), registro),
		Recuperacion: controladores.NuevoControladorRecuperacion(
			servicios.NuevoServicioRecuperacion(repositorioUsuarios, enviador, cfg.URLFrontend, registro), registro),
		Alertas: controladores.NuevoControladorAlertas(
			servicios.NuevoServicioAlertas(repositorios.NuevoRepositorioAlertas(pool), enviador, registro), registro),
		Admin: controladores.NuevoControladorAdmin(servicios.NuevoServicioAdmin(repositorioAdmin), registro),
		Roles: repositorioAdmin,
	})

	servidor := &http.Server{
		Addr:              ":" + cfg.Puerto,
		Handler:           enrutador,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.TiempoLectura,
		WriteTimeout:      cfg.TiempoEscritura,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
	}

	errores := make(chan error, 1)
	go func() {
		registro.Info("servidor iniciado", "puerto", cfg.Puerto, "entorno", cfg.Entorno)
		if err := servidor.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errores <- err
		}
	}()

	select {
	case err := <-errores:
		return err
	case <-ctx.Done():
	}

	registro.Info("apagando servidor de forma ordenada")
	ctxApagado, cancelar := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelar()

	return servidor.Shutdown(ctxApagado)
}
