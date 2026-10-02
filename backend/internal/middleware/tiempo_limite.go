package middleware

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
)

func TiempoLimite(duracion time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancelar := context.WithTimeout(c.Request.Context(), duracion)
		defer cancelar()

		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}
