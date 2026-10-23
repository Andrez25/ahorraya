import type { PuntoHistorial } from '../../api/tipos'
import { pesos } from '../../lib/formato'

interface Props {
  puntos: PuntoHistorial[]
}

function Dato({ etiqueta, valor, esAhorro = false }: { etiqueta: string; valor: number; esAhorro?: boolean }) {
  return (
    <div className="flex items-baseline justify-between gap-3 sm:block">
      <dt className="text-sm text-tinta-suave">{etiqueta}</dt>
      <dd className={`text-2xl font-semibold tabular-nums ${esAhorro ? 'text-ahorro' : ''}`}>{pesos(valor)}</dd>
    </div>
  )
}

export default function ResumenPrecios({ puntos }: Props) {
  const precios = puntos.map((punto) => punto.precio)
  const ultimo = puntos.at(-1)
  if (!ultimo) return null

  return (
    <dl className="tarjeta mt-8 grid grid-cols-1 gap-3 p-5 sm:grid-cols-3">
      <Dato etiqueta="Precio actual" valor={ultimo.precio} />
      <Dato etiqueta="El más bajo" valor={Math.min(...precios)} esAhorro />
      <Dato etiqueta="El más alto" valor={Math.max(...precios)} />
    </dl>
  )
}
