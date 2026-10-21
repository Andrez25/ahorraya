package controladores

import (
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/Andrez25/ahorraya/internal/servicios"
	"github.com/gin-gonic/gin"
)

func responderError(ctx *gin.Context, registro *slog.Logger, err error) {
	switch {
	case errors.Is(err, servicios.ErrParametroInvalido):
		mensaje := strings.TrimPrefix(err.Error(), servicios.ErrParametroInvalido.Error()+": ")
		ctx.JSON(http.StatusBadRequest, gin.H{"error": mensaje})
	case errors.Is(err, servicios.ErrCredencialesInvalidas), errors.Is(err, servicios.ErrSesionInvalida):
		ctx.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
	case errors.Is(err, servicios.ErrNoEncontrado):
		mensaje := strings.TrimPrefix(err.Error(), servicios.ErrNoEncontrado.Error()+": ")
		ctx.JSON(http.StatusNotFound, gin.H{"error": mensaje})
	case errors.Is(err, servicios.ErrCorreoRegistrado):
		ctx.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	case errors.Is(err, servicios.ErrConflicto):
		mensaje := strings.TrimPrefix(err.Error(), servicios.ErrConflicto.Error()+": ")
		ctx.JSON(http.StatusConflict, gin.H{"error": mensaje})
	case errors.Is(err, servicios.ErrCuentaBloqueada):
		ctx.JSON(http.StatusTooManyRequests, gin.H{"error": err.Error()})
	default:
		registro.Error("error interno",
			"id", ctx.GetString(middleware.ClaveIDPeticion),
			"ruta", ctx.FullPath(),
			"error", err,
		)
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
	}
}

func leerJSON(ctx *gin.Context, destino any) bool {
	if err := ctx.ShouldBindJSON(destino); err != nil {
		var excedido *http.MaxBytesError
		if errors.As(err, &excedido) {
			ctx.JSON(http.StatusRequestEntityTooLarge, gin.H{"error": "el cuerpo de la petición es demasiado grande"})
			return false
		}
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "el cuerpo de la petición debe ser un JSON válido"})
		return false
	}
	return true
}
