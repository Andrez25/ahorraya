package modelos

import "time"

type Alerta struct {
	ProductoPrecio
	PrecioObjetivo     *int64     `json:"precio_objetivo"`
	PrecioReferencia   int64      `json:"precio_referencia"`
	UltimaNotificacion *time.Time `json:"ultima_notificacion"`
	CreadoEn           time.Time  `json:"creado_en"`
}

type AlertaDisparada struct {
	AlertaID         int64
	UsuarioID        int64
	Correo           string
	NombreUsuario    string
	ProductoNombre   string
	TiendaNombre     string
	URL              string
	PrecioReferencia int64
	PrecioActual     int64
}
