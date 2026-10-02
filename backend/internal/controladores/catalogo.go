package controladores

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Andrez25/ahorraya/internal/servicios"
	"github.com/gin-gonic/gin"
)

type ControladorCatalogo struct {
	servicio *servicios.ServicioCatalogo
	registro *slog.Logger
}

func NuevoControladorCatalogo(servicio *servicios.ServicioCatalogo, registro *slog.Logger) *ControladorCatalogo {
	return &ControladorCatalogo{servicio: servicio, registro: registro}
}

func (c *ControladorCatalogo) Buscar(ctx *gin.Context) {
	productos, paginacion, err := c.servicio.Buscar(ctx.Request.Context(), servicios.ParametrosBusqueda{
		Consulta: ctx.Query("q"),
		Tienda:   ctx.Query("tienda"),
		Unidad:   ctx.Query("unidad"),
		Orden:    ctx.Query("orden"),
		Pagina:   enteroDeConsulta(ctx, "pagina"),
		Tamano:   enteroDeConsulta(ctx, "tamano"),
	})
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": productos, "paginacion": paginacion})
}

func (c *ControladorCatalogo) Comparar(ctx *gin.Context) {
	grupos, paginacion, err := c.servicio.Comparar(ctx.Request.Context(), servicios.ParametrosComparacion{
		Consulta:      ctx.Query("q"),
		MinimoTiendas: enteroDeConsulta(ctx, "minimo_tiendas"),
		Pagina:        enteroDeConsulta(ctx, "pagina"),
		Tamano:        enteroDeConsulta(ctx, "tamano"),
	})
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": grupos, "paginacion": paginacion})
}

func (c *ControladorCatalogo) Historial(ctx *gin.Context) {
	id, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el id del producto debe ser un número"})
		return
	}

	puntos, err := c.servicio.Historial(ctx.Request.Context(), id, enteroDeConsulta(ctx, "dias"))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": puntos})
}

func (c *ControladorCatalogo) Tiendas(ctx *gin.Context) {
	tiendas, err := c.servicio.Tiendas(ctx.Request.Context())
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": tiendas})
}

func enteroDeConsulta(ctx *gin.Context, clave string) int {
	valor, err := strconv.Atoi(ctx.Query(clave))
	if err != nil {
		return 0
	}
	return valor
}
