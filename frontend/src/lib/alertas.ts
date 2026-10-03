import type { Alerta } from '../api/tipos'
import { pesos } from './formato'

export function mensajeMostrado(alerta: Alerta): string {
  if (alerta.precio_objetivo !== null) return `Te avisaremos cuando llegue a ${pesos(alerta.precio_objetivo)} o menos.`
  return `Te avisaremos cuando baje de ${pesos(alerta.precio_referencia)}.`
}
