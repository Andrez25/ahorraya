import { Link } from 'react-router'
import type { GrupoComparado as Grupo, Oferta } from '../api/tipos'
import { nombreUnidad, pesos, porcentajeAhorro, rutaHistorial, textoMedida, tituloProducto } from '../lib/formato'
import AccionesProducto from './AccionesProducto'

interface Props {
  grupo: Grupo
}

function precioPorUnidad(oferta: Oferta): string | null {
  if (oferta.precio_por_unidad === null || oferta.unidad_medida === null) return null
  return `${pesos(oferta.precio_por_unidad)} por ${nombreUnidad(oferta.unidad_medida)}`
}

export default function GrupoComparado({ grupo }: Props) {
  const nombre = tituloProducto(grupo.nombre)
  const masBarata = grupo.ofertas[0]
  const masCara = grupo.ofertas[grupo.ofertas.length - 1]
  const porcentaje = porcentajeAhorro(grupo.ahorro, grupo.precio_maximo)
  const medida =
    masBarata?.unidad_medida && masBarata.cantidad ? textoMedida(masBarata.cantidad, masBarata.unidad_medida) : null
  const hayAhorro = grupo.ahorro > 0 && masBarata

  return (
    <li className="tarjeta mt-5 px-5 py-6 sm:px-7">
      <h2 className="text-2xl font-bold leading-snug">{nombre}</h2>
      {medida && <p className="mt-1 text-tinta-suave">{medida}</p>}

      {hayAhorro ? (
        <div className="tarjeta-destacada mt-5 flex flex-wrap items-center justify-between gap-4 sm:px-7">
          <div>
            <p className="text-sm font-semibold uppercase tracking-wider text-sobre-destacado-suave">Donde sale más barato</p>
            <p className="mt-1 text-2xl font-bold sm:text-3xl">
              {masBarata.tienda_nombre} · <span className="tabular-nums">{pesos(masBarata.precio)}</span>
            </p>
          </div>
          <p className="pildora-ahorro text-lg">
            Ahorras {pesos(grupo.ahorro)}
            {masCara && masCara !== masBarata ? ` frente a ${masCara.tienda_nombre}` : ''} ({porcentaje} %)
          </p>
        </div>
      ) : (
        <p className="mt-4 rounded-[22px] bg-papel px-5 py-4 font-semibold">Cuesta lo mismo en todas las tiendas.</p>
      )}

      <h3 className="mt-6 text-lg font-bold">Precio en cada tienda</h3>
      <div className="mt-2 overflow-x-auto">
        <table className="w-full text-left">
          <thead>
            <tr className="border-b-2 border-borde text-sm text-tinta-suave">
              <th scope="col" className="py-2 pr-3 font-semibold">
                Tienda
              </th>
              <th scope="col" className="hidden py-2 pr-3 text-right font-semibold sm:table-cell">
                Precio por kilo o litro
              </th>
              <th scope="col" className="py-2 text-right font-semibold">
                Precio
              </th>
            </tr>
          </thead>
          <tbody>
            {grupo.ofertas.map((oferta, indice) => {
              const esLaMejor = indice === 0 && grupo.ahorro > 0
              const porUnidad = precioPorUnidad(oferta)
              return (
                <tr key={oferta.producto_id} className={`border-b border-borde last:border-b-0 ${esLaMejor ? 'bg-papel' : ''}`}>
                  <td className="py-3.5 pl-2 pr-3 align-top">
                    <a
                      href={oferta.url}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="text-lg font-semibold hover:underline"
                    >
                      {oferta.tienda_nombre}
                    </a>
                    {esLaMejor && <span className="etiqueta-ahorro ml-2 align-middle">Más barato</span>}
                    <p className="text-sm text-tinta-suave">
                      {!oferta.disponible ? 'Agotado · ' : ''}
                      <Link
                        to={rutaHistorial(oferta.producto_id, nombre, oferta.tienda_nombre)}
                        className="font-medium underline underline-offset-2 hover:text-tinta"
                      >
                        Ver cómo ha cambiado el precio
                      </Link>
                    </p>
                    {porUnidad && <p className="text-sm tabular-nums text-tinta-suave sm:hidden">{porUnidad}</p>}
                  </td>
                  <td className="hidden py-3.5 pr-3 text-right align-top tabular-nums text-tinta-suave sm:table-cell">
                    {porUnidad ?? '—'}
                  </td>
                  <td
                    className={`py-3.5 pr-2 text-right align-top text-2xl font-bold tabular-nums ${esLaMejor ? 'text-ahorro' : ''}`}
                  >
                    {pesos(oferta.precio)}
                  </td>
                </tr>
              )
            })}
          </tbody>
        </table>
      </div>

      {masBarata && (
        <div className="mt-4">
          <p className="text-sm font-semibold text-tinta-suave">Con la opción más barata ({masBarata.tienda_nombre}) puedes:</p>
          <AccionesProducto productoId={masBarata.producto_id} precio={masBarata.precio} />
        </div>
      )}
    </li>
  )
}
