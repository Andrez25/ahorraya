import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import {
  useComparacionLista,
  useEliminarLista,
  useGuardarItem,
  useLista,
  useQuitarItem,
  useRenombrarLista,
} from '../api/cuenta'
import type { ItemLista } from '../api/tipos'
import AvisoError from '../componentes/AvisoError'
import Campo from '../componentes/Campo'
import ComparacionDeLista from '../componentes/ComparacionDeLista'
import { mensajeDeError } from '../lib/errores'
import { pesos, tituloProducto } from '../lib/formato'

function FilaItem({ listaId, item }: { listaId: number; item: ItemLista }) {
  const guardar = useGuardarItem()
  const quitar = useQuitarItem()
  const nombre = tituloProducto(item.nombre)

  function cambiar(cantidad: number) {
    if (cantidad < 1 || cantidad > 99) return
    guardar.mutate({ listaId, productoId: item.id, cantidad })
  }

  const ocupado = guardar.isPending || quitar.isPending

  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-2 border-b border-dashed border-borde py-4">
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
        {(guardar.isError || quitar.isError) && (
          <p className="mt-1 text-sm font-semibold text-alerta" role="alert">
            {mensajeDeError(guardar.error ?? quitar.error, 'No pudimos actualizar la lista.')}
          </p>
        )}
      </div>

      <div className="flex items-center gap-2" role="group" aria-label={`Cantidad de ${nombre}`}>
        <button
          type="button"
          disabled={ocupado || item.cantidad <= 1}
          onClick={() => cambiar(item.cantidad - 1)}
          aria-label="Menos"
          className="h-9 w-9 border-2 border-tinta font-bold hover:bg-tinta hover:text-papel disabled:opacity-40"
        >
          −
        </button>
        <span className="w-8 text-center text-lg font-bold tabular-nums" aria-live="polite">
          {item.cantidad}
        </span>
        <button
          type="button"
          disabled={ocupado || item.cantidad >= 99}
          onClick={() => cambiar(item.cantidad + 1)}
          aria-label="Más"
          className="h-9 w-9 border-2 border-tinta font-bold hover:bg-tinta hover:text-papel disabled:opacity-40"
        >
          +
        </button>
      </div>

      <p className="w-28 text-right text-xl font-extrabold tabular-nums">{pesos(item.subtotal)}</p>

      <button
        type="button"
        disabled={ocupado}
        onClick={() => quitar.mutate({ listaId, productoId: item.id })}
        className="text-sm underline underline-offset-2 hover:text-alerta disabled:opacity-40"
      >
        Quitar
      </button>
    </li>
  )
}

export default function ListaDetalle() {
  const { id } = useParams()
  const listaId = Number(id)
  const navegar = useNavigate()

  const detalle = useLista(listaId)
  const lista = detalle.data?.datos.lista
  const items = detalle.data?.datos.items ?? []
  const comparacion = useComparacionLista(listaId, items.length > 0)
  const renombrar = useRenombrarLista(listaId)
  const eliminar = useEliminarLista()

  const [nombre, setNombre] = useState<string | null>(null)
  const [errorNombre, setErrorNombre] = useState<string | null>(null)
  const [confirmando, setConfirmando] = useState(false)

  const total = items.reduce((suma, item) => suma + item.subtotal, 0)
  const nombreActual = nombre ?? lista?.nombre ?? ''

  async function guardarNombre(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    const limpio = nombreActual.trim().replace(/\s+/g, ' ')
    if (limpio.length < 1 || limpio.length > 100) {
      setErrorNombre('Escribe un nombre de hasta 100 caracteres.')
      return
    }
    setErrorNombre(null)

    try {
      await renombrar.mutateAsync(limpio)
      setNombre(null)
    } catch {
      return
    }
  }

  async function borrar() {
    try {
      await eliminar.mutateAsync(listaId)
      void navegar('/listas', { replace: true })
    } catch {
      setConfirmando(false)
    }
  }

  if (!Number.isInteger(listaId) || listaId < 1) {
    return <p className="pt-10 text-lg">Este enlace no corresponde a ninguna lista.</p>
  }

  if (detalle.isPending) {
    return (
      <p className="pt-10 text-lg text-tinta-suave" role="status">
        Cargando tu lista…
      </p>
    )
  }

  if (detalle.isError || !lista) {
    return (
      <section className="pt-10">
        <AvisoError titulo="No pudimos abrir la lista" mensaje={mensajeDeError(detalle.error, 'La lista no existe.')} />
        <Link to="/listas" className="mt-4 inline-block underline underline-offset-4">
          Volver a mis listas
        </Link>
      </section>
    )
  }

  return (
    <section className="pt-10">
      <Link to="/listas" className="text-sm text-tinta-suave underline underline-offset-2 hover:text-tinta">
        Mis listas
      </Link>
      <h1 className="mt-3 text-4xl font-extrabold leading-tight tracking-tight">{lista.nombre}</h1>

      {items.length === 0 ? (
        <div className="mt-8 max-w-md">
          <p className="text-lg">Esta lista está vacía.</p>
          <p className="mt-2 text-tinta-suave">Busca un producto y usa «Agregar a lista» para sumarlo aquí.</p>
          <Link to="/" className="mt-4 inline-block bg-tinta px-5 py-3 font-bold text-papel hover:bg-tinta/90">
            Buscar productos
          </Link>
        </div>
      ) : (
        <>
          <ol className="mt-8 border-t border-dashed border-borde">
            {items.map((item) => (
              <FilaItem key={item.id} listaId={listaId} item={item} />
            ))}
          </ol>
          <p className="mt-4 text-right text-lg">
            Total según el precio de cada producto: <span className="font-extrabold tabular-nums">{pesos(total)}</span>
          </p>

          {comparacion.isPending && (
            <p className="mt-10 text-lg text-tinta-suave" role="status">
              Comparando tiendas…
            </p>
          )}
          {comparacion.isError && (
            <div className="mt-10">
              <AvisoError
                titulo="No pudimos comparar las tiendas"
                mensaje={mensajeDeError(comparacion.error, 'Inténtalo de nuevo.')}
              />
            </div>
          )}
          {comparacion.data && <ComparacionDeLista comparacion={comparacion.data.datos} />}
        </>
      )}

      <form onSubmit={guardarNombre} noValidate className="mt-14 flex max-w-xl flex-col gap-3 border-t border-dashed border-borde pt-8 sm:flex-row sm:items-end">
        <div className="flex-1">
          <Campo
            id="nombre-lista"
            etiqueta="Nombre de la lista"
            valor={nombreActual}
            alCambiar={setNombre}
            error={errorNombre}
            maxLength={100}
          />
        </div>
        <button
          type="submit"
          disabled={renombrar.isPending}
          className="border-2 border-tinta px-5 py-3 font-bold hover:bg-tinta hover:text-papel disabled:opacity-60"
        >
          {renombrar.isPending ? 'Guardando…' : 'Cambiar nombre'}
        </button>
      </form>
      {renombrar.isError && (
        <div className="mt-3 max-w-xl">
          <AvisoError titulo="No pudimos cambiar el nombre" mensaje={mensajeDeError(renombrar.error, 'Inténtalo de nuevo.')} />
        </div>
      )}

      <div className="mt-8">
        {confirmando ? (
          <div className="flex flex-wrap items-center gap-3" role="alert">
            <p className="font-bold text-alerta">¿Eliminar esta lista y todos sus productos?</p>
            <button
              type="button"
              onClick={() => void borrar()}
              disabled={eliminar.isPending}
              className="bg-alerta px-4 py-2 font-bold text-papel disabled:opacity-60"
            >
              {eliminar.isPending ? 'Eliminando…' : 'Sí, eliminar'}
            </button>
            <button type="button" onClick={() => setConfirmando(false)} className="underline underline-offset-2">
              Cancelar
            </button>
          </div>
        ) : (
          <button
            type="button"
            onClick={() => setConfirmando(true)}
            className="underline underline-offset-4 hover:text-alerta"
          >
            Eliminar esta lista
          </button>
        )}
        {eliminar.isError && (
          <div className="mt-3 max-w-xl">
            <AvisoError titulo="No pudimos eliminar la lista" mensaje={mensajeDeError(eliminar.error, 'Inténtalo de nuevo.')} />
          </div>
        )}
      </div>
    </section>
  )
}
