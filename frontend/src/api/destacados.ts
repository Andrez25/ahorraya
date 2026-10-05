import { useQueries } from '@tanstack/react-query'
import type { UseQueryResult } from '@tanstack/react-query'
import { pedir } from './cliente'
import type { GrupoComparado, RespuestaComparacion } from './tipos'

export interface Ahorro {
  grupo: GrupoComparado
  porcentaje: number
}

const terminos = ['arroz', 'aceite', 'leche', 'huevos', 'azucar', 'cafe']

function ordenarAhorros(grupos: GrupoComparado[]): Ahorro[] {
  const vistos = new Set<string>()

  return grupos
    .filter((grupo) => grupo.ahorro >= 200 && grupo.precio_maximo > 0 && grupo.ofertas.length >= 2)
    .map((grupo) => ({ grupo, porcentaje: Math.round((grupo.ahorro * 100) / grupo.precio_maximo) }))
    .sort((a, b) => b.porcentaje - a.porcentaje)
    .filter(({ grupo }) => {
      if (vistos.has(grupo.ean)) return false
      vistos.add(grupo.ean)
      return true
    })
}

function combinar(resultados: UseQueryResult<RespuestaComparacion>[]) {
  return {
    cargando: resultados.some((resultado) => resultado.isPending),
    ahorros: ordenarAhorros(resultados.flatMap((resultado) => resultado.data?.datos ?? [])),
  }
}

export function useAhorrosDestacados() {
  return useQueries({
    queries: terminos.map((termino) => ({
      queryKey: ['destacados', termino],
      queryFn: ({ signal }: { signal: AbortSignal }) =>
        pedir<RespuestaComparacion>('/comparar', { q: termino, minimo_tiendas: 2, tamano: 3 }, signal),
      staleTime: 5 * 60_000,
    })),
    combine: combinar,
  })
}
