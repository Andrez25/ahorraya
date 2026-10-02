package modelos

import "time"

const (
	RolUsuario       = "usuario"
	RolAdministrador = "administrador"
)

type Estadisticas struct {
	Usuarios         int64         `json:"usuarios"`
	UsuariosNuevos7d int64         `json:"usuarios_nuevos_7_dias"`
	ProductosActivos int64         `json:"productos_activos"`
	PreciosGuardados int64         `json:"precios_guardados"`
	Listas           int64         `json:"listas"`
	Favoritos        int64         `json:"favoritos"`
	AlertasActivas   int64         `json:"alertas_activas"`
	TerminosActivos  int64         `json:"terminos_activos"`
	Tiendas          []TiendaAdmin `json:"tiendas"`
}

type EjecucionResumen struct {
	Estado              string     `json:"estado"`
	ProductosProcesados int64      `json:"productos_procesados"`
	MensajeError        *string    `json:"mensaje_error"`
	IniciadoEn          time.Time  `json:"iniciado_en"`
	FinalizadoEn        *time.Time `json:"finalizado_en"`
}

type TiendaAdmin struct {
	ID              int16             `json:"id"`
	Codigo          string            `json:"codigo"`
	Nombre          string            `json:"nombre"`
	URLBase         string            `json:"url_base"`
	Activa          bool              `json:"activa"`
	CategoriaRaiz   string            `json:"categoria_raiz"`
	Excluidas       string            `json:"categorias_excluidas"`
	Plataforma      string            `json:"plataforma"`
	PausaMs         int32             `json:"pausa_ms"`
	LimiteBusqueda  int32             `json:"limite_busqueda"`
	Productos       int64             `json:"productos"`
	UltimaEjecucion *EjecucionResumen `json:"ultima_ejecucion"`
}

type CambiosTienda struct {
	Activa         *bool
	PausaMs        *int32
	LimiteBusqueda *int32
	CategoriaRaiz  *string
	Excluidas      *string
}

type Ejecucion struct {
	ID                  int64      `json:"id"`
	TiendaCodigo        string     `json:"tienda_codigo"`
	TiendaNombre        string     `json:"tienda_nombre"`
	Estado              string     `json:"estado"`
	ProductosProcesados int64      `json:"productos_procesados"`
	MensajeError        *string    `json:"mensaje_error"`
	IniciadoEn          time.Time  `json:"iniciado_en"`
	FinalizadoEn        *time.Time `json:"finalizado_en"`
	DuracionSegundos    *int64     `json:"duracion_segundos"`
}

type TerminoBusqueda struct {
	ID       int32     `json:"id"`
	Termino  string    `json:"termino"`
	Activo   bool      `json:"activo"`
	CreadoEn time.Time `json:"creado_en"`
}

type SolicitudScraping struct {
	ID            int64      `json:"id"`
	SolicitadoPor *string    `json:"solicitado_por"`
	Estado        string     `json:"estado"`
	Mensaje       *string    `json:"mensaje"`
	CreadoEn      time.Time  `json:"creado_en"`
	IniciadoEn    *time.Time `json:"iniciado_en"`
	FinalizadoEn  *time.Time `json:"finalizado_en"`
}

type UsuarioAdmin struct {
	ID             int64      `json:"id"`
	Nombre         string     `json:"nombre"`
	Correo         string     `json:"correo"`
	Rol            string     `json:"rol"`
	CreadoEn       time.Time  `json:"creado_en"`
	UltimoAcceso   *time.Time `json:"ultimo_acceso"`
	BloqueadoHasta *time.Time `json:"bloqueado_hasta"`
}
