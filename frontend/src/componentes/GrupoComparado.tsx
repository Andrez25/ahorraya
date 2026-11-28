import { Link } from 'react-router'
import type { GrupoComparado as Grupo } from '../api/tipos'
import { pesos, porcentajeAhorro, rutaHistorial, textoMedida, tituloProducto } from '../lib/formato'
import AccionesProducto from './AccionesProducto'

interface Props {
  grupo: Grupo
}

export default function GrupoComparado({ grupo }: Props) {
  const nombre = tituloProducto(grupo.nombre)
  const masBarata = grupo.ofertas[0]
  const porcentaje = porcentajeAhorro(grupo.ahorro, grupo.precio_maximo)
  const medida =
    masBarata?.unidad_medida && masBarata.cantidad ? textoMedida(masBarata.cantidad, masBarata.unidad_medida) : null
  const hayAhorro = grupo.ahorro > 0 && masBarata

  return (
    <li className="tarjeta mt-5 overflow-hidden">
      <div className="px-6 pt-6 sm:px-8">
        <h2 className="text-2xl font-bold leading-snug">{nombre}</h2>
        {medida && <p className="mt-1 text-tinta-suave">{medida}</p>}
      </div>

      {hayAhorro ? (
        <div className="tarjeta-destacada mx-4 mt-5 flex flex-wrap items-center justify-between gap-4 sm:mx-6">
          <div>
            <p className="text-sm font-semibold uppercase tracking-wider text-sobre-destacado-suave">Donde sale más barato</p>
            <p className="mt-1 text-2xl font-bold sm:text-3xl">
              {masBarata.tienda_nombre} · <span className="tabular-nums">{pesos(masBarata.precio)}</span>
            </p>
          </div>
          <p className="pildora-ahorro text-lg">
            Ahorras {pesos(grupo.ahorro)} ({porcentaje} %)
          </p>
        </div>
      ) : (
        <p className="mx-6 mt-4 rounded-[22px] bg-papel px-5 py-4 font-semibold sm:mx-8">
          Cuesta lo mismo en todas las tiendas.
        </p>
      )}

      <ul className="mt-2 px-6 pb-4 sm:px-8">
        {grupo.ofertas.map((oferta, indice) => {
          const esLaMejor = indice === 0 && grupo.ahorro > 0
          return (
            <li
              key={oferta.producto_id}
              className="flex flex-col gap-2 border-t border-borde py-4 first:border-t-0 sm:flex-row sm:flex-wrap sm:items-center sm:justify-between sm:gap-x-4 sm:gap-y-2"
            >
              <div className="min-w-0">
                <a href={oferta.url} target="_blank" rel="noopener noreferrer" className="text-lg font-semibold hover:underline">
                  {oferta.tienda_nombre}
                </a>
                {esLaMejor && <span className="etiqueta-ahorro ml-2 align-middle">La más barata</span>}
                <p className="text-tinta-suave">
                  {!oferta.disponible ? 'Agotado · ' : ''}
                  <Link
                    to={rutaHistorial(oferta.producto_id, nombre, oferta.tienda_nombre)}
                    className="font-medium underline underline-offset-2 hover:text-tinta"
                  >
                    Ver historial
                  </Link>
                </p>
                <AccionesProducto productoId={oferta.producto_id} precio={oferta.precio} />
              </div>

              <p className={`shrink-0 text-2xl font-bold tabular-nums ${esLaMejor ? 'text-ahorro' : ''}`}>
                {pesos(oferta.precio)}
              </p>
            </li>
          )
        })}
      </ul>
    </li>
  )
}
