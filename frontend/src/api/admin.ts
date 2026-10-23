import { keepPreviousData, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import type { QueryClient } from '@tanstack/react-query'
import { solicitar } from './cliente'
import type {
  CambiosTienda,
  Datos,
  Ejecucion,
  Estadisticas,
  Pagina,
  SolicitudScraping,
  TerminoBusqueda,
  TiendaAdmin,
  UsuarioAdmin,
} from './tipos'

const TAMANO_PAGINA_ADMIN = 10
const INTERVALO_REVISION_SCRAPING_MS = 4000
export const ESTADOS_SCRAPING_ACTIVOS = new Set(['pendiente', 'en_curso'])

function invalidar(cliente: QueryClient, ...claves: string[]) {
  return Promise.all(claves.map((clave) => cliente.invalidateQueries({ queryKey: ['admin', clave] })))
}

export function useEstadisticas() {
  return useQuery({
    queryKey: ['admin', 'estadisticas'],
    queryFn: () => solicitar<Datos<Estadisticas>>('/admin/estadisticas', { autenticado: true }),
  })
}

export function useTiendasAdmin() {
  return useQuery({
    queryKey: ['admin', 'tiendas'],
    queryFn: () => solicitar<Datos<TiendaAdmin[]>>('/admin/tiendas', { autenticado: true }),
  })
}

export function useActualizarTienda() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async ({ codigo, cambios }: { codigo: string; cambios: CambiosTienda }) => {
      await solicitar(`/admin/tiendas/${codigo}`, { metodo: 'PATCH', cuerpo: cambios, autenticado: true })
    },
    onSuccess: () => invalidar(cliente, 'tiendas', 'estadisticas'),
  })
}

export function useTerminos() {
  return useQuery({
    queryKey: ['admin', 'terminos'],
    queryFn: () => solicitar<Datos<TerminoBusqueda[]>>('/admin/terminos', { autenticado: true }),
  })
}

export function useCrearTermino() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async (termino: string) => {
      await solicitar('/admin/terminos', { metodo: 'POST', cuerpo: { termino }, autenticado: true })
    },
    onSuccess: () => invalidar(cliente, 'terminos', 'estadisticas'),
  })
}

export function useCambiarEstadoTermino() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async ({ id, activo }: { id: number; activo: boolean }) => {
      await solicitar(`/admin/terminos/${id}`, { metodo: 'PATCH', cuerpo: { activo }, autenticado: true })
    },
    onSuccess: () => invalidar(cliente, 'terminos', 'estadisticas'),
  })
}

export function useEliminarTermino() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async (id: number) => {
      await solicitar(`/admin/terminos/${id}`, { metodo: 'DELETE', autenticado: true })
    },
    onSuccess: () => invalidar(cliente, 'terminos', 'estadisticas'),
  })
}

export function useEjecuciones(tienda: string, pagina: number) {
  return useQuery({
    queryKey: ['admin', 'ejecuciones', tienda, pagina],
    queryFn: () =>
      solicitar<Pagina<Ejecucion>>('/admin/ejecuciones', {
        parametros: { tienda, pagina, tamano: TAMANO_PAGINA_ADMIN },
        autenticado: true,
      }),
    placeholderData: keepPreviousData,
  })
}

export function useSolicitudesScraping() {
  return useQuery({
    queryKey: ['admin', 'scraping'],
    queryFn: () => solicitar<Datos<SolicitudScraping[]>>('/admin/scraping', { autenticado: true }),
    refetchInterval: (consulta) => {
      const hayActiva = consulta.state.data?.datos.some((solicitud) => ESTADOS_SCRAPING_ACTIVOS.has(solicitud.estado))
      return hayActiva ? INTERVALO_REVISION_SCRAPING_MS : false
    },
  })
}

export function useSolicitarScraping() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async () => {
      await solicitar('/admin/scraping', { metodo: 'POST', autenticado: true })
    },
    onSuccess: () => invalidar(cliente, 'scraping'),
  })
}

export function useUsuariosAdmin(q: string, pagina: number) {
  return useQuery({
    queryKey: ['admin', 'usuarios', q, pagina],
    queryFn: () =>
      solicitar<Pagina<UsuarioAdmin>>('/admin/usuarios', { parametros: { q, pagina, tamano: TAMANO_PAGINA_ADMIN }, autenticado: true }),
    placeholderData: keepPreviousData,
  })
}

export function useCambiarRol() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async ({ id, rol }: { id: number; rol: 'usuario' | 'administrador' }) => {
      await solicitar(`/admin/usuarios/${id}/rol`, { metodo: 'PATCH', cuerpo: { rol }, autenticado: true })
    },
    onSuccess: () => invalidar(cliente, 'usuarios'),
  })
}

export function useDesbloquear() {
  const cliente = useQueryClient()

  return useMutation({
    mutationFn: async (id: number) => {
      await solicitar(`/admin/usuarios/${id}/desbloquear`, { metodo: 'POST', autenticado: true })
    },
    onSuccess: () => invalidar(cliente, 'usuarios'),
  })
}
