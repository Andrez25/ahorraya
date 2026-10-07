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

// LimitadorPeticiones implementa una cubeta de tokens (token bucket) respaldada
// en Postgres (tabla limites_peticiones + función limitar_peticion, ver
// migración 000017) en vez de un mapa en memoria. Esto hace que el límite por
// IP sea efectivo incluso con varias réplicas de la API detrás de un balanceador:
// un mapa en memoria por instancia permitiría N veces el límite configurado al
// escalar horizontalmente a N réplicas.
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
		clave := l.nombre + ":" + c.ClientIP()

		var permitido bool
		var restantes float64
		err := l.pool.QueryRow(c.Request.Context(),
			`SELECT permitido, restantes FROM limitar_peticion($1, $2, $3)`,
			clave, l.tasa, l.capacidad,
		).Scan(&permitido, &restantes)
		if err != nil {
			// Si Postgres no responde, no se tumba la API entera por una
			// dependencia del limitador: se deja pasar la petición y se registra.
			l.registro.Error("no se pudo evaluar el límite de peticiones, se permite por defecto", "error", err)
			c.Next()
			return
		}

		if !permitido {
			c.Header("Retry-After", l.reintento)
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "demasiadas peticiones, intenta de nuevo en unos segundos",
			})
			return
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(int(l.capacidad)))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(int(restantes)))
		c.Next()
	}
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
