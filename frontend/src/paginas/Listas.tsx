import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useNavigate } from 'react-router'
import { useCrearLista, useListas } from '../api/cuenta'
import AvisoError from '../componentes/AvisoError'
import Campo from '../componentes/Campo'
import { mensajeDeError } from '../lib/errores'

const formatoFecha = new Intl.DateTimeFormat('es-CO', { day: 'numeric', month: 'short', year: 'numeric' })

export default function Listas() {
  const listas = useListas()
  const crear = useCrearLista()
  const navegar = useNavigate()
  const [nombre, setNombre] = useState('')
  const [errorNombre, setErrorNombre] = useState<string | null>(null)

  const datos = listas.data?.datos ?? []

  async function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    const limpio = nombre.trim().replace(/\s+/g, ' ')
    if (limpio.length < 1 || limpio.length > 100) {
      setErrorNombre('Escribe un nombre de hasta 100 caracteres.')
      return
    }
    setErrorNombre(null)

    try {
      const lista = await crear.mutateAsync(limpio)
      setNombre('')
      void navegar(`/listas/${lista.id}`)
    } catch {
      return
    }
  }

  return (
    <section className="pt-10">
      <h1 className="text-4xl font-extrabold tracking-tight">Listas de mercado</h1>
      <p className="mt-3 max-w-xl text-tinta-suave">
        Arma tu lista y mira en qué tienda te sale más barata toda la compra.
      </p>

      <form onSubmit={enviar} noValidate className="mt-8 flex max-w-xl flex-col gap-3 sm:flex-row sm:items-end">
        <div className="flex-1">
          <Campo
            id="nueva-lista"
            etiqueta="Nombre de la lista nueva"
            valor={nombre}
            alCambiar={setNombre}
            error={errorNombre}
            maxLength={100}
          />
        </div>
        <button
          type="submit"
          disabled={crear.isPending}
          className="bg-tinta px-6 py-3 text-lg font-bold text-papel hover:bg-tinta/90 disabled:opacity-60"
        >
          {crear.isPending ? 'Creando…' : 'Crear lista'}
        </button>
      </form>
      {crear.isError && (
        <div className="mt-4 max-w-xl">
          <AvisoError titulo="No pudimos crear la lista" mensaje={mensajeDeError(crear.error, 'Inténtalo de nuevo.')} />
        </div>
      )}

      {listas.isPending && (
        <p className="mt-10 text-lg text-tinta-suave" role="status">
          Cargando tus listas…
        </p>
      )}
      {listas.isError && (
        <div className="mt-10">
          <AvisoError titulo="No pudimos traer tus listas" mensaje={mensajeDeError(listas.error, 'Inténtalo de nuevo.')} />
        </div>
      )}
      {listas.isSuccess && datos.length === 0 && (
        <p className="mt-10 text-lg text-tinta-suave">Todavía no tienes listas. Crea la primera arriba.</p>
      )}

      {datos.length > 0 && (
        <ul className="mt-10 border-t border-dashed border-borde">
          {datos.map((lista) => (
            <li key={lista.id} className="flex items-end justify-between gap-4 border-b border-dashed border-borde py-4">
              <div>
                <Link to={`/listas/${lista.id}`} className="text-xl font-semibold hover:underline">
                  {lista.nombre}
                </Link>
                <p className="mt-1 text-sm text-tinta-suave">
                  Actualizada el {formatoFecha.format(new Date(lista.actualizado_en))}
                </p>
              </div>
              <p className="shrink-0 font-semibold tabular-nums">
                {lista.cantidad_items} {lista.cantidad_items === 1 ? 'producto' : 'productos'}
              </p>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
