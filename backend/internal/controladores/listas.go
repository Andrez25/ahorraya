package controladores

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/Andrez25/ahorraya/internal/servicios"
	"github.com/gin-gonic/gin"
)

type ControladorListas struct {
	servicio *servicios.ServicioListas
	registro *slog.Logger
}

func NuevoControladorListas(servicio *servicios.ServicioListas, registro *slog.Logger) *ControladorListas {
	return &ControladorListas{servicio: servicio, registro: registro}
}

type solicitudLista struct {
	Nombre string `json:"nombre"`
}

type solicitudItem struct {
	ProductoID int64 `json:"producto_id"`
	Cantidad   int   `json:"cantidad"`
}

type solicitudCantidad struct {
	Cantidad int `json:"cantidad"`
}

func (c *ControladorListas) Listar(ctx *gin.Context) {
	listas, err := c.servicio.Listar(ctx.Request.Context(), middleware.UsuarioID(ctx))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": listas})
}

func (c *ControladorListas) Crear(ctx *gin.Context) {
	var solicitud solicitudLista
	if !leerJSON(ctx, &solicitud) {
		return
	}

	lista, err := c.servicio.Crear(ctx.Request.Context(), middleware.UsuarioID(ctx), solicitud.Nombre)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"datos": lista})
}

func (c *ControladorListas) Detalle(ctx *gin.Context) {
	listaID, ok := idDeRuta(ctx, "lista_id")
	if !ok {
		return
	}

	detalle, err := c.servicio.Detalle(ctx.Request.Context(), middleware.UsuarioID(ctx), listaID)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": detalle})
}

func (c *ControladorListas) Renombrar(ctx *gin.Context) {
	listaID, ok := idDeRuta(ctx, "lista_id")
	if !ok {
		return
	}
	var solicitud solicitudLista
	if !leerJSON(ctx, &solicitud) {
		return
	}

	lista, err := c.servicio.Renombrar(ctx.Request.Context(), middleware.UsuarioID(ctx), listaID, solicitud.Nombre)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": lista})
}

func (c *ControladorListas) Eliminar(ctx *gin.Context) {
	listaID, ok := idDeRuta(ctx, "lista_id")
	if !ok {
		return
	}

	if err := c.servicio.Eliminar(ctx.Request.Context(), middleware.UsuarioID(ctx), listaID); err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func (c *ControladorListas) AgregarItem(ctx *gin.Context) {
	listaID, ok := idDeRuta(ctx, "lista_id")
	if !ok {
		return
	}
	var solicitud solicitudItem
	if !leerJSON(ctx, &solicitud) {
		return
	}
	if solicitud.Cantidad == 0 {
		solicitud.Cantidad = 1
	}

	creado, err := c.servicio.GuardarItem(ctx.Request.Context(), middleware.UsuarioID(ctx), listaID, solicitud.ProductoID, solicitud.Cantidad)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	if creado {
		ctx.JSON(http.StatusCreated, gin.H{"mensaje": "producto agregado a la lista"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"mensaje": "cantidad actualizada"})
}

func (c *ControladorListas) ActualizarItem(ctx *gin.Context) {
	listaID, ok := idDeRuta(ctx, "lista_id")
	if !ok {
		return
	}
	productoID, ok := idDeRuta(ctx, "producto_id")
	if !ok {
		return
	}
	var solicitud solicitudCantidad
	if !leerJSON(ctx, &solicitud) {
		return
	}

	creado, err := c.servicio.GuardarItem(ctx.Request.Context(), middleware.UsuarioID(ctx), listaID, productoID, solicitud.Cantidad)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	if creado {
		ctx.JSON(http.StatusCreated, gin.H{"mensaje": "producto agregado a la lista"})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"mensaje": "cantidad actualizada"})
}

func (c *ControladorListas) QuitarItem(ctx *gin.Context) {
	listaID, ok := idDeRuta(ctx, "lista_id")
	if !ok {
		return
	}
	productoID, ok := idDeRuta(ctx, "producto_id")
	if !ok {
		return
	}

	if err := c.servicio.QuitarItem(ctx.Request.Context(), middleware.UsuarioID(ctx), listaID, productoID); err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func (c *ControladorListas) Comparar(ctx *gin.Context) {
	listaID, ok := idDeRuta(ctx, "lista_id")
	if !ok {
		return
	}

	comparacion, err := c.servicio.Comparar(ctx.Request.Context(), middleware.UsuarioID(ctx), listaID)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": comparacion})
}

func idDeRuta(ctx *gin.Context, parametro string) (int64, bool) {
	id, err := strconv.ParseInt(ctx.Param(parametro), 10, 64)
	if err != nil || id < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el " + parametro + " debe ser un número válido"})
		return 0, false
	}
	return id, true
}
