export const LONGITUD_MINIMA_NOMBRE = 2
export const LONGITUD_MAXIMA_NOMBRE = 120
export const LONGITUD_MAXIMA_CORREO = 255
export const LONGITUD_MINIMA_CONTRASENA = 8
export const LONGITUD_MAXIMA_CONTRASENA = 128
export const LONGITUD_MAXIMA_NOMBRE_LISTA = 100
export const CANTIDAD_MINIMA = 1
export const CANTIDAD_MAXIMA = 99
export const LONGITUD_MINIMA_TERMINO = 2
export const LONGITUD_MAXIMA_TERMINO = 100

export const AYUDA_CONTRASENA = `Mínimo ${LONGITUD_MINIMA_CONTRASENA} caracteres, con al menos una letra y un número.`

const PATRON_CORREO = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

function contarCaracteres(texto: string): number {
  return [...texto].length
}

export function normalizarEspacios(texto: string): string {
  return texto.trim().replace(/\s+/g, ' ')
}

export function validarNombre(nombre: string): string | null {
  const largo = contarCaracteres(normalizarEspacios(nombre))
  if (largo < LONGITUD_MINIMA_NOMBRE || largo > LONGITUD_MAXIMA_NOMBRE) {
    return `El nombre debe tener entre ${LONGITUD_MINIMA_NOMBRE} y ${LONGITUD_MAXIMA_NOMBRE} caracteres.`
  }
  return null
}

export function validarCorreo(correo: string): string | null {
  const limpio = correo.trim()
  if (limpio.length === 0 || limpio.length > LONGITUD_MAXIMA_CORREO || !PATRON_CORREO.test(limpio)) {
    return 'Escribe un correo válido, por ejemplo nombre@correo.com.'
  }
  return null
}

export function validarContrasena(contrasena: string): string | null {
  const largo = contarCaracteres(contrasena)
  if (largo < LONGITUD_MINIMA_CONTRASENA || largo > LONGITUD_MAXIMA_CONTRASENA) {
    return `La contraseña debe tener entre ${LONGITUD_MINIMA_CONTRASENA} y ${LONGITUD_MAXIMA_CONTRASENA} caracteres.`
  }
  if (!/\p{L}/u.test(contrasena) || !/\p{Nd}/u.test(contrasena)) {
    return 'La contraseña debe tener al menos una letra y un número.'
  }
  return null
}

export function validarConfirmacion(contrasena: string, confirmacion: string): string | null {
  return contrasena === confirmacion ? null : 'Las dos contraseñas deben ser iguales.'
}

export function validarNombreLista(nombre: string): string | null {
  const largo = contarCaracteres(normalizarEspacios(nombre))
  if (largo < 1 || largo > LONGITUD_MAXIMA_NOMBRE_LISTA) {
    return `Escribe un nombre de hasta ${LONGITUD_MAXIMA_NOMBRE_LISTA} caracteres.`
  }
  return null
}

export function esCantidadValida(cantidad: number): boolean {
  return Number.isInteger(cantidad) && cantidad >= CANTIDAD_MINIMA && cantidad <= CANTIDAD_MAXIMA
}

export function destinoSeguro(destino: unknown, porDefecto: string): string {
  if (typeof destino === 'string' && destino.startsWith('/') && !destino.startsWith('//')) return destino
  return porDefecto
}

export function validarTermino(termino: string): string | null {
  const largo = contarCaracteres(normalizarEspacios(termino))
  if (largo < LONGITUD_MINIMA_TERMINO || largo > LONGITUD_MAXIMA_TERMINO) {
    return `Entre ${LONGITUD_MINIMA_TERMINO} y ${LONGITUD_MAXIMA_TERMINO} caracteres.`
  }
  return null
}
