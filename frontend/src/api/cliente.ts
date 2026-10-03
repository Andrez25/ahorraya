import { renovarSesion, obtenerAcceso } from '../auth/almacen'
import { ErrorApi, enviar, leerRespuesta } from './base'
import type { Opciones, Parametros } from './base'

export { ErrorApi }

interface OpcionesSolicitud extends Opciones {
  autenticado?: boolean
}

export async function solicitar<T>(ruta: string, opciones: OpcionesSolicitud = {}): Promise<T> {
  const { autenticado = false, ...resto } = opciones

  if (!autenticado) return leerRespuesta<T>(await enviar(ruta, resto))

  let respuesta = await enviar(ruta, { ...resto, token: obtenerAcceso() })
  if (respuesta.status === 401) {
    const sesion = await renovarSesion()
    if (!sesion) throw new ErrorApi('Tu sesión venció. Inicia sesión de nuevo.', 401)
    respuesta = await enviar(ruta, { ...resto, token: sesion.token_acceso })
  }
  return leerRespuesta<T>(respuesta)
}

export function pedir<T>(ruta: string, parametros: Parametros = {}, signal?: AbortSignal): Promise<T> {
  return solicitar<T>(ruta, { parametros, signal })
}
