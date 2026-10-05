export type Unidad = 'kg' | 'l' | 'und'
export type Orden = 'precio_asc' | 'precio_desc' | 'precio_unidad' | 'nombre'

export interface Producto {
  id: number
  nombre: string
  marca: string | null
  ean: string | null
  url: string
  imagen_url: string | null
  tienda_codigo: string
  tienda_nombre: string
  precio: number
  precio_lista: number | null
  disponible: boolean
  fecha: string
  cantidad: number | null
  unidad_medida: Unidad | null
  precio_por_unidad: number | null
}

export interface Paginacion {
  pagina: number
  tamano: number
  total: number
  total_paginas: number
}

export interface RespuestaProductos {
  datos: Producto[]
  paginacion: Paginacion
}

export interface Oferta {
  producto_id: number
  tienda_codigo: string
  tienda_nombre: string
  nombre: string
  precio: number
  precio_lista: number | null
  disponible: boolean
  url: string
  fecha: string
  cantidad: number | null
  unidad_medida: Unidad | null
  precio_por_unidad: number | null
}

export interface GrupoComparado {
  ean: string
  nombre: string
  imagen_url: string | null
  precio_minimo: number
  precio_maximo: number
  ahorro: number
  tiendas: number
  ofertas: Oferta[]
}

export interface RespuestaComparacion {
  datos: GrupoComparado[]
  paginacion: Paginacion
}

export interface PuntoHistorial {
  fecha: string
  precio: number
  precio_lista: number | null
  disponible: boolean
}

export interface RespuestaHistorial {
  datos: PuntoHistorial[]
}

export interface PerfilUsuario {
  id: number
  nombre: string
  correo: string
  rol: 'usuario' | 'administrador'
  creado_en: string
}

export interface Sesion {
  token_acceso: string
  tipo_token: string
  expira_en: string
  token_renovacion: string
  usuario: PerfilUsuario
}

export interface RespuestaSesion {
  datos: Sesion
}

export interface RespuestaPerfil {
  datos: PerfilUsuario
}

export interface RespuestaMensaje {
  mensaje: string
}

export interface MejorOferta {
  producto_id: number
  tienda_codigo: string
  tienda_nombre: string
  precio: number
  ahorro: number
}

export interface Favorito extends Producto {
  agregado_en: string
  mejor_oferta: MejorOferta | null
}

export interface RespuestaFavoritos {
  datos: Favorito[]
  paginacion: Paginacion
}

export interface Lista {
  id: number
  nombre: string
  cantidad_items: number
  creado_en: string
  actualizado_en: string
}

export interface ItemLista extends Omit<Producto, 'cantidad'> {
  cantidad: number
  subtotal: number
}

export interface DetalleLista {
  lista: Lista
  items: ItemLista[]
}

export interface TotalTienda {
  codigo: string
  nombre: string
  total: number
  items_encontrados: number
  faltantes: string[]
  completa: boolean
}

export interface CompraItem {
  producto_id: number
  nombre: string
  cantidad: number
  tienda_codigo: string
  tienda_nombre: string
  precio_unitario: number
  subtotal: number
}

export interface CompraDividida {
  total: number
  ahorro_frente_mejor_tienda: number
  detalle: CompraItem[]
  sin_precio: string[]
}

export interface ComparacionLista {
  lista_id: number
  nombre: string
  total_items: number
  mejor_tienda: TotalTienda | null
  ahorro_maximo: number
  tiendas: TotalTienda[]
  compra_dividida: CompraDividida
}

export interface Alerta extends Producto {
  precio_objetivo: number | null
  precio_referencia: number
  ultima_notificacion: string | null
  creado_en: string
}

export interface Datos<T> {
  datos: T
}

export interface EjecucionResumen {
  estado: string
  productos_procesados: number
  mensaje_error: string | null
  iniciado_en: string
  finalizado_en: string | null
}

export interface TiendaAdmin {
  id: number
  codigo: string
  nombre: string
  url_base: string
  activa: boolean
  categoria_raiz: string
  categorias_excluidas: string
  plataforma: string
  pausa_ms: number
  limite_busqueda: number
  productos: number
  ultima_ejecucion: EjecucionResumen | null
}

export interface Estadisticas {
  usuarios: number
  usuarios_nuevos_7_dias: number
  productos_activos: number
  precios_guardados: number
  listas: number
  favoritos: number
  alertas_activas: number
  terminos_activos: number
  tiendas: TiendaAdmin[]
}

export interface Ejecucion {
  id: number
  tienda_codigo: string
  tienda_nombre: string
  estado: string
  productos_procesados: number
  mensaje_error: string | null
  iniciado_en: string
  finalizado_en: string | null
  duracion_segundos: number | null
}

export interface TerminoBusqueda {
  id: number
  termino: string
  activo: boolean
  creado_en: string
}

export interface SolicitudScraping {
  id: number
  solicitado_por: string | null
  estado: string
  mensaje: string | null
  creado_en: string
  iniciado_en: string | null
  finalizado_en: string | null
}

export interface UsuarioAdmin {
  id: number
  nombre: string
  correo: string
  rol: 'usuario' | 'administrador'
  creado_en: string
  ultimo_acceso: string | null
  bloqueado_hasta: string | null
}

export interface CambiosTienda {
  activa: boolean
  pausa_ms: number
  limite_busqueda: number
  categoria_raiz: string
  categorias_excluidas: string
}

export interface Pagina<T> {
  datos: T[]
  paginacion: Paginacion
}
