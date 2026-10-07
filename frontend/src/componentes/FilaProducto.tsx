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
    <li className="tarjeta-fila flex flex-col gap-3 sm:flex-row sm:flex-wrap sm:items-center sm:gap-x-4 sm:gap-y-3">
      <div className="min-w-0 flex-1 sm:basis-56">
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

      <div className="shrink-0 text-right sm:ml-auto">
        {masBarato && <span className="etiqueta-marcador mb-1">Más barato</span>}
        {principalEsUnidad ? (
          <>
            <p className="text-2xl font-semibold tabular-nums">
              {pesos(porUnidad)}
              <span className="ml-1 text-base font-semibold">por {nombreUnidad(unidad)}</span>
            </p>
            <p className="text-sm tabular-nums text-tinta-suave">
              Cuesta {pesos(producto.precio)}
            </p>
          </>
        ) : (
          <>
            <p className="text-2xl font-semibold tabular-nums">{pesos(producto.precio)}</p>
            {hayPorUnidad && (
              <p className="text-sm tabular-nums text-tinta-suave">
                {pesos(porUnidad)} por {nombreUnidad(unidad)}
              </p>
            )}
          </>
        )}
      </div>
    </li>
  )
}
