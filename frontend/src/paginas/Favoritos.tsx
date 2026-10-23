import { Link, useSearchParams } from 'react-router'
import { useFavoritos } from '../api/cuenta'
import AvisoError from '../componentes/AvisoError'
import FilaFavorito from '../componentes/FilaFavorito'
import Paginador from '../componentes/Paginador'
import { mensajeDeError } from '../lib/errores'
import { leerPagina } from '../lib/busqueda'

export default function Favoritos() {
  const [parametros, fijarParametros] = useSearchParams()
  const pagina = leerPagina(parametros.get('pagina'))
  const consulta = useFavoritos(pagina)

  const datos = consulta.data?.datos ?? []
  const paginacion = consulta.data?.paginacion

  function cambiarPagina(siguiente: number) {
    const nuevos = new URLSearchParams(parametros)
    nuevos.set('pagina', String(siguiente))
    fijarParametros(nuevos)
  }

  return (
    <section className="pt-10">
      <h1 className="text-4xl font-semibold tracking-tight">Favoritos</h1>
      <p className="mt-3 max-w-xl text-tinta-suave">
        Los productos que guardaste. Si alguno cuesta menos en otra tienda, te lo mostramos.
      </p>

      {consulta.isPending && (
        <p className="mt-10 text-lg text-tinta-suave" role="status">
          Cargando tus favoritos…
        </p>
      )}

      {consulta.isError && (
        <div className="mt-10">
          <AvisoError titulo="No pudimos traer tus favoritos" mensaje={mensajeDeError(consulta.error, 'Inténtalo de nuevo.')} />
        </div>
      )}

      {consulta.isSuccess && datos.length === 0 && (
        <div className="mt-10 max-w-md">
          <p className="text-lg">Todavía no tienes productos guardados.</p>
          <p className="mt-2 text-tinta-suave">Busca un producto y toca «Guardar» para verlo aquí.</p>
          <Link to="/" className="mt-4 boton">
            Buscar productos
          </Link>
        </div>
      )}

      {datos.length > 0 && (
        <ol className={`mt-8 lista-tarjetas ${consulta.isPlaceholderData ? 'opacity-60' : ''}`}>
          {datos.map((favorito) => (
            <FilaFavorito key={favorito.id} favorito={favorito} />
          ))}
        </ol>
      )}

      {paginacion && <Paginador pagina={pagina} totalPaginas={paginacion.total_paginas} alCambiar={cambiarPagina} />}
    </section>
  )
}
