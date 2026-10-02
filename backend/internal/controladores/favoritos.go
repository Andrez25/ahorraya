package controladores

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/Andrez25/ahorraya/internal/servicios"
	"github.com/gin-gonic/gin"
)

type ControladorFavoritos struct {
	servicio *servicios.ServicioFavoritos
	registro *slog.Logger
}

func NuevoControladorFavoritos(servicio *servicios.ServicioFavoritos, registro *slog.Logger) *ControladorFavoritos {
	return &ControladorFavoritos{servicio: servicio, registro: registro}
}

type solicitudFavorito struct {
	ProductoID int64 `json:"producto_id"`
}

func (c *ControladorFavoritos) Listar(ctx *gin.Context) {
	favoritos, paginacion, err := c.servicio.Listar(ctx.Request.Context(), middleware.UsuarioID(ctx),
		enteroDeConsulta(ctx, "pagina"), enteroDeConsulta(ctx, "tamano"))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": favoritos, "paginacion": paginacion})
}

func (c *ControladorFavoritos) Agregar(ctx *gin.Context) {
	var solicitud solicitudFavorito
	if !leerJSON(ctx, &solicitud) {
		return
	}

	creado, err := c.servicio.Agregar(ctx.Request.Context(), middleware.UsuarioID(ctx), solicitud.ProductoID)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}

	if creado {
		ctx.JSON(http.StatusCreated, gin.H{"mensaje": "producto agregado a favoritos"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"mensaje": "el producto ya estaba en tus favoritos"})
}

func (c *ControladorFavoritos) Quitar(ctx *gin.Context) {
	productoID, err := strconv.ParseInt(ctx.Param("producto_id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el id del producto debe ser un número"})
		return
	}

	if err := c.servicio.Quitar(ctx.Request.Context(), middleware.UsuarioID(ctx), productoID); err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}
