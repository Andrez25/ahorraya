import { useState } from 'react'
import type { FormEvent } from 'react'
import { useCambiarEstadoTermino, useCrearTermino, useEliminarTermino, useTerminos } from '../../api/admin'
import type { TerminoBusqueda } from '../../api/tipos'
import AvisoError from '../../componentes/AvisoError'
import Campo from '../../componentes/Campo'
import { mensajeDeError } from '../../lib/errores'

function FilaTermino({ termino }: { termino: TerminoBusqueda }) {
  const cambiar = useCambiarEstadoTermino()
  const eliminar = useEliminarTermino()
  const [confirmando, setConfirmando] = useState(false)
  const ocupado = cambiar.isPending || eliminar.isPending

  return (
    <li className="border-b border-dashed border-borde py-3">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className={`text-lg font-semibold ${termino.activo ? '' : 'text-tinta-suave line-through'}`}>{termino.termino}</p>

        <div className="flex flex-wrap items-center gap-4">
          <label className="flex items-center gap-2 text-sm font-semibold">
            <input
              type="checkbox"
              checked={termino.activo}
              disabled={ocupado}
              onChange={(evento) => cambiar.mutate({ id: termino.id, activo: evento.target.checked })}
              className="h-5 w-5 accent-tinta"
            />
            Activo
          </label>

          {confirmando ? (
            <span className="flex items-center gap-3" role="alert">
              <span className="text-sm font-bold text-alerta">¿Eliminar?</span>
              <button
                type="button"
                disabled={ocupado}
                onClick={() => eliminar.mutate(termino.id)}
                className="bg-alerta px-3 py-1 text-sm font-bold text-papel disabled:opacity-60"
              >
                Sí
              </button>
              <button type="button" onClick={() => setConfirmando(false)} className="text-sm underline underline-offset-2">
                No
              </button>
            </span>
          ) : (
            <button
              type="button"
              disabled={ocupado}
              onClick={() => setConfirmando(true)}
              className="text-sm underline underline-offset-2 hover:text-alerta"
            >
              Eliminar
            </button>
          )}
        </div>
      </div>
      {(cambiar.isError || eliminar.isError) && (
        <p className="mt-1 text-sm font-semibold text-alerta" role="alert">
          {mensajeDeError(cambiar.error ?? eliminar.error, 'No pudimos actualizar el término.')}
        </p>
      )}
    </li>
  )
}

export default function Terminos() {
  const consulta = useTerminos()
  const crear = useCrearTermino()
  const [texto, setTexto] = useState('')
  const [errorTexto, setErrorTexto] = useState<string | null>(null)

  async function enviar(evento: FormEvent<HTMLFormElement>) {
    evento.preventDefault()
    const limpio = texto.trim().replace(/\s+/g, ' ')
    if ([...limpio].length < 2 || [...limpio].length > 100) {
      setErrorTexto('Entre 2 y 100 caracteres.')
      return
    }
    setErrorTexto(null)

    try {
      await crear.mutateAsync(limpio)
      setTexto('')
    } catch {
      return
    }
  }

  const datos = consulta.data?.datos ?? []

  return (
    <div>
      <p className="max-w-xl text-tinta-suave">
        Son las palabras que el scraper busca en cada tienda todos los días. Los cambios aplican en la próxima ejecución.
      </p>

      <form onSubmit={enviar} noValidate className="mt-6 flex max-w-xl flex-col gap-3 sm:flex-row sm:items-end">
        <div className="flex-1">
          <Campo id="termino" etiqueta="Término nuevo" valor={texto} alCambiar={setTexto} error={errorTexto} maxLength={100} />
        </div>
        <button
          type="submit"
          disabled={crear.isPending}
          className="bg-tinta px-6 py-3 text-lg font-bold text-papel hover:bg-tinta/90 disabled:opacity-60"
        >
          {crear.isPending ? 'Agregando…' : 'Agregar'}
        </button>
      </form>
      {crear.isError && (
        <div className="mt-3 max-w-xl">
          <AvisoError titulo="No pudimos agregar el término" mensaje={mensajeDeError(crear.error, 'Inténtalo de nuevo.')} />
        </div>
      )}

      {consulta.isPending && (
        <p className="mt-8 text-lg text-tinta-suave" role="status">
          Cargando los términos…
        </p>
      )}
      {consulta.isError && (
        <div className="mt-8">
          <AvisoError titulo="No pudimos traer los términos" mensaje={mensajeDeError(consulta.error, 'Inténtalo de nuevo.')} />
        </div>
      )}
      {datos.length > 0 && (
        <>
          <p className="mt-8 text-sm text-tinta-suave tabular-nums">
            {datos.length} términos, {datos.filter((t) => t.activo).length} activos
          </p>
          <ul className="mt-2 border-t border-dashed border-borde">
            {datos.map((termino) => (
              <FilaTermino key={termino.id} termino={termino} />
            ))}
          </ul>
        </>
      )}
    </div>
  )
}
