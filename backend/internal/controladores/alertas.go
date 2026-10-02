package controladores

import (
	"log/slog"
	"net/http"

	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/Andrez25/ahorraya/internal/servicios"
	"github.com/gin-gonic/gin"
)

type ControladorAlertas struct {
	servicio *servicios.ServicioAlertas
	registro *slog.Logger
}

func NuevoControladorAlertas(servicio *servicios.ServicioAlertas, registro *slog.Logger) *ControladorAlertas {
	return &ControladorAlertas{servicio: servicio, registro: registro}
}

type solicitudAlerta struct {
	ProductoID     int64  `json:"producto_id"`
	PrecioObjetivo *int64 `json:"precio_objetivo"`
}

func (c *ControladorAlertas) Listar(ctx *gin.Context) {
	alertas, err := c.servicio.Listar(ctx.Request.Context(), middleware.UsuarioID(ctx))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": alertas})
}

func (c *ControladorAlertas) Guardar(ctx *gin.Context) {
	var solicitud solicitudAlerta
	if !leerJSON(ctx, &solicitud) {
		return
	}

	creada, err := c.servicio.Guardar(ctx.Request.Context(), middleware.UsuarioID(ctx), solicitud.ProductoID, solicitud.PrecioObjetivo)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	if creada {
		ctx.JSON(http.StatusCreated, gin.H{"mensaje": "alerta activada, te avisaremos por correo cuando baje el precio"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"mensaje": "alerta actualizada"})
}

func (c *ControladorAlertas) Quitar(ctx *gin.Context) {
	productoID, ok := idDeRuta(ctx, "producto_id")
	if !ok {
		return
	}

	if err := c.servicio.Quitar(ctx.Request.Context(), middleware.UsuarioID(ctx), productoID); err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}
