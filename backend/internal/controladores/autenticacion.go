package controladores

import (
	"log/slog"
	"net/http"

	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/Andrez25/ahorraya/internal/servicios"
	"github.com/gin-gonic/gin"
)

type ControladorAutenticacion struct {
	servicio *servicios.ServicioAutenticacion
	registro *slog.Logger
}

func NuevoControladorAutenticacion(servicio *servicios.ServicioAutenticacion, registro *slog.Logger) *ControladorAutenticacion {
	return &ControladorAutenticacion{servicio: servicio, registro: registro}
}

type solicitudRegistro struct {
	Nombre          string `json:"nombre"`
	Correo          string `json:"correo"`
	Contrasena      string `json:"contrasena"`
	AceptaPolitica  bool   `json:"acepta_politica"`
	VersionPolitica string `json:"version_politica"`
}

type solicitudEliminarCuenta struct {
	Contrasena string `json:"contrasena"`
}

type solicitudInicioSesion struct {
	Correo     string `json:"correo"`
	Contrasena string `json:"contrasena"`
}

type solicitudToken struct {
	TokenRenovacion string `json:"token_renovacion"`
}

type solicitudPerfil struct {
	Nombre string `json:"nombre"`
}

type solicitudCambioContrasena struct {
	ContrasenaActual string `json:"contrasena_actual"`
	ContrasenaNueva  string `json:"contrasena_nueva"`
}

func (c *ControladorAutenticacion) Registrar(ctx *gin.Context) {
	var solicitud solicitudRegistro
	if !leerJSON(ctx, &solicitud) {
		return
	}

	datos := servicios.DatosRegistro{
		Nombre:          solicitud.Nombre,
		Correo:          solicitud.Correo,
		Contrasena:      solicitud.Contrasena,
		AceptaPolitica:  solicitud.AceptaPolitica,
		VersionPolitica: solicitud.VersionPolitica,
	}
	sesion, err := c.servicio.Registrar(ctx.Request.Context(), datos, datosCliente(ctx))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusCreated, gin.H{"datos": sesion})
}

func (c *ControladorAutenticacion) IniciarSesion(ctx *gin.Context) {
	var solicitud solicitudInicioSesion
	if !leerJSON(ctx, &solicitud) {
		return
	}

	sesion, err := c.servicio.IniciarSesion(ctx.Request.Context(), solicitud.Correo, solicitud.Contrasena, datosCliente(ctx))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": sesion})
}

func (c *ControladorAutenticacion) Renovar(ctx *gin.Context) {
	var solicitud solicitudToken
	if !leerJSON(ctx, &solicitud) {
		return
	}

	sesion, err := c.servicio.Renovar(ctx.Request.Context(), solicitud.TokenRenovacion, datosCliente(ctx))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": sesion})
}

func (c *ControladorAutenticacion) CerrarSesion(ctx *gin.Context) {
	var solicitud solicitudToken
	if !leerJSON(ctx, &solicitud) {
		return
	}

	if err := c.servicio.CerrarSesion(ctx.Request.Context(), solicitud.TokenRenovacion); err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}

func (c *ControladorAutenticacion) Perfil(ctx *gin.Context) {
	perfil, err := c.servicio.Perfil(ctx.Request.Context(), middleware.UsuarioID(ctx))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": perfil})
}

func (c *ControladorAutenticacion) ActualizarPerfil(ctx *gin.Context) {
	var solicitud solicitudPerfil
	if !leerJSON(ctx, &solicitud) {
		return
	}

	perfil, err := c.servicio.ActualizarPerfil(ctx.Request.Context(), middleware.UsuarioID(ctx), solicitud.Nombre)
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": perfil})
}

func (c *ControladorAutenticacion) CambiarContrasena(ctx *gin.Context) {
	var solicitud solicitudCambioContrasena
	if !leerJSON(ctx, &solicitud) {
		return
	}

	sesion, err := c.servicio.CambiarContrasena(ctx.Request.Context(), middleware.UsuarioID(ctx),
		solicitud.ContrasenaActual, solicitud.ContrasenaNueva, datosCliente(ctx))
	if err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"datos": sesion})
}

func datosCliente(ctx *gin.Context) servicios.DatosCliente {
	return servicios.DatosCliente{
		Agente: ctx.Request.UserAgent(),
		IP:     ctx.ClientIP(),
	}
}

func (c *ControladorAutenticacion) EliminarCuenta(ctx *gin.Context) {
	var solicitud solicitudEliminarCuenta
	if !leerJSON(ctx, &solicitud) {
		return
	}

	if err := c.servicio.EliminarCuenta(ctx.Request.Context(), middleware.UsuarioID(ctx), solicitud.Contrasena); err != nil {
		responderError(ctx, c.registro, err)
		return
	}
	ctx.Status(http.StatusNoContent)
}
