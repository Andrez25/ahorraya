package modelos

import "time"

const VersionPolitica = "2026-10"

type Usuario struct {
	ID               int64
	Nombre           string
	Correo           string
	ContrasenaHash   string
	Rol              string
	IntentosFallidos int32
	BloqueadoHasta   *time.Time
	CreadoEn         time.Time
}

type PerfilUsuario struct {
	ID       int64     `json:"id"`
	Nombre   string    `json:"nombre"`
	Correo   string    `json:"correo"`
	Rol      string    `json:"rol"`
	CreadoEn time.Time `json:"creado_en"`
}

func (u Usuario) Perfil() PerfilUsuario {
	return PerfilUsuario{
		ID:       u.ID,
		Nombre:   u.Nombre,
		Correo:   u.Correo,
		Rol:      u.Rol,
		CreadoEn: u.CreadoEn,
	}
}

type Sesion struct {
	ID         int64
	UsuarioID  int64
	ExpiraEn   time.Time
	RevocadoEn *time.Time
	Motivo     *string
}

const (
	MotivoRotada           = "rotada"
	MotivoCierre           = "cierre"
	MotivoCambioContrasena = "cambio_contrasena"
	MotivoReutilizacion    = "reutilizacion"
)

type NuevaSesion struct {
	UsuarioID int64
	TokenHash string
	ExpiraEn  time.Time
	Agente    string
	IP        string
}

type RespuestaSesion struct {
	TokenAcceso     string        `json:"token_acceso"`
	TipoToken       string        `json:"tipo_token"`
	ExpiraEn        time.Time     `json:"expira_en"`
	TokenRenovacion string        `json:"token_renovacion"`
	Usuario         PerfilUsuario `json:"usuario"`
}
