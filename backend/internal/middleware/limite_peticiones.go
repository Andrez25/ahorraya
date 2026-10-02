package middleware

import (
	"context"
	"math"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/time/rate"
)

const expiracionVisitante = 10 * time.Minute

type visitante struct {
	limitador *rate.Limiter
	ultimaVez time.Time
}

type LimitadorPeticiones struct {
	mutex      sync.Mutex
	visitantes map[string]*visitante
	tasa       rate.Limit
	rafaga     int
	reintento  string
}

func NuevoLimitadorPeticiones(ctx context.Context, peticionesPorMinuto, rafaga int) *LimitadorPeticiones {
	tasa := rate.Limit(float64(peticionesPorMinuto) / 60)
	limitador := &LimitadorPeticiones{
		visitantes: make(map[string]*visitante),
		tasa:       tasa,
		rafaga:     rafaga,
		reintento:  strconv.Itoa(int(math.Ceil(1 / float64(tasa)))),
	}
	go limitador.limpiarPeriodicamente(ctx)
	return limitador
}

func (l *LimitadorPeticiones) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		limitador := l.obtener(c.ClientIP())

		if !limitador.Allow() {
			c.Header("Retry-After", l.reintento)
			c.AbortWithStatusJSON(http.StatusTooManyRequests, gin.H{
				"error": "demasiadas peticiones, intenta de nuevo en unos segundos",
			})
			return
		}

		c.Header("X-RateLimit-Limit", strconv.Itoa(l.rafaga))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(int(limitador.Tokens())))
		c.Next()
	}
}

func (l *LimitadorPeticiones) obtener(ip string) *rate.Limiter {
	l.mutex.Lock()
	defer l.mutex.Unlock()

	registro, existe := l.visitantes[ip]
	if !existe {
		registro = &visitante{limitador: rate.NewLimiter(l.tasa, l.rafaga)}
		l.visitantes[ip] = registro
	}
	registro.ultimaVez = time.Now()
	return registro.limitador
}

func (l *LimitadorPeticiones) limpiarPeriodicamente(ctx context.Context) {
	temporizador := time.NewTicker(time.Minute)
	defer temporizador.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-temporizador.C:
			l.mutex.Lock()
			for ip, registro := range l.visitantes {
				if time.Since(registro.ultimaVez) > expiracionVisitante {
					delete(l.visitantes, ip)
				}
			}
			l.mutex.Unlock()
		}
	}
}
