package middleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

func RegistroPeticiones(registro *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		inicio := time.Now()
		c.Next()

		estado := c.Writer.Status()
		nivel := slog.LevelInfo
		if estado >= 500 {
			nivel = slog.LevelError
		} else if estado >= 400 {
			nivel = slog.LevelWarn
		}

		registro.Log(c.Request.Context(), nivel, "peticion",
			"id", c.GetString(ClaveIDPeticion),
			"metodo", c.Request.Method,
			"ruta", c.FullPath(),
			"estado", estado,
			"duracion_ms", time.Since(inicio).Milliseconds(),
			"ip", c.ClientIP(),
		)
	}
}
