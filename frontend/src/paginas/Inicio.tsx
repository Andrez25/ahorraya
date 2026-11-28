import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { useAhorrosDestacados } from '../api/destacados'
import { IconoFlecha } from '../componentes/Iconos'
import TarjetaAhorro from '../componentes/TarjetaAhorro'
import { LONGITUD_MAXIMA_BUSQUEDA, LONGITUD_MINIMA_BUSQUEDA, rutaBusqueda } from '../lib/busqueda'

const SUGERENCIAS = ['arroz', 'aceite', 'leche', 'huevos', 'café', 'detergente']

const PASOS_AHORRO = [
  { numero: 1, titulo: 'Busca', texto: 'Escribe el producto que necesitas, por ejemplo «arroz» o «leche».' },
  { numero: 2, titulo: 'Compara', texto: 'Te mostramos en qué tienda sale más barato y cuánto cuesta por kilo o litro.' },
  { numero: 3, titulo: 'Ahorra', texto: 'Arma tu lista y mira en qué supermercado te sale más barata la compra completa.' },
]

export default function Inicio() {
  const [texto, setTexto] = useState('')
  const navegar = useNavigate()
  const { ahorros } = useAhorrosDestacados()
  const destacados = ahorros.slice(0, 8)

  function buscar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    const limpio = texto.trim()
    if (limpio.length < LONGITUD_MINIMA_BUSQUEDA) return
    void navegar(rutaBusqueda({ q: limpio }))
  }

  return (
    <>
      <section className="tarjeta mt-4 px-6 py-10 text-center sm:px-10 sm:py-14">
        <h1 className="text-3xl font-bold leading-tight tracking-tight sm:text-5xl">¿Qué vas a comprar hoy?</h1>
        <p className="mx-auto mt-3 max-w-xl text-lg text-tinta-suave">
          Escribe un producto y te decimos en qué supermercado sale más barato.
        </p>

        <form
          onSubmit={buscar}
          role="search"
          className="mx-auto mt-8 flex max-w-[680px] flex-col gap-3 sm:flex-row sm:items-center sm:rounded-full sm:border-[1.5px] sm:border-borde-fuerte sm:bg-superficie sm:p-1.5 sm:pl-6 sm:shadow-[var(--sombra-sm)] sm:focus-within:border-tinta"
        >
          <label htmlFor="busqueda" className="sr-only">
            Producto a buscar
          </label>
          <input
            id="busqueda"
            type="search"
            value={texto}
            onChange={(evento) => setTexto(evento.target.value)}
            placeholder="Ej: arroz, leche, aceite…"
            autoComplete="off"
            maxLength={LONGITUD_MAXIMA_BUSQUEDA}
            className="campo w-full text-lg sm:min-h-12 sm:flex-1 sm:border-0 sm:bg-transparent sm:px-0 sm:outline-none"
          />
          <button type="submit" className="boton-marcador shrink-0 text-lg">
            Buscar precios
            <IconoFlecha className="h-5 w-5" />
          </button>
        </form>

        <p className="mt-8 text-sm font-semibold uppercase tracking-wider text-tinta-suave">Lo más buscado</p>
        <div className="mt-3 flex flex-wrap justify-center gap-2.5">
          {SUGERENCIAS.map((palabra) => (
            <Link key={palabra} to={rutaBusqueda({ q: palabra })} className="pildora">
              {palabra}
            </Link>
          ))}
        </div>
      </section>

      <section className="mt-12">
        <h2 className="text-2xl font-bold tracking-tight">Ahorra en 3 pasos</h2>
        <ol className="mt-5 grid gap-4 md:grid-cols-3">
          {PASOS_AHORRO.map((paso) => (
            <li key={paso.numero} className="tarjeta px-6 py-6">
              <span className="grid h-11 w-11 place-items-center rounded-full bg-marcador text-lg font-bold text-sobre-marcador">
                {paso.numero}
              </span>
              <h3 className="mt-4 text-xl font-bold">{paso.titulo}</h3>
              <p className="mt-1.5 text-tinta-suave">{paso.texto}</p>
            </li>
          ))}
        </ol>
      </section>

      {destacados.length > 0 && (
        <section className="mt-12">
          <h2 className="text-2xl font-bold tracking-tight">Ahorros de hoy</h2>
          <p className="mt-1 text-tinta-suave">El mismo producto, más barato en otra tienda.</p>
          <div className="mt-5 grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4">
            {destacados.map((ahorro) => (
              <TarjetaAhorro key={ahorro.grupo.ean} ahorro={ahorro} className="block" />
            ))}
          </div>
        </section>
      )}
    </>
  )
}
