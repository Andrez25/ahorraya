import { enviar, leerRespuesta } from '../api/base'
import type { RespuestaSesion, Sesion } from '../api/tipos'

const CLAVE_RENOVACION = 'ahorraya.renovacion'
const NOMBRE_CANDADO = 'ahorraya-renovacion'

let tokenAcceso: string | null = null
let renovacionEnCurso: Promise<Sesion | null> | null = null
const oyentes = new Set<() => void>()

function leerRenovacion(): string | null {
  try {
    return localStorage.getItem(CLAVE_RENOVACION)
  } catch {
    return null
  }
}

function escribirRenovacion(valor: string | null) {
  try {
    if (valor === null) {
      localStorage.removeItem(CLAVE_RENOVACION)
    } else {
      localStorage.setItem(CLAVE_RENOVACION, valor)
    }
  } catch {
    return
  }
}

function avisar() {
  oyentes.forEach((oyente) => oyente())
}

export function hayRenovacion(): boolean {
  return leerRenovacion() !== null
}

export function renovacionActual(): string | null {
  return leerRenovacion()
}

export function obtenerAcceso(): string | null {
  return tokenAcceso
}

export function guardarSesion(sesion: Sesion) {
  tokenAcceso = sesion.token_acceso
  escribirRenovacion(sesion.token_renovacion)
}

export function limpiarSesion() {
  tokenAcceso = null
  escribirRenovacion(null)
  avisar()
}

export function alCerrarSesion(oyente: () => void): () => void {
  oyentes.add(oyente)
  return () => {
    oyentes.delete(oyente)
  }
}

export function observarOtrasPestanas(): () => void {
  const manejar = (evento: StorageEvent) => {
    if (evento.key === CLAVE_RENOVACION && evento.newValue === null) {
      tokenAcceso = null
      avisar()
    }
  }
  window.addEventListener('storage', manejar)
  return () => window.removeEventListener('storage', manejar)
}

async function pedirRenovacion(): Promise<Sesion | null> {
  const renovacion = leerRenovacion()
  if (!renovacion) return null

  const respuesta = await enviar('/auth/renovar', { metodo: 'POST', cuerpo: { token_renovacion: renovacion } })
  if (respuesta.status === 401) {
    limpiarSesion()
    return null
  }

  const { datos } = await leerRespuesta<RespuestaSesion>(respuesta)
  guardarSesion(datos)
  return datos
}

function conCandado<T>(tarea: () => Promise<T>): Promise<T> {
  if ('locks' in navigator) return navigator.locks.request(NOMBRE_CANDADO, tarea)
  return tarea()
}

export function renovarSesion(): Promise<Sesion | null> {
  if (renovacionEnCurso) return renovacionEnCurso

  const ejecucion = conCandado(pedirRenovacion).finally(() => {
    renovacionEnCurso = null
  })
  renovacionEnCurso = ejecucion
  return ejecucion
}
