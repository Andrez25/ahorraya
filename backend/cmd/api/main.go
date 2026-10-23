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
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	tiempoLecturaCabeceras = 5 * time.Second
	tiempoInactividad      = 60 * time.Second
	tiempoApagado          = 10 * time.Second
	tamanoMaximoCabeceras  = 1 << 20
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

	dependencias, err := construirDependencias(ctx, cfg, pool, registro)
	if err != nil {
		return err
	}
	enrutador, err := rutas.Configurar(dependencias)
	if err != nil {
		return err
	}

	return servir(ctx, nuevoServidor(cfg, enrutador), cfg, registro)
}

func construirDependencias(ctx context.Context, cfg *config.Config, pool *pgxpool.Pool, registro *slog.Logger) (rutas.Dependencias, error) {
	gestorTokens, err := seguridad.NuevoGestorTokens(cfg.JWTSecreto, cfg.DuracionAcceso, cfg.DuracionSesion)
	if err != nil {
		return rutas.Dependencias{}, err
	}
	enviador, err := correo.NuevoEnviador(correo.ConfigSMTP(cfg.SMTP), registro)
	if err != nil {
		return rutas.Dependencias{}, err
	}

	repositorioUsuarios := repositorios.NuevoRepositorioUsuarios(pool)
	repositorioAdmin := repositorios.NuevoRepositorioAdmin(pool)

	servicioAutenticacion, err := servicios.NuevoServicioAutenticacion(repositorioUsuarios, gestorTokens, registro)
	if err != nil {
		return rutas.Dependencias{}, err
	}
	servicioCatalogo := servicios.NuevoServicioCatalogo(repositorios.NuevoRepositorioCatalogo(pool))
	servicioFavoritos := servicios.NuevoServicioFavoritos(repositorios.NuevoRepositorioFavoritos(pool))
	servicioListas := servicios.NuevoServicioListas(repositorios.NuevoRepositorioListas(pool))
	servicioRecuperacion := servicios.NuevoServicioRecuperacion(repositorioUsuarios, enviador, cfg.URLFrontend, registro)
	servicioAlertas := servicios.NuevoServicioAlertas(repositorios.NuevoRepositorioAlertas(pool), enviador, registro)

	return rutas.Dependencias{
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
		Favoritos:     controladores.NuevoControladorFavoritos(servicioFavoritos, registro),
		Listas:        controladores.NuevoControladorListas(servicioListas, registro),
		Recuperacion:  controladores.NuevoControladorRecuperacion(servicioRecuperacion, registro),
		Alertas:       controladores.NuevoControladorAlertas(servicioAlertas, registro),
		Admin:         controladores.NuevoControladorAdmin(servicios.NuevoServicioAdmin(repositorioAdmin), registro),
		Roles:         repositorioAdmin,
	}, nil
}

func nuevoServidor(cfg *config.Config, manejador http.Handler) *http.Server {
	return &http.Server{
		Addr:              ":" + cfg.Puerto,
		Handler:           manejador,
		ReadHeaderTimeout: tiempoLecturaCabeceras,
		ReadTimeout:       cfg.TiempoLectura,
		WriteTimeout:      cfg.TiempoEscritura,
		IdleTimeout:       tiempoInactividad,
		MaxHeaderBytes:    tamanoMaximoCabeceras,
	}
}

func servir(ctx context.Context, servidor *http.Server, cfg *config.Config, registro *slog.Logger) error {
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
	ctxApagado, cancelar := context.WithTimeout(context.Background(), tiempoApagado)
	defer cancelar()

	return servidor.Shutdown(ctxApagado)
}
