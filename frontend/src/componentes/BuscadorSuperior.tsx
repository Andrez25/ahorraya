import { useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate } from 'react-router'
import { LONGITUD_MAXIMA_BUSQUEDA, LONGITUD_MINIMA_BUSQUEDA, rutaBusqueda } from '../lib/busqueda'
import { IconoFlecha } from './Iconos'

interface Props {
  inicial: string
  enComparar: boolean
  id: string
  className?: string
}

export default function BuscadorSuperior({ inicial, enComparar, id, className = '' }: Props) {
  const [texto, setTexto] = useState(inicial)
  const navegar = useNavigate()

  function buscar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    const limpio = texto.trim()
    if (limpio.length < LONGITUD_MINIMA_BUSQUEDA) return
    const ruta = rutaBusqueda({ q: limpio })
    void navegar(enComparar ? { ...ruta, pathname: '/comparar' } : ruta)
  }

  return (
    <form
      onSubmit={buscar}
      role="search"
      className={`flex min-h-12 items-center rounded-full border-[1.5px] border-borde-fuerte bg-superficie py-1 pl-5 pr-1 focus-within:border-tinta ${className}`}
    >
      <label htmlFor={id} className="sr-only">
        Buscar otro producto
      </label>
      <input
        id={id}
        type="search"
        value={texto}
        onChange={(evento) => setTexto(evento.target.value)}
        placeholder="Buscar otro producto…"
        autoComplete="off"
        maxLength={LONGITUD_MAXIMA_BUSQUEDA}
        className="min-w-0 flex-1 bg-transparent outline-none placeholder:text-tinta-suave"
      />
      <button
        type="submit"
        className="inline-flex min-h-10 shrink-0 items-center gap-1.5 rounded-full bg-marcador px-4 font-semibold text-sobre-marcador transition hover:brightness-105"
      >
        Buscar
        <IconoFlecha className="h-4 w-4" />
      </button>
    </form>
  )
}
