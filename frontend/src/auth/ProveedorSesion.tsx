import { useCallback, useEffect, useMemo, useState } from 'react'
import type { ReactNode } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { solicitar } from '../api/cliente'
import type { PerfilUsuario, RespuestaSesion, Sesion } from '../api/tipos'
import {
  alCerrarSesion,
  guardarSesion,
  hayRenovacion,
  limpiarSesion,
  observarOtrasPestanas,
  renovacionActual,
  renovarSesion,
} from './almacen'
import { VERSION_POLITICA } from '../lib/politica'
import { ContextoSesion } from './contexto'
import type { EstadoSesion, ValorSesion } from './contexto'

interface Estado {
  estado: EstadoSesion
  usuario: PerfilUsuario | null
}

const ANONIMO: Estado = { estado: 'anonimo', usuario: null }

export default function ProveedorSesion({ children }: { children: ReactNode }) {
  const clienteConsultas = useQueryClient()
  const [actual, setActual] = useState<Estado>(() => (hayRenovacion() ? { estado: 'cargando', usuario: null } : ANONIMO))

  const aplicarSesion = useCallback((sesion: Sesion) => {
    guardarSesion(sesion)
    setActual({ estado: 'autenticado', usuario: sesion.usuario })
  }, [])

  useEffect(() => {
    let activo = true

    if (hayRenovacion()) {
      renovarSesion()
        .then((sesion) => {
          if (!activo) return
          setActual(sesion ? { estado: 'autenticado', usuario: sesion.usuario } : ANONIMO)
        })
        .catch(() => {
          if (activo) setActual(ANONIMO)
        })
    }

    const dejarDeEscuchar = alCerrarSesion(() => {
      clienteConsultas.clear()
      setActual(ANONIMO)
    })
    const dejarDeObservar = observarOtrasPestanas()

    return () => {
      activo = false
      dejarDeEscuchar()
      dejarDeObservar()
    }
  }, [clienteConsultas])

  const iniciarSesion = useCallback(
    async (correo: string, contrasena: string) => {
      const { datos } = await solicitar<RespuestaSesion>('/auth/iniciar-sesion', {
        metodo: 'POST',
        cuerpo: { correo, contrasena },
      })
      aplicarSesion(datos)
    },
    [aplicarSesion],
  )

  const registrar = useCallback(
    async (nombre: string, correo: string, contrasena: string, aceptaPolitica: boolean) => {
      const { datos } = await solicitar<RespuestaSesion>('/auth/registro', {
        metodo: 'POST',
        cuerpo: { nombre, correo, contrasena, acepta_politica: aceptaPolitica, version_politica: VERSION_POLITICA },
      })
      aplicarSesion(datos)
    },
    [aplicarSesion],
  )

  const cerrarSesion = useCallback(async () => {
    const renovacion = renovacionActual()
    if (renovacion) {
      await solicitar('/auth/cerrar-sesion', { metodo: 'POST', cuerpo: { token_renovacion: renovacion } }).catch(
        () => undefined,
      )
    }
    limpiarSesion()
  }, [])

  const actualizarUsuario = useCallback((usuario: PerfilUsuario) => {
    setActual((previo) => (previo.estado === 'autenticado' ? { estado: 'autenticado', usuario } : previo))
  }, [])

  const valor = useMemo<ValorSesion>(
    () => ({
      estado: actual.estado,
      usuario: actual.usuario,
      iniciarSesion,
      registrar,
      cerrarSesion,
      aplicarSesion,
      actualizarUsuario,
    }),
    [actual, iniciarSesion, registrar, cerrarSesion, aplicarSesion, actualizarUsuario],
  )

  return <ContextoSesion.Provider value={valor}>{children}</ContextoSesion.Provider>
}
