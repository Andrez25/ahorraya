import { Link } from 'react-router'
import { useAlertas, useQuitarAlerta } from '../api/cuenta'
import type { Alerta } from '../api/tipos'
import AvisoError from '../componentes/AvisoError'
import { mensajeMostrado } from '../lib/alertas'
import { mensajeDeError } from '../lib/errores'
import { pesos, rutaHistorial, tituloProducto } from '../lib/formato'

const formatoFecha = new Intl.DateTimeFormat('es-CO', { day: 'numeric', month: 'short', year: 'numeric' })

function FilaAlerta({ alerta }: { alerta: Alerta }) {
  const quitar = useQuitarAlerta()
  const nombre = tituloProducto(alerta.nombre)

  return (
    <li className="flex items-end gap-3 border-b border-dashed border-borde py-4">
      <div className="min-w-0">
        <a
          href={alerta.url}
          target="_blank"
          rel="noopener noreferrer"
          className="block text-lg font-semibold leading-snug hover:underline"
        >
          {nombre}
        </a>
        <p className="mt-1 text-sm text-tinta-suave">
          {alerta.tienda_nombre} ·{' '}
          <Link
            to={rutaHistorial(alerta.id, nombre, alerta.tienda_nombre)}
            className="underline underline-offset-2 hover:text-tinta"
          >
            Ver historial
          </Link>
        </p>
        <p className="mt-2 font-semibold">{mensajeMostrado(alerta)}</p>
        {alerta.ultima_notificacion && (
          <p className="text-sm text-tinta-suave">
            Último aviso: {formatoFecha.format(new Date(alerta.ultima_notificacion))}
          </p>
        )}
        {quitar.isError && (
          <p className="mt-1 text-sm font-semibold text-alerta" role="alert">
            {mensajeDeError(quitar.error, 'No pudimos quitar la alerta.')}
          </p>
        )}
        <button
          type="button"
          disabled={quitar.isPending}
          onClick={() => quitar.mutate(alerta.id)}
          className="mt-2 text-sm underline underline-offset-2 hover:text-alerta disabled:opacity-40"
        >
          {quitar.isPending ? 'Quitando…' : 'Quitar alerta'}
        </button>
      </div>

      <span
        aria-hidden="true"
        className="mb-2 hidden min-w-8 flex-1 border-b-2 border-dotted border-tinta-suave/40 sm:block"
      />

      <div className="ml-auto shrink-0 text-right">
        <p className="text-sm text-tinta-suave">Precio actual</p>
        <p className="text-2xl font-extrabold tabular-nums">{pesos(alerta.precio)}</p>
      </div>
    </li>
  )
}

export default function Alertas() {
  const consulta = useAlertas()
  const datos = consulta.data?.datos ?? []

  return (
    <section className="pt-10">
      <h1 className="text-4xl font-extrabold tracking-tight">Alertas de precio</h1>
      <p className="mt-3 max-w-xl text-tinta-suave">
        Cada mañana, después de actualizar los precios, te escribimos si alguno de estos productos bajó.
      </p>

      {consulta.isPending && (
        <p className="mt-10 text-lg text-tinta-suave" role="status">
          Cargando tus alertas…
        </p>
      )}
      {consulta.isError && (
        <div className="mt-10">
          <AvisoError titulo="No pudimos traer tus alertas" mensaje={mensajeDeError(consulta.error, 'Inténtalo de nuevo.')} />
        </div>
      )}
      {consulta.isSuccess && datos.length === 0 && (
        <div className="mt-10 max-w-md">
          <p className="text-lg">Todavía no tienes alertas.</p>
          <p className="mt-2 text-tinta-suave">Busca un producto y toca «Avisarme si baja».</p>
          <Link to="/" className="mt-4 inline-block bg-tinta px-5 py-3 font-bold text-papel hover:bg-tinta/90">
            Buscar productos
          </Link>
        </div>
      )}

      {datos.length > 0 && (
        <ol className="mt-8 border-t border-dashed border-borde">
          {datos.map((alerta) => (
            <FilaAlerta key={alerta.id} alerta={alerta} />
          ))}
        </ol>
      )}
    </section>
  )
}
