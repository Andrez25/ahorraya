import type { Alerta } from '../api/tipos'
import { pesos } from './formato'

export type PrecioObjetivoLeido = { precio: number | null; error: null } | { precio: null; error: string }

export function mensajeMostrado(alerta: Alerta): string {
  if (alerta.precio_objetivo !== null) return `Te avisaremos cuando llegue a ${pesos(alerta.precio_objetivo)} o menos.`
  return `Te avisaremos cuando baje de ${pesos(alerta.precio_referencia)}.`
}

export function leerPrecioObjetivo(texto: string, precioActual: number): PrecioObjetivoLeido {
  const limpio = texto.trim()
  if (limpio === '') return { precio: null, error: null }

  const precio = Number(limpio)
  if (!Number.isInteger(precio) || precio < 1) {
    return { precio: null, error: 'Escribe el precio en pesos, solo con números.' }
  }
  if (precio >= precioActual) {
    return { precio: null, error: `El precio que busques debe ser menor al actual (${pesos(precioActual)}).` }
  }
  return { precio, error: null }
}
