import type { Orden, Paginacion, Unidad } from '../../api/tipos'
import { ORDENES, UNIDADES } from '../../lib/busqueda'
import { numero } from '../../lib/formato'
import Selector from '../Selector'

interface Props {
  orden: Orden
  unidad: Unidad | ''
  paginacion?: Paginacion
  alCambiarOrden: (orden: string) => void
  alCambiarUnidad: (unidad: string) => void
}

function textoTotal(total: number): string {
  return `${numero(total)} ${total === 1 ? 'producto' : 'productos'}`
}

export default function FiltrosBusqueda({ orden, unidad, paginacion, alCambiarOrden, alCambiarUnidad }: Props) {
  return (
    <div className="mt-6 flex flex-wrap items-end gap-4">
      <Selector id="orden" etiqueta="Ordenar por" valor={orden} opciones={ORDENES} alCambiar={alCambiarOrden} />
      {unidad && <Selector id="unidad" etiqueta="Comparar" valor={unidad} opciones={UNIDADES} alCambiar={alCambiarUnidad} />}
      {paginacion && (
        <p className="ml-auto text-sm text-tinta-suave" aria-live="polite">
          {textoTotal(paginacion.total)}
        </p>
      )}
    </div>
  )
}
