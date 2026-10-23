import { useQueries } from '@tanstack/react-query'
import type { UseQueryResult } from '@tanstack/react-query'
import { porcentajeAhorro } from '../lib/formato'
import { MINIMO_TIENDAS_COMPARADAS } from './catalogo'
import { pedir } from './cliente'
import type { GrupoComparado, RespuestaComparacion } from './tipos'

export interface Ahorro {
  grupo: GrupoComparado
  porcentaje: number
}

const AHORRO_MINIMO_DESTACADO = 200
const TERMINOS_DESTACADOS = ['arroz', 'aceite', 'leche', 'huevos', 'azucar', 'cafe']

function esAhorroDestacable(grupo: GrupoComparado): boolean {
  return (
    grupo.ahorro >= AHORRO_MINIMO_DESTACADO &&
    grupo.precio_maximo > 0 &&
    grupo.ofertas.length >= MINIMO_TIENDAS_COMPARADAS
  )
}

function ordenarAhorros(grupos: GrupoComparado[]): Ahorro[] {
  const vistos = new Set<string>()

  return grupos
    .filter(esAhorroDestacable)
    .map((grupo) => ({ grupo, porcentaje: porcentajeAhorro(grupo.ahorro, grupo.precio_maximo) }))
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
    queries: TERMINOS_DESTACADOS.map((termino) => ({
      queryKey: ['destacados', termino],
      queryFn: ({ signal }: { signal: AbortSignal }) =>
        pedir<RespuestaComparacion>('/comparar', { q: termino, minimo_tiendas: 2, tamano: 3 }, signal),
      staleTime: 5 * 60_000,
    })),
    combine: combinar,
  })
}
