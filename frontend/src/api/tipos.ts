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
