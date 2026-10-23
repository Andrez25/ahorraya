import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { LONGITUD_MINIMA_BUSQUEDA } from '../lib/busqueda'
import { pedir } from './cliente'
import type { Orden, RespuestaComparacion, RespuestaHistorial, RespuestaProductos, Unidad } from './tipos'

export const MINIMO_TIENDAS_COMPARADAS = 2
const TAMANO_PAGINA_PRODUCTOS = 20
const TAMANO_PAGINA_COMPARACION = 10

interface Busqueda {
  q: string
  orden: Orden
  unidad: Unidad | ''
  pagina: number
}

export function useBuscarProductos({ q, orden, unidad, pagina }: Busqueda) {
  const texto = q.trim()

  return useQuery({
    queryKey: ['productos', texto, orden, unidad, pagina],
    queryFn: ({ signal }) =>
      pedir<RespuestaProductos>('/productos', { q: texto, orden, unidad, pagina, tamano: TAMANO_PAGINA_PRODUCTOS }, signal),
    enabled: texto.length >= LONGITUD_MINIMA_BUSQUEDA,
    placeholderData: keepPreviousData,
  })
}

export function useCompararProductos(q: string, pagina: number) {
  const texto = q.trim()

  return useQuery({
    queryKey: ['comparacion', texto, pagina],
    queryFn: ({ signal }) =>
      pedir<RespuestaComparacion>('/comparar', { q: texto, minimo_tiendas: MINIMO_TIENDAS_COMPARADAS, pagina, tamano: TAMANO_PAGINA_COMPARACION }, signal),
    enabled: texto.length >= LONGITUD_MINIMA_BUSQUEDA,
    placeholderData: keepPreviousData,
  })
}

export function useHistorial(productoId: number, dias: number) {
  return useQuery({
    queryKey: ['historial', productoId, dias],
    queryFn: ({ signal }) =>
      pedir<RespuestaHistorial>(`/productos/${productoId}/historial`, { dias }, signal),
    enabled: Number.isInteger(productoId) && productoId > 0,
  })
}
