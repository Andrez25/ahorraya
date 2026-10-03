import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { pedir } from './cliente'
import type { Orden, RespuestaComparacion, RespuestaHistorial, RespuestaProductos, Unidad } from './tipos'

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
      pedir<RespuestaProductos>('/productos', { q: texto, orden, unidad, pagina, tamano: 20 }, signal),
    enabled: texto.length >= 2,
    placeholderData: keepPreviousData,
  })
}

export function useCompararProductos(q: string, pagina: number) {
  const texto = q.trim()

  return useQuery({
    queryKey: ['comparacion', texto, pagina],
    queryFn: ({ signal }) =>
      pedir<RespuestaComparacion>('/comparar', { q: texto, minimo_tiendas: 2, pagina, tamano: 10 }, signal),
    enabled: texto.length >= 2,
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
