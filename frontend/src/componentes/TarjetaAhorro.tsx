import { Link } from 'react-router'
import type { Ahorro } from '../api/destacados'
import { pesos, tituloProducto } from '../lib/formato'

interface Props {
  ahorro: Ahorro
  className?: string
}

export default function TarjetaAhorro({ ahorro, className = '' }: Props) {
  const { grupo, porcentaje } = ahorro
  const nombre = tituloProducto(grupo.nombre)
  const barata = grupo.ofertas[0]
  const cara = grupo.ofertas[grupo.ofertas.length - 1]
  if (!barata || !cara) return null

  return (
    <Link
      to={{ pathname: '/comparar', search: `?${new URLSearchParams({ q: nombre }).toString()}` }}
      className={`tarjeta p-2 text-left transition hover:-translate-y-0.5 ${className}`}
    >
      <div className="flex aspect-[4/3] flex-col items-center justify-center gap-1 rounded-[22px] bg-papel">
        <span className="text-5xl font-bold leading-none tracking-[-0.04em] tabular-nums text-ahorro">−{porcentaje} %</span>
        <span className="text-sm font-semibold text-tinta">ahorras {pesos(grupo.ahorro)}</span>
      </div>
      <h3 className="mx-2 mt-3 text-sm font-semibold leading-snug tracking-[-0.014em]">{nombre}</h3>
      <p className="mx-2 mb-3 mt-1 text-xs leading-snug tabular-nums text-tinta-suave">
        <span className="block">
          {barata.tienda_nombre} {pesos(barata.precio)}
        </span>
        <span className="block">
          {cara.tienda_nombre} {pesos(cara.precio)}
        </span>
      </p>
    </Link>
  )
}
