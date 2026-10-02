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
	Salud        *controladores.ControladorSalud
	Catalogo     *controladores.ControladorCatalogo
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
		middleware.CORS(dep.OrigenesCORS),
		middleware.TiempoLimite(5*time.Second),
	)

	enrutador.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{"error": "recurso no encontrado"})
	})

	v1 := enrutador.Group("/api/v1")
	v1.GET("/salud", dep.Salud.Verificar)
	v1.GET("/tiendas", dep.Catalogo.Tiendas)
	v1.GET("/productos", dep.Catalogo.Buscar)
	v1.GET("/productos/:id/historial", dep.Catalogo.Historial)
	v1.GET("/comparar", dep.Catalogo.Comparar)

	return enrutador
}
