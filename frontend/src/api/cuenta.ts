import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useSesion } from '../auth/useSesion'
import { solicitar } from './cliente'
import type {
  Alerta,
  ComparacionLista,
  Datos,
  DetalleLista,
  Lista,
  PerfilUsuario,
  RespuestaFavoritos,
  RespuestaPerfil,
  RespuestaSesion,
  Sesion,
} from './tipos'

const TAMANO_PAGINA_IDS_FAVORITOS = 50
const TAMANO_PAGINA_FAVORITOS = 20

function useAutenticado(): boolean {
  return useSesion().estado === 'autenticado'
}

export function useIdsFavoritos() {
  const autenticado = useAutenticado()

  return useQuery({
    queryKey: ['favoritos', 'ids'],
    enabled: autenticado,
    queryFn: async () => {
      const ids: number[] = []
      let pagina = 1
      let totalPaginas = 1
      while (pagina <= totalPaginas) {
        const respuesta = await solicitar<RespuestaFavoritos>('/usuarios/yo/favoritos', {
          parametros: { pagina, tamano: TAMANO_PAGINA_IDS_FAVORITOS },
          autenticado: true,
        })
        for (const favorito of respuesta.datos) ids.push(favorito.id)
        totalPaginas = respuesta.paginacion.total_paginas
        pagina += 1
      }
      return ids
    },
  })
}

export function useFavoritos(pagina: number) {
  return useQuery({
    queryKey: ['favoritos', 'pagina', pagina],
    queryFn: () =>
      solicitar<RespuestaFavoritos>('/usuarios/yo/favoritos', { parametros: { pagina, tamano: TAMANO_PAGINA_FAVORITOS }, autenticado: true }),
    placeholderData: keepPreviousData,
  })
}

export function useAlternarFavorito() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async ({ productoId, esFavorito }: { productoId: number; esFavorito: boolean }) => {
      if (esFavorito) {
        await solicitar(`/usuarios/yo/favoritos/${productoId}`, { metodo: 'DELETE', autenticado: true })
      } else {
        await solicitar('/usuarios/yo/favoritos', {
          metodo: 'POST',
          cuerpo: { producto_id: productoId },
          autenticado: true,
        })
      }
    },
    onSuccess: () => cliente.invalidateQueries({ queryKey: ['favoritos'] }),
  })
}

export function useListas() {
  const autenticado = useAutenticado()

  return useQuery({
    queryKey: ['listas'],
    enabled: autenticado,
    queryFn: () => solicitar<Datos<Lista[]>>('/usuarios/yo/listas', { autenticado: true }),
  })
}

export function useCrearLista() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async (nombre: string) => {
      const respuesta = await solicitar<Datos<Lista>>('/usuarios/yo/listas', {
        metodo: 'POST',
        cuerpo: { nombre },
        autenticado: true,
      })
      return respuesta.datos
    },
    onSuccess: () => cliente.invalidateQueries({ queryKey: ['listas'] }),
  })
}

export function useLista(listaId: number) {
  return useQuery({
    queryKey: ['lista', listaId],
    enabled: Number.isInteger(listaId) && listaId > 0,
    queryFn: () => solicitar<Datos<DetalleLista>>(`/usuarios/yo/listas/${listaId}`, { autenticado: true }),
  })
}

export function useRenombrarLista(listaId: number) {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async (nombre: string) => {
      await solicitar(`/usuarios/yo/listas/${listaId}`, { metodo: 'PATCH', cuerpo: { nombre }, autenticado: true })
    },
    onSuccess: () => Promise.all([
      cliente.invalidateQueries({ queryKey: ['lista', listaId] }),
      cliente.invalidateQueries({ queryKey: ['listas'] }),
    ]),
  })
}

export function useEliminarLista() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async (listaId: number) => {
      await solicitar(`/usuarios/yo/listas/${listaId}`, { metodo: 'DELETE', autenticado: true })
    },
    onSuccess: () => cliente.invalidateQueries({ queryKey: ['listas'] }),
  })
}

export function useGuardarItem() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async ({ listaId, productoId, cantidad }: { listaId: number; productoId: number; cantidad: number }) => {
      await solicitar(`/usuarios/yo/listas/${listaId}/items`, {
        metodo: 'POST',
        cuerpo: { producto_id: productoId, cantidad },
        autenticado: true,
      })
    },
    onSuccess: (_resultado, { listaId }) =>
      Promise.all([
        cliente.invalidateQueries({ queryKey: ['lista', listaId] }),
        cliente.invalidateQueries({ queryKey: ['comparacion-lista', listaId] }),
        cliente.invalidateQueries({ queryKey: ['listas'] }),
      ]),
  })
}

export function useQuitarItem() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async ({ listaId, productoId }: { listaId: number; productoId: number }) => {
      await solicitar(`/usuarios/yo/listas/${listaId}/items/${productoId}`, { metodo: 'DELETE', autenticado: true })
    },
    onSuccess: (_resultado, { listaId }) =>
      Promise.all([
        cliente.invalidateQueries({ queryKey: ['lista', listaId] }),
        cliente.invalidateQueries({ queryKey: ['comparacion-lista', listaId] }),
        cliente.invalidateQueries({ queryKey: ['listas'] }),
      ]),
  })
}

export function useComparacionLista(listaId: number, habilitada: boolean) {
  return useQuery({
    queryKey: ['comparacion-lista', listaId],
    enabled: habilitada && Number.isInteger(listaId) && listaId > 0,
    queryFn: () => solicitar<Datos<ComparacionLista>>(`/usuarios/yo/listas/${listaId}/comparar`, { autenticado: true }),
  })
}

export function useAlertas() {
  const autenticado = useAutenticado()

  return useQuery({
    queryKey: ['alertas'],
    enabled: autenticado,
    queryFn: () => solicitar<Datos<Alerta[]>>('/usuarios/yo/alertas', { autenticado: true }),
  })
}

export function useGuardarAlerta() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async ({ productoId, precioObjetivo }: { productoId: number; precioObjetivo: number | null }) => {
      await solicitar('/usuarios/yo/alertas', {
        metodo: 'POST',
        cuerpo: precioObjetivo === null ? { producto_id: productoId } : { producto_id: productoId, precio_objetivo: precioObjetivo },
        autenticado: true,
      })
    },
    onSuccess: () => cliente.invalidateQueries({ queryKey: ['alertas'] }),
  })
}

export function useQuitarAlerta() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async (productoId: number) => {
      await solicitar(`/usuarios/yo/alertas/${productoId}`, { metodo: 'DELETE', autenticado: true })
    },
    onSuccess: () => cliente.invalidateQueries({ queryKey: ['alertas'] }),
  })
}

export function useActualizarNombre() {
  return useMutation({
    mutationFn: async (nombre: string): Promise<PerfilUsuario> => {
      const { datos } = await solicitar<RespuestaPerfil>('/usuarios/yo', {
        metodo: 'PATCH',
        cuerpo: { nombre },
        autenticado: true,
      })
      return datos
    },
  })
}

export function useCambiarContrasena() {
  return useMutation({
    mutationFn: async ({ actual, nueva }: { actual: string; nueva: string }): Promise<Sesion> => {
      const { datos } = await solicitar<RespuestaSesion>('/usuarios/yo/contrasena', {
        metodo: 'PUT',
        cuerpo: { contrasena_actual: actual, contrasena_nueva: nueva },
        autenticado: true,
      })
      return datos
    },
  })
}

export function useEliminarCuenta() {
  return useMutation({
    mutationFn: async (contrasena: string) => {
      await solicitar('/usuarios/yo', { metodo: 'DELETE', cuerpo: { contrasena }, autenticado: true })
    },
  })
}
