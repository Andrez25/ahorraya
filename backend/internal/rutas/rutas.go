package rutas

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/Andrez25/ahorraya/internal/controladores"
	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/gin-gonic/gin"
)

type Dependencias struct {
	Registro     *slog.Logger
	EsProduccion bool
	OrigenesCORS []string
	Proxies      []string
	Limitador    *middleware.LimitadorPeticiones
	Salud        *controladores.ControladorSalud
	Catalogo     *controladores.ControladorCatalogo
}

func Configurar(dep Dependencias) *gin.Engine {
	if dep.EsProduccion {
		gin.SetMode(gin.ReleaseMode)
	}

	enrutador := gin.New()
	if len(dep.Proxies) > 0 {
		_ = enrutador.SetTrustedProxies(dep.Proxies)
	} else {
		_ = enrutador.SetTrustedProxies(nil)
	}

	enrutador.Use(
		gin.Recovery(),
		middleware.IDPeticion(),
		middleware.RegistroPeticiones(dep.Registro),
		middleware.CabecerasSeguridad(dep.EsProduccion),
		middleware.CORS(dep.OrigenesCORS),
		middleware.TiempoLimite(5*time.Second),
	)

	enrutador.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "recurso no encontrado"})
	})

	v1 := enrutador.Group("/api/v1")
	v1.GET("/salud", dep.Salud.Verificar)

	publico := v1.Group("")
	publico.Use(dep.Limitador.Middleware())
	publico.GET("/tiendas", dep.Catalogo.Tiendas)
	publico.GET("/productos", dep.Catalogo.Buscar)
	publico.GET("/productos/:id/historial", dep.Catalogo.Historial)
	publico.GET("/comparar", dep.Catalogo.Comparar)

	return enrutador
}
