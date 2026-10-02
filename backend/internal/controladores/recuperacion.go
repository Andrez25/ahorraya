package controladores

import (
	"log/slog"
	"net/http"

	"github.com/Andrez25/ahorraya/internal/servicios"
	"github.com/gin-gonic/gin"
)

type ControladorRecuperacion struct {
	servicio *servicios.ServicioRecuperacion
	registro *slog.Logger
}

func NuevoControladorRecuperacion(servicio *servicios.ServicioRecuperacion, registro *slog.Logger) *ControladorRecuperacion {
	return &ControladorRecuperacion{servicio: servicio, registro: registro}
}

type solicitudRecuperacion struct {
	Correo string `json:"correo"`
}

type solicitudRestablecer struct {
	Token           string `json:"token"`
	ContrasenaNueva string `json:"contrasena_nueva"`
}

func (c *ControladorRecuperacion) Solicitar(ctx *gin.Context) {
	var solicitud solicitudRecuperacion
	if !leerJSON(ctx, &solicitud) {
		return
	}

	if err := c.servicio.Solicitar(ctx.Request.Context(), solicitud.Correo); err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusAccepted, gin.H{
		"mensaje": "si el correo está registrado, te enviaremos un enlace para restablecer tu contraseña",
	})
}

func (c *ControladorRecuperacion) Restablecer(ctx *gin.Context) {
	var solicitud solicitudRestablecer
	if !leerJSON(ctx, &solicitud) {
		return
	}

	if err := c.servicio.Restablecer(ctx.Request.Context(), solicitud.Token, solicitud.ContrasenaNueva); err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"mensaje": "contraseña actualizada, ya puedes iniciar sesión"})
}
