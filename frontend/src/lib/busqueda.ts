import type { Orden, Unidad } from '../api/tipos'

export const ORDENES: { valor: Orden; texto: string }[] = [
  { valor: 'precio_asc', texto: 'Precio más bajo' },
  { valor: 'precio_unidad', texto: 'Precio por kilo o litro' },
  { valor: 'precio_desc', texto: 'Precio más alto' },
  { valor: 'nombre', texto: 'Nombre' },
]

export const UNIDADES: { valor: Unidad; texto: string }[] = [
  { valor: 'kg', texto: 'Por kilo' },
  { valor: 'l', texto: 'Por litro' },
  { valor: 'und', texto: 'Por unidad' },
]

const ORDEN_POR_DEFECTO: Orden = 'precio_asc'
const UNIDAD_POR_DEFECTO: Unidad = 'kg'

export function leerOrden(valor: string | null): Orden {
  return ORDENES.find((orden) => orden.valor === valor)?.valor ?? ORDEN_POR_DEFECTO
}

export function leerUnidad(valor: string | null): Unidad {
  return UNIDADES.find((unidad) => unidad.valor === valor)?.valor ?? UNIDAD_POR_DEFECTO
}

export function leerPagina(valor: string | null): number {
  return Math.max(1, Number(valor) || 1)
}

export const LONGITUD_MINIMA_BUSQUEDA = 2
export const LONGITUD_MAXIMA_BUSQUEDA = 100

export function rutaBusqueda(parametros: Record<string, string>) {
  return { pathname: '/buscar', search: `?${new URLSearchParams(parametros).toString()}` }
}
