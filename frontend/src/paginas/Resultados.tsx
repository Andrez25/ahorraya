import { useSearchParams } from 'react-router'
import { useBuscarProductos } from '../api/catalogo'
import type { Orden } from '../api/tipos'
import AvisoIngresar from '../componentes/AvisoIngresar'
import FiltrosBusqueda from '../componentes/busqueda/FiltrosBusqueda'
import FilaProducto from '../componentes/FilaProducto'
import Paginador from '../componentes/Paginador'
import PestanasBusqueda from '../componentes/PestanasBusqueda'
import { leerOrden, leerPagina, leerUnidad } from '../lib/busqueda'

const LONGITUD_MINIMA_BUSQUEDA = 2
const ORDENES_SIN_MAS_BARATO = new Set<Orden>(['nombre', 'precio_desc'])

export default function Resultados() {
  const [parametros, fijarParametros] = useSearchParams()
  const q = parametros.get('q') ?? ''
  const orden = leerOrden(parametros.get('orden'))
  const pagina = leerPagina(parametros.get('pagina'))
  const esPorUnidad = orden === 'precio_unidad'
  const unidad = esPorUnidad ? leerUnidad(parametros.get('unidad')) : ''
  const esBusquedaCorta = q.trim().length < LONGITUD_MINIMA_BUSQUEDA

  const consulta = useBuscarProductos({ q, orden, unidad, pagina })
  const productos = consulta.data?.datos ?? []
  const paginacion = consulta.data?.paginacion

  function cambiarParametro(clave: string, valor: string) {
    const siguiente = new URLSearchParams(parametros)
    siguiente.set(clave, valor)
    if (clave !== 'pagina') siguiente.delete('pagina')
    fijarParametros(siguiente)
  }

  function esMasBarato(indice: number): boolean {
    return indice === 0 && pagina === 1 && !ORDENES_SIN_MAS_BARATO.has(orden)
  }

  return (
    <section className="pt-6">
      <h1 className="text-3xl font-semibold tracking-tight sm:text-4xl">Precios de «{q}»</h1>
      <PestanasBusqueda q={q} />
      <AvisoIngresar />

      <FiltrosBusqueda
        orden={orden}
        unidad={unidad}
        paginacion={paginacion}
        alCambiarOrden={(valor) => cambiarParametro('orden', valor)}
        alCambiarUnidad={(valor) => cambiarParametro('unidad', valor)}
      />

      {esBusquedaCorta && (
        <p className="mt-10 text-lg text-tinta-suave">Escribe al menos {LONGITUD_MINIMA_BUSQUEDA} letras para buscar un producto.</p>
      )}

      {consulta.isPending && !esBusquedaCorta && (
        <p className="mt-10 text-lg text-tinta-suave" role="status">
          Buscando precios…
        </p>
      )}

      {consulta.isError && (
        <div className="mt-10 tarjeta p-4" role="alert">
          <p className="font-semibold text-alerta">No pudimos traer los precios</p>
          <p className="mt-1">{consulta.error.message}</p>
          <button type="button" onClick={() => void consulta.refetch()} className="mt-3 boton boton-sm">
            Intentar de nuevo
          </button>
        </div>
      )}

      {consulta.isSuccess && productos.length === 0 && (
        <p className="mt-10 text-lg">
          No encontramos productos para «{q}». Prueba con otra palabra, por ejemplo el nombre general del producto.
        </p>
      )}

      {productos.length > 0 && (
        <ol className={`mt-6 lista-tarjetas ${consulta.isPlaceholderData ? 'opacity-60' : ''}`}>
          {productos.map((producto, indice) => (
            <FilaProducto
              key={producto.id}
              producto={producto}
              masBarato={esMasBarato(indice)}
              destacarPorUnidad={esPorUnidad}
            />
          ))}
        </ol>
      )}

      {paginacion && (
        <Paginador
          pagina={pagina}
          totalPaginas={paginacion.total_paginas}
          alCambiar={(siguiente) => cambiarParametro('pagina', String(siguiente))}
        />
      )}
    </section>
  )
}
