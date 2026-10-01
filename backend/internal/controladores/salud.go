package controladores

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type VerificadorConexion interface {
	Ping(ctx context.Context) error
}

type ControladorSalud struct {
	baseDatos VerificadorConexion
}

func NuevoControladorSalud(baseDatos VerificadorConexion) *ControladorSalud {
	return &ControladorSalud{baseDatos: baseDatos}
}

func (c *ControladorSalud) Verificar(ctx *gin.Context) {
	contexto, cancelar := context.WithTimeout(ctx.Request.Context(), 2*time.Second)
	defer cancelar()

	estado, estadoBaseDatos, codigo := "ok", "ok", http.StatusOK
	if err := c.baseDatos.Ping(contexto); err != nil {
		estado, estadoBaseDatos, codigo = "degradado", "sin_conexion", http.StatusServiceUnavailable
	}

	ctx.JSON(codigo, gin.H{
		"estado":     estado,
		"servicio":   "ahorraya-api",
		"base_datos": estadoBaseDatos,
		"hora":       time.Now().UTC().Format(time.RFC3339),
	})
}
