import { Link } from 'react-router'
import type { Producto } from '../api/tipos'
import { nombreUnidad, pesos, rutaHistorial, textoMedida, tituloProducto } from '../lib/formato'
import AccionesProducto from './AccionesProducto'

interface Props {
  producto: Producto
  masBarato: boolean
  destacarPorUnidad: boolean
}

export default function FilaProducto({ producto, masBarato, destacarPorUnidad }: Props) {
  const { unidad_medida: unidad, cantidad, precio_por_unidad: porUnidad } = producto
  const medida = unidad && cantidad ? textoMedida(cantidad, unidad) : null
  const hayPorUnidad = porUnidad !== null && unidad !== null
  const principalEsUnidad = destacarPorUnidad && hayPorUnidad
  const nombre = tituloProducto(producto.nombre)

  return (
    <li className="flex items-end gap-3 border-b border-dashed border-borde py-4">
      <div className="min-w-0">
        <a
          href={producto.url}
          target="_blank"
          rel="noopener noreferrer"
          className="block text-lg font-semibold leading-snug hover:underline"
        >
          {nombre}
        </a>
        <p className="mt-1 text-sm text-tinta-suave">
          {producto.tienda_nombre}
          {medida ? ` · ${medida}` : ''}
          {!producto.disponible ? ' · Agotado' : ''}
          {' · '}
          <Link
            to={rutaHistorial(producto.id, nombre, producto.tienda_nombre)}
            className="underline underline-offset-2 hover:text-tinta"
          >
            Ver historial
          </Link>
        </p>
        <AccionesProducto productoId={producto.id} precio={producto.precio} />
      </div>

      <span
        aria-hidden="true"
        className="mb-2 hidden min-w-8 flex-1 border-b-2 border-dotted border-tinta-suave/40 sm:block"
      />

      <div className={`ml-auto shrink-0 text-right ${masBarato ? 'bg-marcador px-3 py-2' : ''}`}>
        {masBarato && <p className="text-sm font-bold">Más barato</p>}
        {principalEsUnidad ? (
          <>
            <p className="text-2xl font-extrabold tabular-nums">
              {pesos(porUnidad)}
              <span className="ml-1 text-base font-semibold">por {nombreUnidad(unidad)}</span>
            </p>
            <p className={`text-sm tabular-nums ${masBarato ? 'text-tinta' : 'text-tinta-suave'}`}>
              Cuesta {pesos(producto.precio)}
            </p>
          </>
        ) : (
          <>
            <p className="text-2xl font-extrabold tabular-nums">{pesos(producto.precio)}</p>
            {hayPorUnidad && (
              <p className={`text-sm tabular-nums ${masBarato ? 'text-tinta' : 'text-tinta-suave'}`}>
                {pesos(porUnidad)} por {nombreUnidad(unidad)}
              </p>
            )}
          </>
        )}
      </div>
    </li>
  )
}
