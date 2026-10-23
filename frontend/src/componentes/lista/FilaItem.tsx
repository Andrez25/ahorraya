import { useGuardarItem, useQuitarItem } from '../../api/cuenta'
import type { ItemLista } from '../../api/tipos'
import { mensajeDeError } from '../../lib/errores'
import { pesos, tituloProducto } from '../../lib/formato'
import { CANTIDAD_MAXIMA, CANTIDAD_MINIMA, esCantidadValida } from '../../lib/validacion'

interface Props {
  listaId: number
  item: ItemLista
}

export default function FilaItem({ listaId, item }: Props) {
  const guardar = useGuardarItem()
  const quitar = useQuitarItem()
  const nombre = tituloProducto(item.nombre)
  const estaOcupado = guardar.isPending || quitar.isPending
  const errorAccion = guardar.error ?? quitar.error

  function cambiarCantidad(cantidad: number) {
    if (!esCantidadValida(cantidad)) return
    guardar.mutate({ listaId, productoId: item.id, cantidad })
  }

  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-2 tarjeta-fila">
      <div className="min-w-0 basis-full sm:flex-1 sm:basis-0">
        <a
          href={item.url}
          target="_blank"
          rel="noopener noreferrer"
          className="block text-lg font-semibold leading-snug hover:underline"
        >
          {nombre}
        </a>
        <p className="mt-1 text-sm text-tinta-suave">
          {item.tienda_nombre} · {pesos(item.precio)} c/u
        </p>
        {errorAccion && (
          <p className="mt-1 text-sm font-semibold text-alerta" role="alert">
            {mensajeDeError(errorAccion, 'No pudimos actualizar la lista.')}
          </p>
        )}
      </div>

      <div className="flex items-center gap-2" role="group" aria-label={`Cantidad de ${nombre}`}>
        <button
          type="button"
          disabled={estaOcupado || item.cantidad <= CANTIDAD_MINIMA}
          onClick={() => cambiarCantidad(item.cantidad - 1)}
          aria-label="Menos"
          className="boton-mini"
        >
          −
        </button>
        <span className="w-8 text-center text-lg font-semibold tabular-nums" aria-live="polite">
          {item.cantidad}
        </span>
        <button
          type="button"
          disabled={estaOcupado || item.cantidad >= CANTIDAD_MAXIMA}
          onClick={() => cambiarCantidad(item.cantidad + 1)}
          aria-label="Más"
          className="boton-mini"
        >
          +
        </button>
      </div>

      <p className="w-28 text-right text-xl font-semibold tabular-nums">{pesos(item.subtotal)}</p>

      <button
        type="button"
        disabled={estaOcupado}
        onClick={() => quitar.mutate({ listaId, productoId: item.id })}
        className="text-sm underline underline-offset-2 hover:text-alerta disabled:opacity-40"
      >
        Quitar
      </button>
    </li>
  )
}
