import { useContext } from 'react'
import { ContextoSesion } from './contexto'
import type { ValorSesion } from './contexto'

export function useSesion(): ValorSesion {
  const valor = useContext(ContextoSesion)
  if (!valor) throw new Error('useSesion debe usarse dentro de ProveedorSesion')
  return valor
}
