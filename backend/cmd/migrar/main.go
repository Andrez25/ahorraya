package main

import (
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/Andrez25/ahorraya/internal/config"
	"github.com/Andrez25/ahorraya/migraciones"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

func main() {
	direccion := flag.String("direccion", "arriba", "arriba | abajo")
	forzar := flag.Int("forzar", -1, "marca esta versión como aplicada y limpia el estado sucio, sin ejecutar SQL")
	flag.Parse()

	if err := ejecutar(*direccion, *forzar); err != nil {
		slog.Error("migración fallida", "error", err)
		os.Exit(1)
	}
}

func ejecutar(direccion string, forzar int) error {
	cfg, err := config.Cargar()
	if err != nil {
		return err
	}

	fuente, err := iofs.New(migraciones.Archivos, ".")
	if err != nil {
		return fmt.Errorf("no se pudieron leer las migraciones: %w", err)
	}

	migrador, err := migrate.NewWithSourceInstance("iofs", fuente, urlMigracion(cfg.URLBaseDatos))
	if err != nil {
		return fmt.Errorf("no se pudo iniciar el migrador: %w", err)
	}
	defer migrador.Close()

	if forzar >= 0 {
		if err := migrador.Force(forzar); err != nil {
			return fmt.Errorf("no se pudo forzar la versión %d: %w", forzar, err)
		}
		slog.Info("versión forzada", "version", forzar)
		return nil
	}

	switch direccion {
	case "arriba":
		err = migrador.Up()
	case "abajo":
		err = migrador.Steps(-1)
	default:
		return fmt.Errorf("dirección inválida: %s", direccion)
	}

	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	version, sucia, err := migrador.Version()
	if err != nil && !errors.Is(err, migrate.ErrNilVersion) {
		return fmt.Errorf("no se pudo leer la versión aplicada: %w", err)
	}
	slog.Info("migraciones aplicadas", "version", version, "sucia", sucia)
	return nil
}

func urlMigracion(url string) string {
	for _, prefijo := range []string{"postgresql://", "postgres://"} {
		if strings.HasPrefix(url, prefijo) {
			return "pgx5://" + strings.TrimPrefix(url, prefijo)
		}
	}
	return url
}
