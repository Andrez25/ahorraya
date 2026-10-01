package basedatos

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Conectar(ctx context.Context, url string, maxConexiones int32) (*pgxpool.Pool, error) {
	configuracion, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("configuración de base de datos inválida: %w", err)
	}

	configuracion.MaxConns = maxConexiones
	configuracion.MinConns = 2
	configuracion.MaxConnLifetime = time.Hour
	configuracion.MaxConnIdleTime = 5 * time.Minute
	configuracion.HealthCheckPeriod = time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, configuracion)
	if err != nil {
		return nil, fmt.Errorf("no se pudo crear el pool de conexiones: %w", err)
	}

	ctxPing, cancelar := context.WithTimeout(ctx, 5*time.Second)
	defer cancelar()

	if err := pool.Ping(ctxPing); err != nil {
		pool.Close()
		return nil, fmt.Errorf("no se pudo conectar a la base de datos: %w", err)
	}

	return pool, nil
}
