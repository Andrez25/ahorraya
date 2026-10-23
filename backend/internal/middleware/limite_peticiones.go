package middleware

import (
	"context"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

const intervaloLimpieza = 10 * time.Minute

type LimitadorPeticiones struct {
	pool      *pgxpool.Pool
	nombre    string
	tasa      float64
	capacidad float64
	reintento string
	registro  *slog.Logger
}

func NuevoLimitadorPeticiones(ctx context.Context, pool *pgxpool.Pool, registro *slog.Logger, nombre string, peticionesPorMinuto, rafaga int) *LimitadorPeticiones {
	tasa := float64(peticionesPorMinuto) / 60
	limitador := &LimitadorPeticiones{
		pool:      pool,
		nombre:    nombre,
		tasa:      tasa,
		capacidad: float64(rafaga),
		reintento: strconv.Itoa(int(math.Ceil(1 / tasa))),
		registro:  registro,
	}
	go limitador.limpiarPeriodicamente(ctx)
	return limitador
}

func (l *LimitadorPeticiones) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		permitido, restantes, err := l.consumirCubeta(c.Request.Context(), l.nombre+":"+c.ClientIP())
		if err != nil {
			l.permitirSinLimite(c, err)
			return
		}
		if !permitido {
			l.rechazar(c)
			return
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(int(l.capacidad)))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(int(restantes)))
		c.Next()
	}
}

func (l *LimitadorPeticiones) consumirCubeta(ctx context.Context, clave string) (bool, float64, error) {
	var permitido bool
	var restantes float64
	err := l.pool.QueryRow(ctx,
		`SELECT permitido, restantes FROM limitar_peticion($1, $2, $3)`,
		clave, l.tasa, l.capacidad,
	).Scan(&permitido, &restantes)
	return permitido, restantes, err
}

func (l *LimitadorPeticiones) permitirSinLimite(c *gin.Context, err error) {
	l.registro.Error("no se pudo evaluar el límite de peticiones, se permite por defecto", "error", err)
	c.Next()
}

func (l *LimitadorPeticiones) rechazar(c *gin.Context) {
	c.Header("Retry-After", l.reintento)
	c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
		"error": "demasiadas peticiones, intenta de nuevo en unos segundos",
	})
}

func (l *LimitadorPeticiones) limpiarPeriodicamente(ctx context.Context) {
	temporizador := time.NewTicker(intervaloLimpieza)
	defer temporizador.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-temporizador.C:
			_, err := l.pool.Exec(ctx,
				`DELETE FROM limites_peticiones WHERE actualizado_en < NOW() - make_interval(secs => $1)`,
				intervaloLimpieza.Seconds())
			if err != nil {
				l.registro.Error("no se pudo limpiar la tabla de límite de peticiones", "error", err)
			}
		}
	}
}
