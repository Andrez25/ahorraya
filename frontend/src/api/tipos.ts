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
  unidad_medida: 'kg' | 'l' | 'und' | null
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

export type Orden = 'precio_asc' | 'precio_desc' | 'precio_unidad' | 'nombre'
export type Unidad = 'kg' | 'l' | 'und'
