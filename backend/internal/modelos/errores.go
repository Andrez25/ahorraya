package modelos

import "errors"

var (
	ErrRegistroNoEncontrado = errors.New("registro no encontrado")
	ErrCorreoDuplicado      = errors.New("correo duplicado")
	ErrSesionYaRevocada     = errors.New("la sesión ya estaba revocada")
	ErrDuplicado            = errors.New("el registro ya existe")
)
