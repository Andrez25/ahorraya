const base = import.meta.env.VITE_API_URL ?? 'http://localhost:8080/api/v1'

export class ErrorApi extends Error {
  estado: number

  constructor(mensaje: string, estado: number) {
    super(mensaje)
    this.name = 'ErrorApi'
    this.estado = estado
  }
}

type Parametros = Record<string, string | number | undefined>

export async function pedir<T>(ruta: string, parametros: Parametros = {}, signal?: AbortSignal): Promise<T> {
  const consulta = new URLSearchParams()
  for (const [clave, valor] of Object.entries(parametros)) {
    if (valor !== undefined && valor !== '') consulta.set(clave, String(valor))
  }

  const texto = consulta.toString()
  let respuesta: Response
  try {
    respuesta = await fetch(`${base}${ruta}${texto ? `?${texto}` : ''}`, { signal })
  } catch (error) {
    if (error instanceof DOMException && error.name === 'AbortError') throw error
    throw new ErrorApi('No se pudo conectar con el servidor. Revisa tu conexión e inténtalo de nuevo.', 0)
  }

  if (!respuesta.ok) {
    let mensaje = 'Algo salió mal. Inténtalo de nuevo en unos segundos.'
    try {
      const cuerpo: unknown = await respuesta.json()
      if (typeof cuerpo === 'object' && cuerpo !== null && 'error' in cuerpo && typeof cuerpo.error === 'string') {
        mensaje = cuerpo.error
      }
    } catch {
      mensaje = 'Algo salió mal. Inténtalo de nuevo en unos segundos.'
    }
    throw new ErrorApi(mensaje, respuesta.status)
  }

  return (await respuesta.json()) as T
}
