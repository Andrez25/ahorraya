package rutas

import (
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/Andrez25/ahorraya/internal/controladores"
	"github.com/Andrez25/ahorraya/internal/middleware"
	"github.com/gin-gonic/gin"
)

const (
	tamanoMaximoCuerpo   = 1 << 20
	tiempoLimitePeticion = 5 * time.Second
)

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

func Configurar(dep Dependencias) (*gin.Engine, error) {
	if dep.EsProduccion {
		gin.SetMode(gin.ReleaseMode)
	}

	enrutador := gin.New()
	if err := enrutador.SetTrustedProxies(proxiesConfiables(dep.Proxies)); err != nil {
		return nil, fmt.Errorf("proxies confiables no válidos: %w", err)
	}

	usarMiddlewareGlobal(enrutador, dep)
	enrutador.NoRoute(responderNoEncontrado)

	v1 := enrutador.Group("/api/v1")
	v1.GET("/salud", dep.Salud.Verificar)
	registrarCatalogo(v1, dep)
	registrarAutenticacion(v1, dep)
	registrarCuenta(v1, dep)
	registrarAdmin(v1, dep)

	return enrutador, nil
}

func proxiesConfiables(proxies []string) []string {
	if len(proxies) == 0 {
		return nil
	}
	return proxies
}

func usarMiddlewareGlobal(enrutador *gin.Engine, dep Dependencias) {
	enrutador.Use(
		gin.Recovery(),
		middleware.IDPeticion(),
		middleware.RegistroPeticiones(dep.Registro),
		middleware.CabecerasSeguridad(dep.EsProduccion),
		middleware.CORS(dep.OrigenesCORS),
		middleware.TiempoLimite(tiempoLimitePeticion),
	)
}

func responderNoEncontrado(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{"error": "recurso no encontrado"})
}

func registrarCatalogo(v1 *gin.RouterGroup, dep Dependencias) {
	publico := v1.Group("")
	publico.Use(dep.Limitador.Middleware())

	publico.GET("/tiendas", dep.Catalogo.Tiendas)
	publico.GET("/productos", dep.Catalogo.Buscar)
	publico.GET("/productos/:id/historial", dep.Catalogo.Historial)
	publico.GET("/comparar", dep.Catalogo.Comparar)
}

func registrarAutenticacion(v1 *gin.RouterGroup, dep Dependencias) {
	autenticacion := v1.Group("/auth")
	autenticacion.Use(dep.LimitadorAuth.Middleware(), middleware.LimiteCuerpo(tamanoMaximoCuerpo))

	autenticacion.POST("/registro", dep.Autenticacion.Registrar)
	autenticacion.POST("/iniciar-sesion", dep.Autenticacion.IniciarSesion)
	autenticacion.POST("/renovar", dep.Autenticacion.Renovar)
	autenticacion.POST("/cerrar-sesion", dep.Autenticacion.CerrarSesion)
	autenticacion.POST("/recuperar-contrasena", dep.Recuperacion.Solicitar)
	autenticacion.POST("/restablecer-contrasena", dep.Recuperacion.Restablecer)
}

func registrarCuenta(v1 *gin.RouterGroup, dep Dependencias) {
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

	registrarFavoritos(cuenta, dep.Favoritos)
	registrarListas(cuenta, dep.Listas)
	registrarAlertas(cuenta, dep.Alertas)
}

func registrarFavoritos(cuenta *gin.RouterGroup, favoritos *controladores.ControladorFavoritos) {
	cuenta.GET("/favoritos", favoritos.Listar)
	cuenta.POST("/favoritos", favoritos.Agregar)
	cuenta.DELETE("/favoritos/:producto_id", favoritos.Quitar)
}

func registrarListas(cuenta *gin.RouterGroup, listas *controladores.ControladorListas) {
	cuenta.GET("/listas", listas.Listar)
	cuenta.POST("/listas", listas.Crear)
	cuenta.GET("/listas/:lista_id", listas.Detalle)
	cuenta.PATCH("/listas/:lista_id", listas.Renombrar)
	cuenta.DELETE("/listas/:lista_id", listas.Eliminar)
	cuenta.GET("/listas/:lista_id/comparar", listas.Comparar)
	cuenta.POST("/listas/:lista_id/items", listas.AgregarItem)
	cuenta.PATCH("/listas/:lista_id/items/:producto_id", listas.ActualizarItem)
	cuenta.DELETE("/listas/:lista_id/items/:producto_id", listas.QuitarItem)
}

func registrarAlertas(cuenta *gin.RouterGroup, alertas *controladores.ControladorAlertas) {
	cuenta.GET("/alertas", alertas.Listar)
	cuenta.POST("/alertas", alertas.Guardar)
	cuenta.DELETE("/alertas/:producto_id", alertas.Quitar)
}

func registrarAdmin(v1 *gin.RouterGroup, dep Dependencias) {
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
}
