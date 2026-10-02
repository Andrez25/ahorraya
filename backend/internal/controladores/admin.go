package controladores

import (
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/Andrez25/ahorraya/internal/servicios"
	"github.com/gin-gonic/gin"
)

type ControladorAdmin struct {
	servicio *servicios.ServicioAdmin
	registro *slog.Logger
}

func NuevoControladorAdmin(servicio *servicios.ServicioAdmin, registro *slog.Logger) *ControladorAdmin {
	return &ControladorAdmin{servicio: servicio, registro: registro}
}

type solicitudTienda struct {
	Activa         *bool   `json:"activa"`
	PausaMs        *int32  `json:"pausa_ms"`
	LimiteBusqueda *int32  `json:"limite_busqueda"`
	CategoriaRaiz  *string `json:"categoria_raiz"`
	Excluidas      *string `json:"categorias_excluidas"`
}

type solicitudTermino struct {
	Termino string `json:"termino"`
}

type solicitudEstado struct {
	Activo *bool `json:"activo"`
}

type solicitudRol struct {
	Rol string `json:"rol"`
}

func (c *ControladorAdmin) Estadisticas(ctx *gin.Context) {
	estadisticas, err := c.servicio.Estadisticas(ctx.Request.Context())
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": estadisticas})
}

func (c *ControladorAdmin) Tiendas(ctx *gin.Context) {
	tiendas, err := c.servicio.Tiendas(ctx.Request.Context())
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": tiendas})
}

func (c *ControladorAdmin) ActualizarTienda(ctx *gin.Context) {
	var solicitud solicitudTienda
	if !leerJSON(ctx, &solicitud) {
		return
	}

	tienda, err := c.servicio.ActualizarTienda(ctx.Request.Context(), ctx.Param("codigo"), modelos.CambiosTienda(solicitud))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": tienda})
}

func (c *ControladorAdmin) Ejecuciones(ctx *gin.Context) {
	ejecuciones, paginacion, err := c.servicio.Ejecuciones(ctx.Request.Context(), ctx.Query("tienda"),
		enteroDeConsulta(ctx, "pagina"), enteroDeConsulta(ctx, "tamano"))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": ejecuciones, "paginacion": paginacion})
}

func (c *ControladorAdmin) Terminos(ctx *gin.Context) {
	terminos, err := c.servicio.Terminos(ctx.Request.Context())
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": terminos})
}

func (c *ControladorAdmin) CrearTermino(ctx *gin.Context) {
	var solicitud solicitudTermino
	if !leerJSON(ctx, &solicitud) {
		return
	}

	termino, err := c.servicio.CrearTermino(ctx.Request.Context(), solicitud.Termino)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"datos": termino})
}

func (c *ControladorAdmin) CambiarEstadoTermino(ctx *gin.Context) {
	id, ok := idTermino(ctx)
	if !ok {
		return
	}
	var solicitud solicitudEstado
	if !leerJSON(ctx, &solicitud) {
		return
	}
	if solicitud.Activo == nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "debes enviar el campo activo (true o false)"})
		return
	}

	termino, err := c.servicio.CambiarEstadoTermino(ctx.Request.Context(), id, *solicitud.Activo)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": termino})
}

func (c *ControladorAdmin) EliminarTermino(ctx *gin.Context) {
	id, ok := idTermino(ctx)
	if !ok {
		return
	}

	if err := c.servicio.EliminarTermino(ctx.Request.Context(), id); err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func (c *ControladorAdmin) SolicitarScraping(ctx *gin.Context) {
	id, err := c.servicio.SolicitarScraping(ctx.Request.Context(), middleware.UsuarioID(ctx))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusAccepted, gin.H{
		"mensaje":      "actualización de precios solicitada, el scraper la iniciará en menos de un minuto",
		"solicitud_id": id,
	})
}

func (c *ControladorAdmin) SolicitudesScraping(ctx *gin.Context) {
	solicitudes, err := c.servicio.SolicitudesScraping(ctx.Request.Context())
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": solicitudes})
}

func (c *ControladorAdmin) Usuarios(ctx *gin.Context) {
	usuarios, paginacion, err := c.servicio.Usuarios(ctx.Request.Context(), ctx.Query("q"),
		enteroDeConsulta(ctx, "pagina"), enteroDeConsulta(ctx, "tamano"))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": usuarios, "paginacion": paginacion})
}

func (c *ControladorAdmin) CambiarRol(ctx *gin.Context) {
	usuarioID, ok := idDeRuta(ctx, "usuario_id")
	if !ok {
		return
	}
	var solicitud solicitudRol
	if !leerJSON(ctx, &solicitud) {
		return
	}

	usuario, err := c.servicio.CambiarRol(ctx.Request.Context(), middleware.UsuarioID(ctx), usuarioID, solicitud.Rol)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": usuario})
}

func (c *ControladorAdmin) Desbloquear(ctx *gin.Context) {
	usuarioID, ok := idDeRuta(ctx, "usuario_id")
	if !ok {
		return
	}

	usuario, err := c.servicio.Desbloquear(ctx.Request.Context(), usuarioID)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": usuario})
}

func idTermino(ctx *gin.Context) (int32, bool) {
	id, err := strconv.ParseInt(ctx.Param("termino_id"), 10, 32)
	if err != nil || id < 1 {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el termino_id debe ser un número válido"})
		return 0, false
	}
	return int32(id), true
}
