import { keepPreviousData, useQuery } from '@tanstack/react-query'
import { pedir } from './cliente'
import type { Orden, RespuestaProductos, Unidad } from './tipos'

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
