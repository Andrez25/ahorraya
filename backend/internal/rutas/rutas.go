package rutas

import (
	"log/slog"
	"net/http"
	"time"

	"github.com/Andrez25/ahorraya/internal/controladores"
	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/gin-gonic/gin"
)

const tamanoMaximoCuerpo = 1 << 20

type Dependencias struct {
	Registro      *slog.Logger
	EsProduccion  bool
	OrigenesCORS  []string
	Proxies       []string
	Limitador     *middleware.LimitadorPeticiones
	LimitadorAuth *middleware.LimitadorPeticiones
	Tokens        middleware.ValidadorTokens
	Salud         *controladores.ControladorSalud
	Catalogo      *controladores.ControladorCatalogo
	Autenticacion *controladores.ControladorAutenticacion
	Favoritos     *controladores.ControladorFavoritos
	Listas        *controladores.ControladorListas
	Recuperacion  *controladores.ControladorRecuperacion
	Alertas       *controladores.ControladorAlertas
	Admin         *controladores.ControladorAdmin
	Roles         middleware.VerificadorRol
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

	autenticacion := v1.Group("/auth")
	autenticacion.Use(dep.LimitadorAuth.Middleware(), middleware.LimiteCuerpo(tamanoMaximoCuerpo))
	autenticacion.POST("/registro", dep.Autenticacion.Registrar)
	autenticacion.POST("/iniciar-sesion", dep.Autenticacion.IniciarSesion)
	autenticacion.POST("/renovar", dep.Autenticacion.Renovar)
	autenticacion.POST("/cerrar-sesion", dep.Autenticacion.CerrarSesion)
	autenticacion.POST("/recuperar-contrasena", dep.Recuperacion.Solicitar)
	autenticacion.POST("/restablecer-contrasena", dep.Recuperacion.Restablecer)

	cuenta := v1.Group("/usuarios/yo")
	cuenta.Use(
		dep.Limitador.Middleware(),
		middleware.LimiteCuerpo(tamanoMaximoCuerpo),
		middleware.RequiereAutenticacion(dep.Tokens),
		middleware.RequiereCuentaVigente(dep.Roles),
	)
	cuenta.GET("", dep.Autenticacion.Perfil)
	cuenta.PATCH("", dep.Autenticacion.ActualizarPerfil)
	cuenta.DELETE("", dep.Autenticacion.EliminarCuenta)
	cuenta.PUT("/contrasena", dep.Autenticacion.CambiarContrasena)
	cuenta.GET("/favoritos", dep.Favoritos.Listar)
	cuenta.POST("/favoritos", dep.Favoritos.Agregar)
	cuenta.DELETE("/favoritos/:producto_id", dep.Favoritos.Quitar)

	cuenta.GET("/listas", dep.Listas.Listar)
	cuenta.POST("/listas", dep.Listas.Crear)
	cuenta.GET("/listas/:lista_id", dep.Listas.Detalle)
	cuenta.PATCH("/listas/:lista_id", dep.Listas.Renombrar)
	cuenta.DELETE("/listas/:lista_id", dep.Listas.Eliminar)
	cuenta.GET("/listas/:lista_id/comparar", dep.Listas.Comparar)
	cuenta.POST("/listas/:lista_id/items", dep.Listas.AgregarItem)
	cuenta.PATCH("/listas/:lista_id/items/:producto_id", dep.Listas.ActualizarItem)
	cuenta.DELETE("/listas/:lista_id/items/:producto_id", dep.Listas.QuitarItem)

	cuenta.GET("/alertas", dep.Alertas.Listar)
	cuenta.POST("/alertas", dep.Alertas.Guardar)
	cuenta.DELETE("/alertas/:producto_id", dep.Alertas.Quitar)

	admin := v1.Group("/admin")
	admin.Use(
		dep.Limitador.Middleware(),
		middleware.LimiteCuerpo(tamanoMaximoCuerpo),
		middleware.RequiereAutenticacion(dep.Tokens),
		middleware.RequiereAdministrador(dep.Roles),
	)
	admin.GET("/estadisticas", dep.Admin.Estadisticas)
	admin.GET("/tiendas", dep.Admin.Tiendas)
	admin.PATCH("/tiendas/:codigo", dep.Admin.ActualizarTienda)
	admin.GET("/ejecuciones", dep.Admin.Ejecuciones)
	admin.GET("/terminos", dep.Admin.Terminos)
	admin.POST("/terminos", dep.Admin.CrearTermino)
	admin.PATCH("/terminos/:termino_id", dep.Admin.CambiarEstadoTermino)
	admin.DELETE("/terminos/:termino_id", dep.Admin.EliminarTermino)
	admin.GET("/scraping", dep.Admin.SolicitudesScraping)
	admin.POST("/scraping", dep.Admin.SolicitarScraping)
	admin.GET("/usuarios", dep.Admin.Usuarios)
	admin.PATCH("/usuarios/:usuario_id/rol", dep.Admin.CambiarRol)
	admin.POST("/usuarios/:usuario_id/desbloquear", dep.Admin.Desbloquear)

	return enrutador
}
