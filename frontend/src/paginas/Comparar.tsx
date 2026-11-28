import { Link, useSearchParams } from 'react-router'
import { useCompararProductos } from '../api/catalogo'
import GrupoComparado from '../componentes/GrupoComparado'
import Paginador from '../componentes/Paginador'
import AvisoIngresar from '../componentes/AvisoIngresar'
import PestanasBusqueda from '../componentes/PestanasBusqueda'
import PanelMiLista from '../componentes/lista/PanelMiLista'
import { leerPagina, rutaBusqueda } from '../lib/busqueda'
import { numero } from '../lib/formato'

export default function Comparar() {
  const [parametros, fijarParametros] = useSearchParams()
  const q = parametros.get('q') ?? ''
  const pagina = leerPagina(parametros.get('pagina'))
  const consulta = useCompararProductos(q, pagina)

  const grupos = consulta.data?.datos ?? []
  const paginacion = consulta.data?.paginacion
  const buscable = q.trim().length >= 2

  function cambiarPagina(siguiente: number) {
    const nuevos = new URLSearchParams(parametros)
    nuevos.set('pagina', String(siguiente))
    fijarParametros(nuevos)
  }

  return (
    <div className="lg:grid lg:grid-cols-[minmax(0,1fr)_360px] lg:items-start lg:gap-8">
      <section className="min-w-0">
        <h1 className="mt-4 text-3xl font-bold tracking-tight sm:text-4xl">Precios de «{q}»</h1>
        <PestanasBusqueda q={q} />
        <AvisoIngresar />

        <p className="mt-5 max-w-2xl text-tinta-suave">
          Aquí aparecen solo productos idénticos, con el mismo código de barras, que se venden en más de una tienda.
          {paginacion && paginacion.total > 0 && (
            <>
              {' '}
              Encontramos {numero(paginacion.total)}, ordenados por cuánto puedes ahorrar.
            </>
          )}
        </p>

        {!buscable && <p className="mt-10 text-lg text-tinta-suave">Escribe al menos 2 letras para buscar un producto.</p>}

        {consulta.isPending && buscable && (
          <p className="mt-10 text-lg text-tinta-suave" role="status">
            Comparando tiendas…
          </p>
        )}

        {consulta.isError && (
          <div className="mt-10 tarjeta p-4" role="alert">
            <p className="font-semibold text-alerta">No pudimos comparar los precios</p>
            <p className="mt-1">{consulta.error.message}</p>
            <button
              type="button"
              onClick={() => void consulta.refetch()}
              className="mt-3 boton boton-sm"
            >
              Intentar de nuevo
            </button>
          </div>
        )}

        {consulta.isSuccess && grupos.length === 0 && (
          <div className="mt-10 max-w-xl">
            <p className="text-lg">No encontramos el mismo producto en varias tiendas para «{q}».</p>
            <p className="mt-2 text-tinta-suave">
              Pasa seguido con las marcas propias de una tienda. Mira todos los precios y compara por kilo o por litro.
            </p>
            <Link
              to={rutaBusqueda({ q, orden: 'precio_unidad' })}
              className="mt-4 boton"
            >
              Comparar por kilo o litro
            </Link>
          </div>
        )}

        {grupos.length > 0 && (
          <ol className={`mt-4 ${consulta.isPlaceholderData ? 'opacity-60' : ''}`}>
            {grupos.map((grupo) => (
              <GrupoComparado key={grupo.ean} grupo={grupo} />
            ))}
          </ol>
        )}

        {paginacion && <Paginador pagina={pagina} totalPaginas={paginacion.total_paginas} alCambiar={cambiarPagina} />}
      </section>
      <aside aria-label="Mi lista" className="hidden lg:sticky lg:top-40 lg:mt-4 lg:block xl:top-24">
        <PanelMiLista />
      </aside>
    </div>
  )
}
