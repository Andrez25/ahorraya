export const base = import.meta.env.VITE_API_URL ?? 'http://localhost:8080/api/v1'

const MENSAJE_GENERICO = 'Algo salió mal. Inténtalo de nuevo en unos segundos.'

export class ErrorApi extends Error {
  estado: number

  constructor(mensaje: string, estado: number) {
    super(mensaje)
    this.name = 'ErrorApi'
    this.estado = estado
  }
}

export type Parametros = Record<string, string | number | undefined>

export interface Opciones {
  metodo?: 'GET' | 'POST' | 'PATCH' | 'PUT' | 'DELETE'
  cuerpo?: unknown
  parametros?: Parametros
  signal?: AbortSignal
  token?: string | null
}

async function leerMensajeDeError(respuesta: Response): Promise<string> {
  try {
    const cuerpo: unknown = await respuesta.json()
    if (typeof cuerpo === 'object' && cuerpo !== null && 'error' in cuerpo && typeof cuerpo.error === 'string') {
      return cuerpo.error
    }
  } catch {
    return MENSAJE_GENERICO
  }
  return MENSAJE_GENERICO
}

export async function enviar(ruta: string, opciones: Opciones = {}): Promise<Response> {
  const { metodo = 'GET', cuerpo, parametros = {}, signal, token } = opciones

  const consulta = new URLSearchParams()
  for (const [clave, valor] of Object.entries(parametros)) {
    if (valor !== undefined && valor !== '') consulta.set(clave, String(valor))
  }
  const texto = consulta.toString()

  const cabeceras: Record<string, string> = { Accept: 'application/json' }
  if (cuerpo !== undefined) cabeceras['Content-Type'] = 'application/json'
  if (token) cabeceras.Authorization = `Bearer ${token}`

  try {
    return await fetch(`${base}${ruta}${texto ? `?${texto}` : ''}`, {
      method: metodo,
      headers: cabeceras,
      body: cuerpo === undefined ? undefined : JSON.stringify(cuerpo),
      signal,
    })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new ErrorApi('No se pudo conectar con el servidor. Revisa tu conexión e inténtalo de nuevo.', 0)
  }
}

export async function leerRespuesta<T>(respuesta: Response): Promise<T> {
  if (!respuesta.ok) throw new ErrorApi(await leerMensajeDeError(respuesta), respuesta.status)
  if (respuesta.status === 204) return undefined as T
  return (await respuesta.json()) as T
}
