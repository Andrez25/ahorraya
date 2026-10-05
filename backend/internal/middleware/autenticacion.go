package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/Andrez25/ahorraya/internal/modelos"
	"github.com/gin-gonic/gin"
)

const (
	ClaveUsuarioID = "usuario_id"
	ClaveRol       = "rol"
)

type ValidadorTokens interface {
	ValidarAcceso(token string) (int64, string, error)
}

func RequiereAutenticacion(validador ValidadorTokens) gin.HandlerFunc {
	return func(c *gin.Context) {
		token, tieneBearer := strings.CutPrefix(c.GetHeader("Authorization"), "Bearer ")
		if !tieneBearer || strings.TrimSpace(token) == "" {
			c.Header("WWW-Authenticate", `Bearer realm="ahorraya"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "debes iniciar sesión para usar esta función"})
			return
		}

		usuarioID, rol, err := validador.ValidarAcceso(strings.TrimSpace(token))
		if err != nil {
			c.Header("WWW-Authenticate", `Bearer realm="ahorraya", error="invalid_token"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "sesión inválida o vencida"})
			return
		}

		c.Set(ClaveUsuarioID, usuarioID)
		c.Set(ClaveRol, rol)
		c.Next()
	}
}

func RequiereRol(rol string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString(ClaveRol) != rol {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "no tienes permiso para realizar esta acción"})
			return
		}
		c.Next()
	}
}

func UsuarioID(c *gin.Context) int64 {
	return c.GetInt64(ClaveUsuarioID)
}

type VerificadorRol interface {
	RolDe(ctx context.Context, usuarioID int64) (string, error)
}

func RequiereAdministrador(verificador VerificadorRol) gin.HandlerFunc {
	return func(c *gin.Context) {
		rol, err := verificador.RolDe(c.Request.Context(), UsuarioID(c))
		if err != nil && !errors.Is(err, modelos.ErrRegistroNoEncontrado) {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}
		if rol != modelos.RolAdministrador {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "esta función es solo para administradores"})
			return
		}
		c.Next()
	}
}

func RequiereCuentaVigente(verificador VerificadorRol) gin.HandlerFunc {
	return func(c *gin.Context) {
		rol, err := verificador.RolDe(c.Request.Context(), UsuarioID(c))
		if errors.Is(err, modelos.ErrRegistroNoEncontrado) {
			c.Header("WWW-Authenticate", `Bearer realm="ahorraya", error="invalid_token"`)
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "sesión inválida o vencida"})
			return
		}
		if err != nil {
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "error interno del servidor"})
			return
		}

		c.Set(ClaveRol, rol)
		c.Next()
	}
}
