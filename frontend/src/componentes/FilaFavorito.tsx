import { Link } from 'react-router'
import type { Favorito } from '../api/tipos'
import { nombreUnidad, pesos, rutaHistorial, textoMedida, tituloProducto } from '../lib/formato'
import AccionesProducto from './AccionesProducto'

interface Props {
  favorito: Favorito
}

export default function FilaFavorito({ favorito }: Props) {
  const { unidad_medida: unidad, cantidad, precio_por_unidad: porUnidad, mejor_oferta: mejor } = favorito
  const medida = unidad && cantidad ? textoMedida(cantidad, unidad) : null
  const nombre = tituloProducto(favorito.nombre)

  return (
    <li className="flex items-end gap-3 border-b border-dashed border-borde py-4">
      <div className="min-w-0">
        <a
          href={favorito.url}
          target="_blank"
          rel="noopener noreferrer"
          className="block text-lg font-semibold leading-snug hover:underline"
        >
          {nombre}
        </a>
        <p className="mt-1 text-sm text-tinta-suave">
          {favorito.tienda_nombre}
          {medida ? ` · ${medida}` : ''}
          {!favorito.disponible ? ' · Agotado' : ''}
          {' · '}
          <Link
            to={rutaHistorial(favorito.id, nombre, favorito.tienda_nombre)}
            className="underline underline-offset-2 hover:text-tinta"
          >
            Ver historial
          </Link>
        </p>
        {mejor && (
          <p className="mt-2 font-bold text-ahorro">
            En {mejor.tienda_nombre} cuesta {pesos(mejor.precio)}: ahorras {pesos(mejor.ahorro)}
          </p>
        )}
        <AccionesProducto productoId={favorito.id} precio={favorito.precio} />
      </div>

      <span
        aria-hidden="true"
        className="mb-2 hidden min-w-8 flex-1 border-b-2 border-dotted border-tinta-suave/40 sm:block"
      />

      <div className="ml-auto shrink-0 text-right">
        <p className="text-2xl font-extrabold tabular-nums">{pesos(favorito.precio)}</p>
        {porUnidad !== null && unidad !== null && (
          <p className="text-sm tabular-nums text-tinta-suave">
            {pesos(porUnidad)} por {nombreUnidad(unidad)}
          </p>
        )}
      </div>
    </li>
  )
}
