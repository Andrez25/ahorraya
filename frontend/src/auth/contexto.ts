import { createContext } from 'react'
import type { PerfilUsuario, Sesion } from '../api/tipos'

export type EstadoSesion = 'cargando' | 'anonimo' | 'autenticado'

export interface ValorSesion {
  estado: EstadoSesion
  usuario: PerfilUsuario | null
  iniciarSesion: (correo: string, contrasena: string) => Promise<void>
  registrar: (nombre: string, correo: string, contrasena: string, aceptaPolitica: boolean) => Promise<void>
  cerrarSesion: () => Promise<void>
  aplicarSesion: (sesion: Sesion) => void
  actualizarUsuario: (usuario: PerfilUsuario) => void
}

export const ContextoSesion = createContext<ValorSesion | null>(null)
