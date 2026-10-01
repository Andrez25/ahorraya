package rutas

import (
	"log/slog"
	"net/http"

	"github.com/Andrez25/ahorraya/internal/controladores"
	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/gin-gonic/gin"
)

type Dependencias struct {
	Registro     *slog.Logger
	EsProduccion bool
	Salud        *controladores.ControladorSalud
}

func Configurar(dep Dependencias) *gin.Engine {
	if dep.EsProduccion {
		gin.SetMode(gin.ReleaseMode)
	}

	enrutador := gin.New()
	_ = enrutador.SetTrustedProxies(nil)

	enrutador.Use(
		gin.Recovery(),
		middleware.IDPeticion(),
		middleware.RegistroPeticiones(dep.Registro),
		middleware.CabecerasSeguridad(dep.EsProduccion),
	)

	enrutador.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "recurso no encontrado"})
	})

	v1 := enrutador.Group("/api/v1")
	v1.GET("/salud", dep.Salud.Verificar)

	return enrutador
}
