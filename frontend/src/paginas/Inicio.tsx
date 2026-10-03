import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'

const sugerencias = ['arroz', 'aceite', 'leche', 'huevos', 'café', 'detergente']

export default function Inicio() {
  const [texto, setTexto] = useState('')
  const navegar = useNavigate()

  function buscar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    const limpio = texto.trim()
    if (limpio.length < 2) return
    void navegar({ pathname: '/buscar', search: `?${new URLSearchParams({ q: limpio }).toString()}` })
  }

  return (
    <section className="pt-10 sm:pt-20">
      <h1 className="max-w-2xl text-5xl font-extrabold leading-[1.05] tracking-tight sm:text-7xl">
        ¿Dónde está más barato hoy?
      </h1>
      <p className="mt-5 max-w-xl text-lg text-tinta-suave">
        Escribe lo que vas a comprar y compara el precio entre supermercados, incluso por kilo o por litro.
      </p>

      <form onSubmit={buscar} role="search" className="mt-10 flex flex-col gap-3 sm:flex-row">
        <label htmlFor="busqueda" className="sr-only">
          Producto a buscar
        </label>
        <input
          id="busqueda"
          type="search"
          value={texto}
          onChange={(evento) => setTexto(evento.target.value)}
          placeholder="Arroz, aceite, leche…"
          autoComplete="off"
          maxLength={100}
          className="min-w-0 flex-1 border-2 border-tinta bg-superficie px-5 py-4 text-xl placeholder:text-tinta-suave"
        />
        <button
          type="submit"
          className="bg-tinta px-8 py-4 text-xl font-bold text-papel hover:bg-tinta/90 active:translate-y-px"
        >
          Buscar precios
        </button>
      </form>

      <p className="mt-6 text-tinta-suave">
        Prueba con:{' '}
        {sugerencias.map((palabra, indice) => (
          <span key={palabra}>
            <Link
              to={{ pathname: '/buscar', search: `?${new URLSearchParams({ q: palabra }).toString()}` }}
              className="font-semibold text-tinta underline decoration-marcador decoration-4 underline-offset-4 hover:bg-marcador hover:text-sobre-marcador"
            >
              {palabra}
            </Link>
            {indice < sugerencias.length - 1 ? ', ' : ''}
          </span>
        ))}
      </p>
    </section>
  )
}
