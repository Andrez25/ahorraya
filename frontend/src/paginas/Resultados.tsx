import { useSearchParams } from 'react-router'
import { useBuscarProductos } from '../api/catalogo'
import type { Orden, Unidad } from '../api/tipos'
import FilaProducto from '../componentes/FilaProducto'

const ordenes: { valor: Orden; texto: string }[] = [
  { valor: 'precio_asc', texto: 'Precio más bajo' },
  { valor: 'precio_unidad', texto: 'Precio por kilo o litro' },
  { valor: 'precio_desc', texto: 'Precio más alto' },
  { valor: 'nombre', texto: 'Nombre' },
]

const unidades: { valor: Unidad; texto: string }[] = [
  { valor: 'kg', texto: 'Por kilo' },
  { valor: 'l', texto: 'Por litro' },
  { valor: 'und', texto: 'Por unidad' },
]

function ordenValido(valor: string | null): Orden {
  return ordenes.some((orden) => orden.valor === valor) ? (valor as Orden) : 'precio_asc'
}

function unidadValida(valor: string | null): Unidad | '' {
  return unidades.some((unidad) => unidad.valor === valor) ? (valor as Unidad) : ''
}

export default function Resultados() {
  const [parametros, fijarParametros] = useSearchParams()
  const q = parametros.get('q') ?? ''
  const orden = ordenValido(parametros.get('orden'))
  const pagina = Math.max(1, Number(parametros.get('pagina')) || 1)
  const porUnidad = orden === 'precio_unidad'
  const unidad = porUnidad ? unidadValida(parametros.get('unidad')) || 'kg' : ''

  const consulta = useBuscarProductos({ q, orden, unidad, pagina })

  function cambiar(cambios: Record<string, string>) {
    const siguiente = new URLSearchParams(parametros)
    for (const [clave, valor] of Object.entries(cambios)) siguiente.set(clave, valor)
    if (!('pagina' in cambios)) siguiente.delete('pagina')
    fijarParametros(siguiente)
  }

  const datos = consulta.data?.datos ?? []
  const paginacion = consulta.data?.paginacion

  return (
    <section className="pt-6">
      <h1 className="text-3xl font-extrabold tracking-tight sm:text-4xl">Precios de «{q}»</h1>

      <div className="mt-6 flex flex-wrap items-end gap-4">
        <div>
          <label htmlFor="orden" className="mb-1 block text-sm font-semibold">
            Ordenar por
          </label>
          <select
            id="orden"
            value={orden}
            onChange={(evento) => cambiar({ orden: evento.target.value })}
            className="border-2 border-tinta bg-white px-3 py-2"
          >
            {ordenes.map((opcion) => (
              <option key={opcion.valor} value={opcion.valor}>
                {opcion.texto}
              </option>
            ))}
          </select>
        </div>

        {porUnidad && (
          <div>
            <label htmlFor="unidad" className="mb-1 block text-sm font-semibold">
              Comparar
            </label>
            <select
              id="unidad"
              value={unidad}
              onChange={(evento) => cambiar({ unidad: evento.target.value })}
              className="border-2 border-tinta bg-white px-3 py-2"
            >
              {unidades.map((opcion) => (
                <option key={opcion.valor} value={opcion.valor}>
                  {opcion.texto}
                </option>
              ))}
            </select>
          </div>
        )}

        {paginacion && (
          <p className="ml-auto text-sm text-tinta-suave" aria-live="polite">
            {paginacion.total.toLocaleString('es-CO')} {paginacion.total === 1 ? 'producto' : 'productos'}
          </p>
        )}
      </div>

      {q.trim().length < 2 && (
        <p className="mt-10 text-lg text-tinta-suave">Escribe al menos 2 letras para buscar un producto.</p>
      )}

      {consulta.isPending && q.trim().length >= 2 && (
        <p className="mt-10 text-lg text-tinta-suave" role="status">
          Buscando precios…
        </p>
      )}

      {consulta.isError && (
        <div className="mt-10 border-l-4 border-alerta bg-white p-4" role="alert">
          <p className="font-bold text-alerta">No pudimos traer los precios</p>
          <p className="mt-1">{consulta.error.message}</p>
          <button
            type="button"
            onClick={() => void consulta.refetch()}
            className="mt-3 bg-tinta px-4 py-2 font-bold text-papel hover:bg-tinta/90"
          >
            Intentar de nuevo
          </button>
        </div>
      )}

      {consulta.isSuccess && datos.length === 0 && (
        <p className="mt-10 text-lg">
          No encontramos productos para «{q}». Prueba con otra palabra, por ejemplo el nombre general del producto.
        </p>
      )}

      {datos.length > 0 && (
        <ol className={`mt-6 border-t border-dashed border-borde ${consulta.isPlaceholderData ? 'opacity-60' : ''}`}>
          {datos.map((producto, indice) => (
            <FilaProducto
              key={producto.id}
              producto={producto}
              masBarato={indice === 0 && pagina === 1 && orden !== 'nombre' && orden !== 'precio_desc'}
              destacarPorUnidad={porUnidad}
            />
          ))}
        </ol>
      )}

      {paginacion && paginacion.total_paginas > 1 && (
        <nav className="mt-8 flex items-center justify-between" aria-label="Paginación">
          <button
            type="button"
            disabled={pagina <= 1}
            onClick={() => cambiar({ pagina: String(pagina - 1) })}
            className="border-2 border-tinta px-4 py-2 font-bold disabled:cursor-not-allowed disabled:opacity-40"
          >
            Anterior
          </button>
          <p className="text-sm text-tinta-suave tabular-nums">
            Página {paginacion.pagina} de {paginacion.total_paginas}
          </p>
          <button
            type="button"
            disabled={pagina >= paginacion.total_paginas}
            onClick={() => cambiar({ pagina: String(pagina + 1) })}
            className="border-2 border-tinta px-4 py-2 font-bold disabled:cursor-not-allowed disabled:opacity-40"
          >
            Siguiente
          </button>
        </nav>
      )}
    </section>
  )
}
