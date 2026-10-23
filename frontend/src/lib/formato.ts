const UNIDADES_MENORES_POR_UNIDAD = 1000
const SEGUNDOS_POR_MINUTO = 60

const formatoNumero = new Intl.NumberFormat('es-CO')

const formatoPesos = new Intl.NumberFormat('es-CO', {
  style: 'currency',
  currency: 'COP',
  maximumFractionDigits: 0,
})

export function numero(valor: number): string {
  return formatoNumero.format(valor)
}

export function pesos(valor: number): string {
  return formatoPesos.format(valor).replace(/\s/g, '')
}

const nombresUnidad = { kg: 'kilo', l: 'litro', und: 'unidad' } as const

export function nombreUnidad(unidad: keyof typeof nombresUnidad): string {
  return nombresUnidad[unidad]
}

export function textoMedida(cantidad: number, unidad: keyof typeof nombresUnidad): string {
  const numero = new Intl.NumberFormat('es-CO', { maximumFractionDigits: 3 }).format(cantidad)
  if (unidad === 'und') return `${numero} ${cantidad === 1 ? 'unidad' : 'unidades'}`
  if (cantidad < 1) {
    const menor = new Intl.NumberFormat('es-CO', { maximumFractionDigits: 0 }).format(cantidad * UNIDADES_MENORES_POR_UNIDAD)
    return `${menor} ${unidad === 'kg' ? 'g' : 'ml'}`
  }
  return `${numero} ${unidad === 'kg' ? 'kg' : 'L'}`
}

export function tituloProducto(nombre: string): string {
  if (nombre !== nombre.toUpperCase()) return nombre
  return nombre
    .toLowerCase()
    .replace(/(^|\s)(\p{L})/gu, (_coincidencia, espacio: string, letra: string) => espacio + letra.toUpperCase())
}

export function fechaCorta(fecha: string): string {
  const momento = new Date(`${fecha}T00:00:00`)
  if (Number.isNaN(momento.getTime())) return fecha
  return new Intl.DateTimeFormat('es-CO', { day: 'numeric', month: 'short' }).format(momento)
}

export function rutaHistorial(id: number, nombre: string, tienda: string): string {
  return `/historial/${id}?${new URLSearchParams({ nombre, tienda }).toString()}`
}

const formatoFechaHora = new Intl.DateTimeFormat('es-CO', { dateStyle: 'medium', timeStyle: 'short' })

export function fechaHora(fecha: string): string {
  const momento = new Date(fecha)
  if (Number.isNaN(momento.getTime())) return fecha
  return formatoFechaHora.format(momento)
}

export function duracion(segundos: number): string {
  if (segundos < SEGUNDOS_POR_MINUTO) return `${segundos} s`
  return `${Math.floor(segundos / SEGUNDOS_POR_MINUTO)} min ${segundos % SEGUNDOS_POR_MINUTO} s`
}

export function porcentajeAhorro(ahorro: number, precioMaximo: number): number {
  if (precioMaximo <= 0) return 0
  return Math.round((ahorro * 100) / precioMaximo)
}
