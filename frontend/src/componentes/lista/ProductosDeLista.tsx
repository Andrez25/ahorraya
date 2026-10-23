import { Link } from 'react-router'
import { useComparacionLista } from '../../api/cuenta'
import type { ItemLista } from '../../api/tipos'
import { mensajeDeError } from '../../lib/errores'
import { pesos } from '../../lib/formato'
import AvisoError from '../AvisoError'
import ComparacionDeLista from '../ComparacionDeLista'
import FilaItem from './FilaItem'

interface Props {
  listaId: number
  items: ItemLista[]
}

function ListaVacia() {
  return (
    <div className="mt-8 max-w-md">
      <p className="text-lg">Esta lista está vacía.</p>
      <p className="mt-2 text-tinta-suave">Busca un producto y usa «Agregar a lista» para sumarlo aquí.</p>
      <Link to="/" className="mt-4 boton">
        Buscar productos
      </Link>
    </div>
  )
}

export default function ProductosDeLista({ listaId, items }: Props) {
  const tieneItems = items.length > 0
  const comparacion = useComparacionLista(listaId, tieneItems)
  const total = items.reduce((suma, item) => suma + item.subtotal, 0)

  if (!tieneItems) return <ListaVacia />

  return (
    <>
      <ol className="mt-8 lista-tarjetas">
        {items.map((item) => (
          <FilaItem key={item.id} listaId={listaId} item={item} />
        ))}
      </ol>
      <p className="mt-4 text-right text-lg">
        Total según el precio de cada producto: <span className="font-semibold tabular-nums">{pesos(total)}</span>
      </p>

      {comparacion.isPending && (
        <p className="mt-10 text-lg text-tinta-suave" role="status">
          Comparando tiendas…
        </p>
      )}
      {comparacion.isError && (
        <div className="mt-10">
          <AvisoError titulo="No pudimos comparar las tiendas" mensaje={mensajeDeError(comparacion.error, 'Inténtalo de nuevo.')} />
        </div>
      )}
      {comparacion.data && <ComparacionDeLista comparacion={comparacion.data.datos} />}
    </>
  )
}
