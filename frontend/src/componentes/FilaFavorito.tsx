import { Link } from 'react-router'
import { useAlternarFavorito } from '../api/cuenta'
import type { Favorito } from '../api/tipos'
import { mensajeDeError } from '../lib/errores'
import { nombreUnidad, pesos, rutaHistorial, textoMedida, tituloProducto } from '../lib/formato'
import AccionesProducto from './AccionesProducto'

interface Props {
  favorito: Favorito
}

export default function FilaFavorito({ favorito }: Props) {
  const { unidad_medida: unidad, cantidad, precio_por_unidad: porUnidad, mejor_oferta: mejor } = favorito
  const medida = unidad && cantidad ? textoMedida(cantidad, unidad) : null
  const nombre = tituloProducto(favorito.nombre)
  const quitar = useAlternarFavorito()

  return (
    <li className="flex flex-col gap-3 tarjeta-fila sm:flex-row sm:items-center sm:justify-between">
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
          <p className="mt-2 font-semibold text-ahorro">
            En {mejor.tienda_nombre} cuesta {pesos(mejor.precio)}: ahorras {pesos(mejor.ahorro)}
          </p>
        )}
        <AccionesProducto productoId={favorito.id} precio={favorito.precio} conFavorito={false} />
        {quitar.isError && (
          <p className="mt-2 text-sm font-semibold text-alerta" role="alert">
            {mensajeDeError(quitar.error, 'No pudimos quitar el producto de tus favoritos.')}
          </p>
        )}
      </div>

      <div className="flex shrink-0 flex-col items-end gap-3 sm:ml-auto">
        <div className="text-right">
          <p className="text-2xl font-bold tabular-nums">{pesos(favorito.precio)}</p>
          {porUnidad !== null && unidad !== null && (
            <p className="text-sm tabular-nums text-tinta-suave">
              {pesos(porUnidad)} por {nombreUnidad(unidad)}
            </p>
          )}
        </div>
        <button
          type="button"
          disabled={quitar.isPending}
          onClick={() => quitar.mutate({ productoId: favorito.id, esFavorito: true })}
          aria-label={`Quitar ${nombre} de favoritos`}
          className="boton-chico text-alerta hover:border-alerta disabled:opacity-50"
        >
          <span aria-hidden="true">✕</span>
          {quitar.isPending ? 'Quitando…' : 'Quitar de favoritos'}
        </button>
      </div>
    </li>
  )
}
