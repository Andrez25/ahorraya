import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { useAhorrosDestacados } from '../api/destacados'
import { IconoChevron, IconoFlecha } from '../componentes/Iconos'
import Marca from '../componentes/Marca'
import TarjetaAhorro from '../componentes/TarjetaAhorro'
import { LONGITUD_MAXIMA_BUSQUEDA, LONGITUD_MINIMA_BUSQUEDA, rutaBusqueda } from '../lib/busqueda'

const SUGERENCIAS = ['arroz', 'aceite', 'leche', 'huevos', 'café', 'detergente']

const POSICIONES_FLOTANTES = [
  'order-2 mt-0 w-[158px] sm:w-[188px]',
  'order-1 mt-6 w-[158px] sm:mt-8 sm:w-[188px]',
  'order-3 mt-11 hidden w-[188px] sm:block',
]

export default function Inicio() {
  const [texto, setTexto] = useState('')
  const navegar = useNavigate()
  const { ahorros, cargando } = useAhorrosDestacados()
  const flotantes = ahorros.slice(0, 3)
  const cuadricula = ahorros.slice(3, 7)

  function buscar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    const limpio = texto.trim()
    if (limpio.length < LONGITUD_MINIMA_BUSQUEDA) return
    void navegar(rutaBusqueda({ q: limpio }))
  }

  return (
    <>
      <section className="pb-14 pt-2 text-center sm:pt-6">
        {(cargando || flotantes.length > 0) && (
          <div className="mx-auto flex h-[300px] max-w-3xl items-start justify-center gap-3 sm:h-[330px] sm:gap-4">
            {flotantes.map((ahorro, indice) => (
              <TarjetaAhorro key={ahorro.grupo.ean} ahorro={ahorro} className={POSICIONES_FLOTANTES[indice]} />
            ))}
          </div>
        )}

        <h1 aria-label="AhorraYa">
          <Marca grande />
        </h1>
        <p className="mt-3 text-tinta-suave">¿Dónde está más barato hoy? Compara tu mercado entre supermercados.</p>

        <form
          onSubmit={buscar}
          role="search"
          className="mx-auto mt-6 flex h-[58px] max-w-[620px] items-center rounded-full border border-tinta/10 bg-superficie py-1 pl-6 pr-1 shadow-[var(--sombra-sm)] focus-within:outline focus-within:outline-2 focus-within:outline-offset-2 focus-within:outline-tinta"
        >
          <label htmlFor="busqueda" className="sr-only">
            Producto a buscar
          </label>
          <input
            id="busqueda"
            type="search"
            value={texto}
            onChange={(evento) => setTexto(evento.target.value)}
            placeholder="¿Qué quieres comprar hoy?"
            autoComplete="off"
            maxLength={LONGITUD_MAXIMA_BUSQUEDA}
            className="min-w-0 flex-1 bg-transparent text-base outline-none placeholder:text-tinta-suave"
          />
          <button
            type="submit"
            aria-label="Buscar precios"
            className="grid h-12 w-12 shrink-0 place-items-center rounded-full bg-primario text-sobre-primario transition hover:brightness-110 active:translate-y-px"
          >
            <IconoFlecha className="h-5 w-5" />
          </button>
        </form>

        <p className="sr-only">Prueba con alguna de estas búsquedas</p>
        <div className="mt-5 flex flex-wrap justify-center gap-2.5">
          {SUGERENCIAS.map((palabra) => (
            <Link
              key={palabra}
              to={rutaBusqueda({ q: palabra })}
              className="pildora"
            >
              {palabra}
            </Link>
          ))}
        </div>
      </section>

      {cuadricula.length > 0 && (
        <section>
          <h2 className="mb-6 flex items-center gap-1.5 text-xl font-semibold tracking-[-0.05em]">
            Ahorros de hoy <IconoChevron className="h-4 w-4" />
          </h2>
          <div className="grid grid-cols-2 gap-3 sm:gap-4 lg:grid-cols-4">
            {cuadricula.map((ahorro) => (
              <TarjetaAhorro key={ahorro.grupo.ean} ahorro={ahorro} className="block" />
            ))}
          </div>
        </section>
      )}
    </>
  )
}
